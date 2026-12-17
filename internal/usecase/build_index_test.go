package usecase

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/arinamklvch/go-courses/internal/domain"
)

func (s storageStub) GetMoviesForIndex(context.Context) ([]domain.MovieIndexEntry, error) {
	return s.moviesForIndex, s.err
}

func TestBuildIndexFromStorageWithTitleAndDirector(t *testing.T) {
	movie := domain.MovieIndexEntry{ID: 7, Title: "Alien", Director: "Ridley Scott"}
	index := &indexStub{}
	m := &MovieService{
		MovieStorage: &storageStub{moviesForIndex: []domain.MovieIndexEntry{movie}},
		MovieIndex:   index,
	}

	err := m.BuildIndexFromStorage(t.Context())
	if err != nil {
		t.Fatalf("BuildIndexFromStorage() error = %v, want nil", err)
	}

	if index.addedID != movie.ID {
		t.Errorf("indexed movie ID = %d, want %d", index.addedID, movie.ID)
	}
	wantWords := []string{"alien", "ridley", "scott"}
	if !slices.Equal(index.addedWords, wantWords) {
		t.Errorf("indexed words = %v, want %v", index.addedWords, wantWords)
	}
}

func TestBuildIndexFromStorageReturnsStorageError(t *testing.T) {
	storageErr := errors.New("storage unavailable")
	m := &MovieService{
		MovieStorage: &storageStub{err: storageErr},
	}

	err := m.BuildIndexFromStorage(t.Context())
	if !errors.Is(err, storageErr) {
		t.Errorf("BuildIndexFromStorage() error = %v, want %v", err, storageErr)
	}
}

func TestBuildIndexFromStorageReturnsIndexError(t *testing.T) {
	indexErr := errors.New("index unavailable")
	m := &MovieService{
		MovieStorage: &storageStub{
			moviesForIndex: []domain.MovieIndexEntry{{ID: 7, Title: "Alien", Director: "Ridley Scott"}},
		},
		MovieIndex: &indexStub{addErr: indexErr},
	}

	err := m.BuildIndexFromStorage(t.Context())
	if !errors.Is(err, indexErr) {
		t.Errorf("BuildIndexFromStorage() error = %v, want %v", err, indexErr)
	}
}
