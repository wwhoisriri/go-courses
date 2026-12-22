package usecase

import (
	"context"
	"fmt"

	"github.com/wwhoisriri/go-courses/internal/domain"
)

func (m *MovieService) GetMoviesRange(ctx context.Context, from int, to int) ([]domain.MovieResult, int, error) {
	if from <= 0 {
		return nil, 0, domain.ErrIncorrectID
	}
	if from > to {
		return nil, 0, domain.ErrInvalidRange
	}

	moviesRange, err := m.MovieStorage.GetMoviesRange(ctx, from, to)
	if err != nil {
		return nil, 0, fmt.Errorf("get movies range from database (from=%d, to=%d): %w", from, to, err)
	}

	idToMovie := make(map[int]domain.Movie, len(moviesRange))
	for _, movie := range moviesRange {
		idToMovie[movie.ID] = movie
	}

	movieResults := make([]domain.MovieResult, 0, to-from+1)
	successCount := 0

	for id := from; id <= to; id++ {
		movie, ok := idToMovie[id]
		if !ok {
			movieResults = append(movieResults, domain.MovieResult{
				ID:    id,
				Error: domain.ErrMovieNotFound,
			})
			continue
		}
		movieResults = append(movieResults, domain.MovieResult{
			ID:    id,
			Movie: movie,
		})
		successCount++
	}

	m.metrics.recordMovieLookup(successCount, len(movieResults)-successCount)

	return movieResults, successCount, nil
}
