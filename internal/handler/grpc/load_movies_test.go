package grpc

import (
	"context"
	"errors"
	"testing"

	"github.com/arinamklvch/go-courses/internal/domain"
	"github.com/arinamklvch/go-courses/internal/pb"
	"github.com/arinamklvch/go-courses/internal/usecase"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type moviesUseCaseStub struct {
	usecase.MoviesUseCase
	movieResults []domain.MovieResult
	successCount int
	lastMovie    domain.Movie
	err          error
	from         int
	to           int
}

func (s *moviesUseCaseStub) GetMoviesRange(_ context.Context, from, to int) ([]domain.MovieResult, int, error) {
	s.from = from
	s.to = to
	return s.movieResults, s.successCount, s.err
}

func TestLoadMoviesReturnsMovie(t *testing.T) {
	movie := domain.Movie{ID: 1, Title: "Solaris", Year: 1972, Director: "Andrei Tarkovsky"}
	stub := &moviesUseCaseStub{
		movieResults: []domain.MovieResult{
			{ID: 1, Movie: movie},
		},
		successCount: 1,
	}
	server := New(stub)
	req := &pb.LoadMoviesRequest{From: 1, To: 1}

	res, err := server.LoadMovies(t.Context(), req)
	if err != nil {
		t.Fatalf("LoadMovies() error = %v, want nil", err)
	}

	results := res.GetResults()
	if len(results) != 1 {
		t.Fatalf("got %d results, want 1", len(results))
	}
	if id := results[0].GetId(); id != 1 {
		t.Errorf("result ID = %d, want 1", id)
	}
	got := results[0].GetMovie()
	if got.GetId() != int64(movie.ID) || got.GetTitle() != movie.Title ||
		got.GetYear() != int64(movie.Year) || got.GetDirector() != movie.Director {
		t.Errorf("got movie %v, want %+v", got, movie)
	}
}

func TestLoadMoviesReturnsMovieAndNotFoundError(t *testing.T) {
	stub := &moviesUseCaseStub{
		movieResults: []domain.MovieResult{
			{ID: 1, Movie: domain.Movie{ID: 1, Title: "Solaris"}},
			{ID: 2, Error: domain.ErrMovieNotFound},
		},
		successCount: 1,
	}
	server := New(stub)
	req := &pb.LoadMoviesRequest{From: 1, To: 2}

	res, err := server.LoadMovies(t.Context(), req)
	if err != nil {
		t.Fatalf("LoadMovies() error = %v, want nil", err)
	}
	if stub.from != 1 || stub.to != 2 {
		t.Errorf("range passed to GetMoviesRange() = [%d, %d], want [1, 2]", stub.from, stub.to)
	}

	results := res.GetResults()
	if len(results) != 2 {
		t.Fatalf("got %d results, want 2", len(results))
	}
	found := results[0]
	if found.GetId() != 1 || found.GetMovie().GetTitle() != "Solaris" || found.GetError() != "" {
		t.Errorf("first result = %v, want movie 1 titled Solaris without an error", found)
	}
	missing := results[1]
	if missing.GetId() != 2 || missing.GetMovie() != nil || missing.GetError() != domain.ErrMovieNotFound.Error() {
		t.Errorf("second result = %v, want a not-found error for ID 2", missing)
	}
}

func TestLoadMoviesReturnsUnavailableWhenNoMoviesFound(t *testing.T) {
	stub := &moviesUseCaseStub{
		movieResults: []domain.MovieResult{
			{ID: 1, Error: domain.ErrMovieNotFound},
			{ID: 2, Error: domain.ErrMovieNotFound},
		},
	}
	server := New(stub)
	req := &pb.LoadMoviesRequest{From: 1, To: 2}

	res, err := server.LoadMovies(t.Context(), req)
	if code := status.Code(err); code != codes.Unavailable {
		t.Errorf("LoadMovies() status code = %v, want %v", code, codes.Unavailable)
	}
	if res != nil {
		t.Errorf("LoadMovies() response = %v, want nil", res)
	}
}

func TestLoadMoviesRejectsNonPositiveFrom(t *testing.T) {
	server := New(&moviesUseCaseStub{err: domain.ErrIncorrectID})
	req := &pb.LoadMoviesRequest{From: 0, To: 1}

	res, err := server.LoadMovies(t.Context(), req)
	if code := status.Code(err); code != codes.InvalidArgument {
		t.Errorf("LoadMovies() status code = %v, want %v", code, codes.InvalidArgument)
	}
	if message := status.Convert(err).Message(); message != "parameter 'from' must be a positive integer" {
		t.Errorf("LoadMovies() status message = %q, want an error about a non-positive from", message)
	}
	if res != nil {
		t.Errorf("LoadMovies() response = %v, want nil", res)
	}
}

func TestLoadMoviesRejectsInvalidRange(t *testing.T) {
	server := New(&moviesUseCaseStub{err: domain.ErrInvalidRange})
	req := &pb.LoadMoviesRequest{From: 3, To: 1}

	res, err := server.LoadMovies(t.Context(), req)
	if code := status.Code(err); code != codes.InvalidArgument {
		t.Errorf("LoadMovies() status code = %v, want %v", code, codes.InvalidArgument)
	}
	if message := status.Convert(err).Message(); message != "parameter 'from' must be less than or equal to 'to'" {
		t.Errorf("LoadMovies() status message = %q, want an error about a reversed range", message)
	}
	if res != nil {
		t.Errorf("LoadMovies() response = %v, want nil", res)
	}
}

func TestLoadMoviesReturnsInternalError(t *testing.T) {
	server := New(&moviesUseCaseStub{err: errors.New("storage failed")})
	req := &pb.LoadMoviesRequest{From: 1, To: 2}

	res, err := server.LoadMovies(t.Context(), req)
	if code := status.Code(err); code != codes.Internal {
		t.Errorf("LoadMovies() status code = %v, want %v", code, codes.Internal)
	}
	if res != nil {
		t.Errorf("LoadMovies() response = %v, want nil", res)
	}
}

func TestLoadMoviesReturnsCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	server := New(&moviesUseCaseStub{})
	req := &pb.LoadMoviesRequest{From: 1, To: 1}

	res, err := server.LoadMovies(ctx, req)
	if code := status.Code(err); code != codes.Canceled {
		t.Errorf("LoadMovies() status code = %v, want %v", code, codes.Canceled)
	}
	if res != nil {
		t.Errorf("LoadMovies() response = %v, want nil", res)
	}
}

func TestLoadMoviesReturnsDeadlineExceeded(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 0)
	defer cancel()
	server := New(&moviesUseCaseStub{})
	req := &pb.LoadMoviesRequest{From: 1, To: 1}

	res, err := server.LoadMovies(ctx, req)
	if code := status.Code(err); code != codes.DeadlineExceeded {
		t.Errorf("LoadMovies() status code = %v, want %v", code, codes.DeadlineExceeded)
	}
	if res != nil {
		t.Errorf("LoadMovies() response = %v, want nil", res)
	}
}
