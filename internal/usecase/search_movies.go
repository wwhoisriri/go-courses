package usecase

import (
	"context"
	"fmt"

	"github.com/wwhoisriri/go-courses/internal/domain"
	"github.com/wwhoisriri/go-courses/internal/logging"
)

func (m *MovieService) SearchMovies(ctx context.Context, query string) ([]domain.Movie, error) {
	logger := logging.RequestLogger(ctx).With("query", query)
	logger.Info("movie search started")

	// search in cache first
	cachedMovies, found, err := m.SearchCache.Get(ctx, query)
	if err != nil {
		m.metrics.recordSearch(0, err)
		return nil, fmt.Errorf("read search cache: %w", err)
	}
	if found {
		logger.Info("movie search completed", "result_count", len(cachedMovies), "cache_hit", true)
		m.metrics.recordSearch(len(cachedMovies), nil)
		return cachedMovies, nil
	}

	// if not found in cache -> search in index and put in cache
	normalizedQuery := domain.NormalizeWords(query)
	moviesIDs, err := m.MovieIndex.FindMoviesIDs(ctx, normalizedQuery)
	if err != nil {
		m.metrics.recordSearch(0, err)
		return nil, fmt.Errorf("find movie IDs in Redis index: %w", err)
	}

	movies, err := m.MovieStorage.GetMoviesByIDs(ctx, moviesIDs)
	if err != nil {
		m.metrics.recordSearch(0, err)
		return nil, fmt.Errorf("get movies by ID from PostgreSQL: %w", err)
	}

	err = m.SearchCache.Set(ctx, query, movies)
	if err != nil {
		m.metrics.recordSearch(0, err)
		return nil, fmt.Errorf("write search cache: %w", err)
	}

	logger.Info("movie search completed", "result_count", len(movies), "cache_hit", false)
	m.metrics.recordSearch(len(movies), nil)
	return movies, nil
}
