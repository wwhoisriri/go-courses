package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/arinamklvch/go-courses/internal/adapter"
	"github.com/arinamklvch/go-courses/internal/config"
	grpchandler "github.com/arinamklvch/go-courses/internal/handler/grpc"
	httphandler "github.com/arinamklvch/go-courses/internal/handler/http"
	"github.com/arinamklvch/go-courses/internal/pb"
	"github.com/arinamklvch/go-courses/internal/usecase"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
	"github.com/redis/go-redis/v9"

	"google.golang.org/grpc"
)

const (
	migrationTimeout  = 30 * time.Second
	syncTimeout       = 10 * time.Minute
	databaseTimeout   = 5 * time.Second
	redisTimeout      = 5 * time.Second
	shutdownTimeout   = 5 * time.Second
	indexTimeout      = 1 * time.Minute
	cacheClearTimeout = 5 * time.Second
)

func run() error {
	cfg, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}
	logLevel, err := parseLogLevel(cfg.LogLevel)
	if err != nil {
		return err
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: logLevel,
	})))

	// create PostgreSQL connection pool
	pool, err := initPostgreSQL(cfg.DatabaseURL, databaseTimeout)
	if err != nil {
		return fmt.Errorf("init PostgreSQL: %w", err)
	}
	defer pool.Close()

	// prepare database access for migrations
	migrationDB := stdlib.OpenDBFromPool(pool)
	defer func() {
		_ = migrationDB.Close()
	}()

	// apply database migrations
	migrationsCtx, migrationsCancel := context.WithTimeout(context.Background(), migrationTimeout)
	defer migrationsCancel()
	err = runMigrations(migrationsCtx, migrationDB)
	if err != nil {
		return fmt.Errorf("run database migrations: %w", err)
	}

	// create Redis client
	rdb, err := initRedis(cfg.RedisAddr, redisTimeout)
	if err != nil {
		return fmt.Errorf("init Redis: %w", err)
	}
	defer func() {
		_ = rdb.Close()
	}()

	// initialize movie service dependencies and HTTP server
	httpClient := &http.Client{
		Timeout: 5 * time.Second,
	}
	movieClient := adapter.NewMovieClient(httpClient, cfg.MovieBaseURL)
	movieStorage := adapter.NewMovieStorage(pool)
	movieIndex := adapter.NewMovieIndex(rdb)
	searchCache := adapter.NewSearchCache(rdb)
	movieService := usecase.NewMovieService(movieClient, movieStorage, movieIndex, searchCache)
	handler := httphandler.NewHandler(movieService)
	srv := &http.Server{
		Addr:    cfg.HTTPAddr,
		Handler: handler.Routes(),
	}
	defer func() {
		_ = srv.Close()
	}()

	// sync missing movies from the external service to the database
	syncCtx, syncCancel := context.WithTimeout(context.Background(), syncTimeout)
	defer syncCancel()
	err = movieService.SyncMovies(syncCtx)
	if err != nil {
		return fmt.Errorf("sync missing movies from the external service: %w", err)
	}

	// build inverted index for searching movies
	indexCtx, indexCancel := context.WithTimeout(context.Background(), indexTimeout)
	defer indexCancel()
	err = movieService.BuildIndexFromStorage(indexCtx)
	if err != nil {
		return fmt.Errorf("build movie index: %w", err)
	}

	// clear cache
	cacheClearCtx, cacheClearCancel := context.WithTimeout(context.Background(), cacheClearTimeout)
	defer cacheClearCancel()
	err = searchCache.Clear(cacheClearCtx)
	if err != nil {
		return fmt.Errorf("clear search cache: %w", err)
	}
	slog.Info("search cache cleared")

	// create TCP listener for gRPC
	grpcListener, err := net.Listen("tcp", ":50051")
	if err != nil {
		return fmt.Errorf("listen for gRPC on :50051: %w", err)
	}
	defer func() {
		_ = grpcListener.Close()
	}()

	// create gRPC server and register the movie service
	grpcServer := grpc.NewServer()
	pb.RegisterMoviesServiceServer(grpcServer, grpchandler.New(movieService))
	defer grpcServer.Stop()

	serverErrChan := make(chan error, 2)

	// start HTTP server in a separate goroutine
	go func() {
		slog.Info("HTTP server starting", "addr", srv.Addr)
		err := srv.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrChan <- fmt.Errorf("serve HTTP on %s: %w", srv.Addr, err)
		}
	}()

	// start gRPC server in a separate goroutine
	go func() {
		slog.Info("gRPC server starting", "addr", grpcListener.Addr().String())
		err := grpcServer.Serve(grpcListener)
		if err != nil && !errors.Is(err, grpc.ErrServerStopped) {
			serverErrChan <- fmt.Errorf("serve gRPC on %s: %w", grpcListener.Addr(), err)
		}
	}()

	// subscribe to shutdown signals
	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(signalChan)

	// wait for a server error or a shutdown signal
	select {
	case err := <-serverErrChan:
		return err

	case sig := <-signalChan:
		slog.Info("shutdown signal received; stopping HTTP and gRPC servers", "signal", sig.String())
		grpcServer.Stop()
		slog.Info("gRPC server stopped")
		shtdwnCtx, shutdownCancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer shutdownCancel()

		if err := srv.Shutdown(shtdwnCtx); err != nil {
			return fmt.Errorf("shut down HTTP server: %w", err)
		}
		slog.Info("HTTP server stopped")
	}

	return nil
}

func parseLogLevel(value string) (slog.Level, error) {
	var logLevel slog.Level

	if value == "" {
		return slog.LevelInfo, nil
	}

	err := logLevel.UnmarshalText([]byte(strings.ToUpper(value)))
	if err != nil {
		return slog.LevelInfo, fmt.Errorf("invalid LOG_LEVEL %q: %w", value, err)
	}

	return logLevel, nil
}

func initPostgreSQL(databaseURL string, databaseTimeout time.Duration) (*pgxpool.Pool, error) {
	dbCtx, cancel := context.WithTimeout(context.Background(), databaseTimeout)
	defer cancel()

	pool, err := pgxpool.New(dbCtx, databaseURL)
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(dbCtx); err != nil {
		pool.Close()
		return nil, err
	}

	return pool, nil
}

func runMigrations(ctx context.Context, migrationDB *sql.DB) error {
	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return fmt.Errorf("create migration locker: %w", err)
	}

	provider, err := goose.NewProvider(goose.DialectPostgres, migrationDB, os.DirFS("migrations"),
		goose.WithSessionLocker(locker),
	)
	if err != nil {
		return fmt.Errorf("create migration provider: %w", err)
	}

	_, err = provider.Up(ctx)
	return err
}

func initRedis(redisAddr string, redisPingTimeout time.Duration) (*redis.Client, error) {
	redisCtx, cancel := context.WithTimeout(context.Background(), redisPingTimeout)
	defer cancel()

	rdb := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: "",
	})

	err := rdb.Ping(redisCtx).Err()
	if err != nil {
		_ = rdb.Close()
		return nil, err
	}

	return rdb, nil
}
