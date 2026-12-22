package usecase

import (
	"context"
	"fmt"

	"github.com/wwhoisriri/go-courses/internal/domain"
	"github.com/wwhoisriri/go-courses/internal/logging"
)

func (m *MovieService) BuildIndexFromStorage(ctx context.Context) error {
	logger := logging.RequestLogger(ctx)
	logger.Info("movie index build started")

	moviesForIndex, err := m.MovieStorage.GetMoviesForIndex(ctx)
	if err != nil {
		return fmt.Errorf("get movies for index from PostgreSQL: %w", err)
	}

	for _, movieForIndex := range moviesForIndex {
		text := movieForIndex.Title + " " + movieForIndex.Director
		words := domain.NormalizeWords(text)

		err = m.MovieIndex.AddMovieToIndex(ctx, movieForIndex.ID, words)
		if err != nil {
			return fmt.Errorf("add movie %d to index: %w", movieForIndex.ID, err)
		}
	}

	logger.Info("movie index build completed", "movie_count", len(moviesForIndex))
	return nil
}
