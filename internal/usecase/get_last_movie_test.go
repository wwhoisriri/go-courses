package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/arinamklvch/go-courses/internal/domain"
)

func (s storageStub) GetLastMovie(context.Context) (domain.Movie, error) {
	return s.lastMovie, s.err
}

func TestGetLastMovieReturnsMovie(t *testing.T) {
	m := &MovieService{
		MovieStorage: &storageStub{
			lastMovie: domain.Movie{Title: "Solaris"},
		},
	}

	result, err := m.GetLastMovie(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if result.Title != "Solaris" {
		t.Errorf("GetLastMovie() title = %q, want %q", result.Title, "Solaris")
	}
}

func TestGetLastMovieReturnsNotFound(t *testing.T) {
	notFoundErr := domain.ErrMovieNotFound
	m := &MovieService{
		MovieStorage: &storageStub{
			err: notFoundErr,
		},
	}

	result, err := m.GetLastMovie(t.Context())
	if !errors.Is(err, notFoundErr) {
		t.Errorf("GetLastMovie() error = %v, want %v", err, notFoundErr)
	}
	if result != (domain.Movie{}) {
		t.Errorf("GetLastMovie() = %+v, want zero-value movie", result)
	}
}
