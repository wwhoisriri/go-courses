package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/wwhoisriri/go-courses/internal/domain"
)

type searchCacheStub struct {
	SearchCache
	savedKey    string
	savedMovies []domain.Movie
	movies      []domain.Movie
	inCache     bool
	getErr      error
	setErr      error
}

type indexStub struct {
	ids        []int
	findErr    error
	addedID    int
	addedWords []string
	addErr     error
}

func (c searchCacheStub) Get(context.Context, string) ([]domain.Movie, bool, error) {
	return c.movies, c.inCache, c.getErr
}

func (c *searchCacheStub) Set(_ context.Context, key string, movies []domain.Movie) error {
	c.savedKey = key
	c.savedMovies = movies
	return c.setErr
}

func (i *indexStub) FindMoviesIDs(context.Context, []string) ([]int, error) {
	return i.ids, i.findErr
}

func (i *indexStub) AddMovieToIndex(_ context.Context, id int, words []string) error {
	i.addedID = id
	i.addedWords = words
	return i.addErr
}

func (s storageStub) GetMoviesByIDs(context.Context, []int) ([]domain.Movie, error) {
	return s.movies, s.err
}

func TestSearchMoviesReturnsCachedMovie(t *testing.T) {
	m := &MovieService{
		metrics: NewBusinessMetrics(prometheus.NewRegistry()),
		SearchCache: &searchCacheStub{
			movies:  []domain.Movie{{Title: "Solaris"}},
			inCache: true,
		},
	}

	results, err := m.SearchMovies(t.Context(), "Solaris")
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].Title != "Solaris" {
		t.Errorf("got results %+v, want one result titled Solaris", results)
	}
}

func TestSearchMoviesReturnsCacheReadError(t *testing.T) {
	cacheErr := errors.New("cache unavailable")
	m := &MovieService{
		metrics: NewBusinessMetrics(prometheus.NewRegistry()),
		SearchCache: &searchCacheStub{
			getErr: cacheErr,
		},
	}

	results, err := m.SearchMovies(t.Context(), "Solaris")
	if !errors.Is(err, cacheErr) {
		t.Errorf("SearchMovies('Solaris') error = %v, want %v", err, cacheErr)
	}
	if results != nil {
		t.Errorf("got results %+v, want nil results", results)
	}
}

func TestSearchMoviesCachesResultsOnMiss(t *testing.T) {
	cache := &searchCacheStub{
		inCache: false,
	}
	m := &MovieService{
		metrics: NewBusinessMetrics(prometheus.NewRegistry()),
		MovieStorage: &storageStub{
			movies: []domain.Movie{{Title: "Solaris"}},
		},
		SearchCache: cache,
		MovieIndex: &indexStub{
			ids: []int{1},
		},
	}

	results, err := m.SearchMovies(t.Context(), "Solaris")
	if err != nil {
		t.Fatal(err)
	}

	if cache.savedKey != "Solaris" {
		t.Errorf("saved key = %q, want Solaris", cache.savedKey)
	}
	if len(cache.savedMovies) != 1 || cache.savedMovies[0].Title != "Solaris" {
		t.Errorf("expected Solaris in cache, got %v", cache.savedMovies)
	}

	if len(results) != 1 || results[0].Title != "Solaris" {
		t.Errorf("got results %+v, want one result titled Solaris", results)
	}
}

func TestSearchMoviesReturnsCacheWriteError(t *testing.T) {
	cacheErr := errors.New("cache unavailable")
	m := &MovieService{
		metrics: NewBusinessMetrics(prometheus.NewRegistry()),
		MovieStorage: &storageStub{
			movies: []domain.Movie{{Title: "Solaris"}},
		},
		SearchCache: &searchCacheStub{
			inCache: false,
			setErr:  cacheErr,
		},
		MovieIndex: &indexStub{
			ids: []int{1},
		},
	}

	results, err := m.SearchMovies(t.Context(), "Solaris")
	if !errors.Is(err, cacheErr) {
		t.Errorf("SearchMovies('Solaris') error = %v, want %v", err, cacheErr)
	}
	if results != nil {
		t.Errorf("got results %+v, want nil results", results)
	}
}

func TestSearchMoviesReturnsCachedEmptyResult(t *testing.T) {
	m := &MovieService{
		metrics: NewBusinessMetrics(prometheus.NewRegistry()),
		SearchCache: &searchCacheStub{
			movies:  []domain.Movie{},
			inCache: true,
		},
	}

	results, err := m.SearchMovies(t.Context(), "Solaris")
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 0 {
		t.Errorf("got results %+v, want empty result", results)
	}
}

func TestSearchMoviesReturnsIndexError(t *testing.T) {
	indexErr := errors.New("index unavailable")
	m := &MovieService{
		metrics: NewBusinessMetrics(prometheus.NewRegistry()),
		MovieIndex: &indexStub{
			findErr: indexErr,
		},
		SearchCache: &searchCacheStub{
			inCache: false,
		},
	}

	results, err := m.SearchMovies(t.Context(), "Solaris")
	if !errors.Is(err, indexErr) {
		t.Errorf("SearchMovies('Solaris') error = %v, want %v", err, indexErr)
	}
	if results != nil {
		t.Errorf("got results %+v, want nil results", results)
	}
}

func TestSearchMoviesReturnsStorageError(t *testing.T) {
	storageErr := errors.New("storage unavailable")
	m := &MovieService{
		metrics: NewBusinessMetrics(prometheus.NewRegistry()),
		MovieIndex: &indexStub{
			ids: []int{1},
		},
		SearchCache: &searchCacheStub{
			inCache: false,
		},
		MovieStorage: &storageStub{
			err: storageErr,
		},
	}

	results, err := m.SearchMovies(t.Context(), "Solaris")
	if !errors.Is(err, storageErr) {
		t.Errorf("SearchMovies('Solaris') error = %v, want %v", err, storageErr)
	}
	if results != nil {
		t.Errorf("got results %+v, want nil results", results)
	}
}
