package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/wwhoisriri/go-courses/internal/domain"
)

type storageStub struct {
	MovieStorage
	lastMovie      domain.Movie
	movies         []domain.Movie
	moviesForIndex []domain.MovieIndexEntry
	savedIDs       []int
	insertAttempts []int
	err            error
}

func (s storageStub) GetMoviesRange(context.Context, int, int) ([]domain.Movie, error) {
	return s.movies, s.err
}

func TestGetMoviesRangeRejectsZeroFrom(t *testing.T) {
	m := &MovieService{metrics: NewBusinessMetrics(prometheus.NewRegistry())}

	_, _, err := m.GetMoviesRange(t.Context(), 0, 3)
	if !errors.Is(err, domain.ErrIncorrectID) {
		t.Errorf("GetMoviesRange(0, 3) error = %v, want %v", err, domain.ErrIncorrectID)
	}
}

func TestGetMoviesRangeRejectsReversedRange(t *testing.T) {
	m := &MovieService{metrics: NewBusinessMetrics(prometheus.NewRegistry())}

	_, _, err := m.GetMoviesRange(t.Context(), 5, 1)
	if !errors.Is(err, domain.ErrInvalidRange) {
		t.Errorf("GetMoviesRange(5, 1) error = %v, want %v", err, domain.ErrInvalidRange)
	}
}

func TestGetMoviesRangeFindsMovieInSingleIDRange(t *testing.T) {
	m := &MovieService{
		metrics: NewBusinessMetrics(prometheus.NewRegistry()),
		MovieStorage: &storageStub{
			movies: []domain.Movie{{ID: 2}},
		},
	}

	_, found, err := m.GetMoviesRange(t.Context(), 2, 2)
	if err != nil {
		t.Fatal(err)
	}
	if found != 1 {
		t.Errorf("GetMoviesRange(2, 2) found %d movies, want 1", found)
	}
}

func TestGetMoviesRangeReturnsOrderedResultsWithMissingMovie(t *testing.T) {
	m := &MovieService{
		metrics: NewBusinessMetrics(prometheus.NewRegistry()),
		MovieStorage: &storageStub{
			movies: []domain.Movie{{ID: 3}, {ID: 1}},
		},
	}

	results, found, err := m.GetMoviesRange(t.Context(), 1, 3)
	if err != nil {
		t.Fatal(err)
	}

	if len(results) != 3 || found != 2 {
		t.Fatalf("got %d results and %d movies, want 3 results and 2 movies", len(results), found)
	}
	if results[1].ID != 2 || !errors.Is(results[1].Error, domain.ErrMovieNotFound) {
		t.Errorf("results[1] = %+v, want ID 2 and ErrMovieNotFound", results[1])
	}

	wantedIDs := []int{1, 2, 3}
	for i, wantedID := range wantedIDs {
		gotID := results[i].ID
		if gotID != wantedID {
			t.Errorf("results[%d].ID = %d, want %d", i, gotID, wantedID)
		}
	}
}

func TestGetMoviesRangeReturnsStorageError(t *testing.T) {
	storageErr := errors.New("storage unavailable")
	m := &MovieService{
		metrics: NewBusinessMetrics(prometheus.NewRegistry()),
		MovieStorage: &storageStub{
			err: storageErr,
		},
	}

	results, found, err := m.GetMoviesRange(t.Context(), 1, 3)
	if !errors.Is(err, storageErr) {
		t.Errorf("GetMoviesRange(1, 3) error = %v, want %v", err, storageErr)
	}
	if results != nil || found != 0 {
		t.Errorf("got results %+v and count %d, want nil results and count 0", results, found)
	}
}
