package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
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
	"github.com/joho/godotenv"
	"github.com/pressly/goose/v3"

	"google.golang.org/grpc"
)

const (
	databaseTimeout  = 5 * time.Second
	syncTimeout      = 10 * time.Minute
	shutdownTimeout  = 5 * time.Second
	migrationTimeout = 30 * time.Second
)

func run() error {
	// load .env and configuration
	if err := godotenv.Load(); err != nil {
		log.Printf("could not load .env; continuing with existing environment: %v", err)
	}

	cfg, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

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

	// initialize movie service dependencies and HTTP server
	httpClient := &http.Client{
		Timeout: 5 * time.Second,
	}
	movieClient := adapter.NewMovieClient(httpClient, cfg.MovieBaseURL)
	movieStorage := adapter.NewMovieStorage(pool)
	movieService := usecase.NewMovieService(movieClient, movieStorage)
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
		log.Printf("HTTP server starting on %s", srv.Addr)
		err := srv.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrChan <- fmt.Errorf("serve HTTP on %s: %w", srv.Addr, err)
		}
	}()

	// start gRPC server in a separate goroutine
	go func() {
		log.Printf("gRPC server starting on %s", grpcListener.Addr())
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
		log.Printf("received signal %s; stopping HTTP and gRPC servers", sig)
		grpcServer.Stop()
		log.Printf("gRPC server stopped")
		shtdwnCtx, shutdownCancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer shutdownCancel()

		if err := srv.Shutdown(shtdwnCtx); err != nil {
			return fmt.Errorf("shut down HTTP server: %w", err)
		}
		log.Printf("HTTP server stopped")
	}

	return nil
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
	err := goose.SetDialect("postgres")
	if err != nil {
		return err
	}

	return goose.UpContext(ctx, migrationDB, "migrations")

}
