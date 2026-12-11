package usecase

import (
	"context"
	"fmt"

	"github.com/arinamklvch/go-courses/internal/domain"
)

func (m *MovieService) SearchMovies(ctx context.Context, query string) ([]domain.Movie, error) {
	// search in cache first
	cachedMovies, found, err := m.SearchCache.Get(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("read search cache: %w", err)
	}
	if found {
		return cachedMovies, nil
	}

	// if not found in cache -> search in index and put in cache
	normalizedQuery := domain.NormalizeWords(query)
	moviesIDs, err := m.MovieIndex.FindMoviesIDs(ctx, normalizedQuery)
	if err != nil {
		return nil, fmt.Errorf("find movie IDs in Redis index: %w", err)
	}

	movies, err := m.MovieStorage.GetMoviesByIDs(ctx, moviesIDs)
	if err != nil {
		return nil, fmt.Errorf("get movies by ID from PostgreSQL: %w", err)
	}

	err = m.SearchCache.Set(ctx, query, movies)
	if err != nil {
		return nil, fmt.Errorf("write search cache: %w", err)
	}

	return movies, nil
}
