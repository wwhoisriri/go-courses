package usecase

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/arinamklvch/go-courses/internal/domain"
)

func (m *MovieService) BuildIndexFromStorage(ctx context.Context) error {
	slog.Info("movie index build started")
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

	slog.Info("movie index build completed", "movie_count", len(moviesForIndex))
	return nil
}
