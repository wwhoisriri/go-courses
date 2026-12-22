package usecase

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/wwhoisriri/go-courses/internal/domain"
)

func (s *storageStub) GetSavedMoviesIDs(context.Context) ([]int, error) {
	return s.savedIDs, nil
}

func (s *storageStub) InsertMovie(_ context.Context, movie domain.Movie) error {
	s.insertAttempts = append(s.insertAttempts, movie.ID)
	return s.err
}

func TestSyncMoviesSavesMissingMovies(t *testing.T) {
	storage := &storageStub{savedIDs: []int{2}}
	m := &MovieService{
		metrics:       NewBusinessMetrics(prometheus.NewRegistry()),
		MovieProvider: &movieProviderStub{ids: []int{1, 2, 3}},
		MovieStorage:  storage,
	}

	err := m.SyncMovies(t.Context())
	if err != nil {
		t.Fatalf("SyncMovies() error = %v, want nil", err)
	}

	slices.Sort(storage.insertAttempts)
	wantIDs := []int{1, 3}
	if !slices.Equal(storage.insertAttempts, wantIDs) {
		t.Errorf("movie IDs passed to InsertMovie = %v, want %v", storage.insertAttempts, wantIDs)
	}
}

func TestSyncMoviesReturnsDownloadError(t *testing.T) {
	downloadErr := errors.New("movie download failed")
	storage := &storageStub{savedIDs: []int{2}}
	m := &MovieService{
		metrics: NewBusinessMetrics(prometheus.NewRegistry()),
		MovieProvider: &movieProviderStub{
			ids:      []int{1, 2, 3},
			retryID:  3,
			retryErr: downloadErr,
		},
		MovieStorage: storage,
	}

	err := m.SyncMovies(t.Context())
	if !errors.Is(err, downloadErr) {
		t.Errorf("SyncMovies() error = %v, want %v", err, downloadErr)
	}

	wantIDs := []int{1}
	if !slices.Equal(storage.insertAttempts, wantIDs) {
		t.Errorf("movie IDs passed to InsertMovie = %v, want %v", storage.insertAttempts, wantIDs)
	}
}

func TestSyncMoviesReturnsInsertError(t *testing.T) {
	insertErr := errors.New("movie insert failed")
	storage := &storageStub{err: insertErr}
	m := &MovieService{
		metrics:       NewBusinessMetrics(prometheus.NewRegistry()),
		MovieProvider: &movieProviderStub{ids: []int{1}},
		MovieStorage:  storage,
	}

	err := m.SyncMovies(t.Context())
	if !errors.Is(err, insertErr) {
		t.Errorf("SyncMovies() error = %v, want %v", err, insertErr)
	}

	wantIDs := []int{1}
	if !slices.Equal(storage.insertAttempts, wantIDs) {
		t.Errorf("movie IDs passed to InsertMovie = %v, want %v", storage.insertAttempts, wantIDs)
	}
}
