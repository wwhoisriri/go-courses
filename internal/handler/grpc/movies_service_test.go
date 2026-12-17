package grpc

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/arinamklvch/go-courses/internal/domain"
	"github.com/arinamklvch/go-courses/internal/pb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/proto"
)

func newTestMoviesClient(t *testing.T, stub *moviesUseCaseStub) pb.MoviesServiceClient {
	t.Helper()
	listener := bufconn.Listen(1 << 20)
	server := grpc.NewServer()
	pb.RegisterMoviesServiceServer(server, New(stub))

	serveDone := make(chan error, 1)
	go func() {
		serveDone <- server.Serve(listener)
	}()
	t.Cleanup(func() {
		server.Stop()
		if err := <-serveDone; err != nil && !errors.Is(err, grpc.ErrServerStopped) {
			t.Errorf("serve gRPC: %v", err)
		}
	})

	conn, err := grpc.NewClient("passthrough:///movies",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return listener.DialContext(ctx)
		}),
	)
	if err != nil {
		t.Fatalf("create gRPC client: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return pb.NewMoviesServiceClient(conn)
}

func TestMoviesServiceLoadsMoviesThroughClient(t *testing.T) {
	movie := domain.Movie{ID: 1, Title: "Solaris", Year: 1972, Director: "Andrei Tarkovsky"}
	client := newTestMoviesClient(t, &moviesUseCaseStub{
		movieResults: []domain.MovieResult{{ID: 1, Movie: movie}, {ID: 2, Error: domain.ErrMovieNotFound}},
		successCount: 1,
	})
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	got, err := client.LoadMovies(ctx, &pb.LoadMoviesRequest{From: 1, To: 2})
	if err != nil {
		t.Fatalf("LoadMovies() error = %v, want nil", err)
	}

	want := &pb.LoadMoviesResponse{Results: []*pb.MovieResult{
		{Id: 1, Movie: &pb.Movie{Id: 1, Title: movie.Title, Year: int64(movie.Year), Director: movie.Director}},
		{Id: 2, Error: domain.ErrMovieNotFound.Error()},
	}}
	if !proto.Equal(got, want) {
		t.Errorf("LoadMovies() = %v, want %v", got, want)
	}
}

func TestMoviesServiceGetsLastMovieThroughClient(t *testing.T) {
	movie := domain.Movie{ID: 3, Title: "Solaris", Year: 1972, Director: "Andrei Tarkovsky"}
	client := newTestMoviesClient(t, &moviesUseCaseStub{lastMovie: movie})
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	got, err := client.GetLastMovie(ctx, &pb.GetLastMovieRequest{})
	if err != nil {
		t.Fatalf("GetLastMovie() error = %v, want nil", err)
	}

	want := &pb.Movie{Id: 3, Title: movie.Title, Year: int64(movie.Year), Director: movie.Director}
	if !proto.Equal(got, want) {
		t.Errorf("GetLastMovie() = %v, want %v", got, want)
	}
}

func TestMoviesServiceLoadMoviesSendsInvalidArgument(t *testing.T) {
	client := newTestMoviesClient(t, &moviesUseCaseStub{err: domain.ErrInvalidRange})
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	got, err := client.LoadMovies(ctx, &pb.LoadMoviesRequest{From: 3, To: 1})
	if code := status.Code(err); code != codes.InvalidArgument {
		t.Errorf("LoadMovies() status code = %v, want %v", code, codes.InvalidArgument)
	}
	if got != nil {
		t.Errorf("LoadMovies() response = %v, want nil", got)
	}
}

func TestMoviesServiceGetLastMovieSendsNotFound(t *testing.T) {
	client := newTestMoviesClient(t, &moviesUseCaseStub{err: domain.ErrMovieNotFound})
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	got, err := client.GetLastMovie(ctx, &pb.GetLastMovieRequest{})
	if code := status.Code(err); code != codes.NotFound {
		t.Errorf("GetLastMovie() status code = %v, want %v", code, codes.NotFound)
	}
	if got != nil {
		t.Errorf("GetLastMovie() response = %v, want nil", got)
	}
}
