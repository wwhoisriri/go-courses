package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/arinamklvch/go-courses/internal/domain"
)

type movieProviderStub struct {
	ids            []int
	err            error
	retryID        int
	retryErr       error
	retryIDChecked bool
}

func (p *movieProviderStub) GetMovie(_ context.Context, id int) (domain.Movie, error) {
	for _, availableID := range p.ids {
		if id != availableID {
			continue
		}

		if id == p.retryID && p.retryErr != nil {
			if p.retryIDChecked {
				return domain.Movie{}, p.retryErr
			}
			p.retryIDChecked = true
		}
		return domain.Movie{ID: id}, p.err
	}

	return domain.Movie{}, domain.ErrMovieNotFound
}

func TestFindLastRemoteMovieIDReturnsLastID(t *testing.T) {
	movieProvider := &movieProviderStub{
		ids: []int{1, 2, 3},
	}

	result, err := FindLastRemoteMovieID(t.Context(), movieProvider)
	if err != nil {
		t.Fatal(err)
	}
	if result != 3 {
		t.Errorf("got result %v, want result 3", result)
	}
}

func TestFindLastRemoteMovieIDProviderHasNoMovies(t *testing.T) {
	movieProvider := &movieProviderStub{}

	result, err := FindLastRemoteMovieID(t.Context(), movieProvider)
	if !errors.Is(err, domain.ErrMovieNotFound) {
		t.Errorf("FindLastRemoteMovieID() error = %v, want %v", err, domain.ErrMovieNotFound)
	}
	if result != 0 {
		t.Errorf("FindLastRemoteMovieID() ID = %d, want 0", result)
	}
}

func TestFindLastRemoteMovieIDExpandsSearchRange(t *testing.T) {
	lastID := 120_000
	ids := make([]int, lastID)
	for i := range ids {
		ids[i] = i + 1
	}
	movieProvider := &movieProviderStub{ids: ids}

	result, err := FindLastRemoteMovieID(t.Context(), movieProvider)
	if err != nil {
		t.Fatalf("FindLastRemoteMovieID() error = %v, want nil", err)
	}
	if result != lastID {
		t.Errorf("FindLastRemoteMovieID() ID = %d, want %d", result, lastID)
	}
}

func TestFindLastRemoteMovieIDReturnsProviderError(t *testing.T) {
	providerErr := errors.New("movie provider unavailable")
	movieProvider := &movieProviderStub{
		ids: []int{100_000},
		err: providerErr,
	}

	result, err := FindLastRemoteMovieID(t.Context(), movieProvider)
	if !errors.Is(err, providerErr) {
		t.Errorf("FindLastRemoteMovieID() error = %v, want %v", err, providerErr)
	}
	if result != 0 {
		t.Errorf("FindLastRemoteMovieID() ID = %d, want 0", result)
	}
}
