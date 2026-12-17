package grpc

import (
	"context"
	"errors"
	"testing"

	"github.com/arinamklvch/go-courses/internal/domain"
	"github.com/arinamklvch/go-courses/internal/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *moviesUseCaseStub) GetLastMovie(context.Context) (domain.Movie, error) {
	return s.lastMovie, s.err
}

func TestGetLastMovieReturnsMovie(t *testing.T) {
	movie := domain.Movie{ID: 3, Title: "Solaris", Year: 1972, Director: "Andrei Tarkovsky"}
	server := New(&moviesUseCaseStub{lastMovie: movie})
	req := &pb.GetLastMovieRequest{}

	res, err := server.GetLastMovie(t.Context(), req)
	if err != nil {
		t.Fatalf("GetLastMovie() error = %v, want nil", err)
	}

	if id := res.GetId(); id != int64(movie.ID) {
		t.Errorf("movie ID = %d, want %d", id, movie.ID)
	}
	if title := res.GetTitle(); title != movie.Title {
		t.Errorf("movie title = %q, want %q", title, movie.Title)
	}
	if year := res.GetYear(); year != int64(movie.Year) {
		t.Errorf("movie year = %d, want %d", year, movie.Year)
	}
	if director := res.GetDirector(); director != movie.Director {
		t.Errorf("movie director = %q, want %q", director, movie.Director)
	}
}

func TestGetLastMovieReturnsNotFound(t *testing.T) {
	server := New(&moviesUseCaseStub{err: domain.ErrMovieNotFound})
	req := &pb.GetLastMovieRequest{}

	res, err := server.GetLastMovie(t.Context(), req)
	if code := status.Code(err); code != codes.NotFound {
		t.Errorf("GetLastMovie() status code = %v, want %v", code, codes.NotFound)
	}
	if res != nil {
		t.Errorf("GetLastMovie() response = %v, want nil", res)
	}
}

func TestGetLastMovieReturnsInternalOnRequestCreationError(t *testing.T) {
	server := New(&moviesUseCaseStub{err: domain.ErrCreateMovieRequest})
	req := &pb.GetLastMovieRequest{}

	res, err := server.GetLastMovie(t.Context(), req)
	if code := status.Code(err); code != codes.Internal {
		t.Errorf("GetLastMovie() status code = %v, want %v", code, codes.Internal)
	}
	if res != nil {
		t.Errorf("GetLastMovie() response = %v, want nil", res)
	}
}

func TestGetLastMovieReturnsUnavailableOnStorageError(t *testing.T) {
	server := New(&moviesUseCaseStub{err: errors.New("storage failed")})
	req := &pb.GetLastMovieRequest{}

	res, err := server.GetLastMovie(t.Context(), req)
	if code := status.Code(err); code != codes.Unavailable {
		t.Errorf("GetLastMovie() status code = %v, want %v", code, codes.Unavailable)
	}
	if res != nil {
		t.Errorf("GetLastMovie() response = %v, want nil", res)
	}
}

func TestGetLastMovieReturnsCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	server := New(&moviesUseCaseStub{})
	req := &pb.GetLastMovieRequest{}

	res, err := server.GetLastMovie(ctx, req)
	if code := status.Code(err); code != codes.Canceled {
		t.Errorf("GetLastMovie() status code = %v, want %v", code, codes.Canceled)
	}
	if res != nil {
		t.Errorf("GetLastMovie() response = %v, want nil", res)
	}
}

func TestGetLastMovieReturnsDeadlineExceeded(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 0)
	defer cancel()
	server := New(&moviesUseCaseStub{})
	req := &pb.GetLastMovieRequest{}

	res, err := server.GetLastMovie(ctx, req)
	if code := status.Code(err); code != codes.DeadlineExceeded {
		t.Errorf("GetLastMovie() status code = %v, want %v", code, codes.DeadlineExceeded)
	}
	if res != nil {
		t.Errorf("GetLastMovie() response = %v, want nil", res)
	}
}
