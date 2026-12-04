package usecase

import (
	"context"

	"github.com/arinamklvch/go-courses/internal/domain"
)

type MoviesUseCase interface {
	GetMoviesRange(ctx context.Context, from int, to int) ([]domain.MovieResult, int, error)
	GetLastMovie(ctx context.Context) (domain.Movie, error)
	SearchMovies(ctx context.Context, query string) ([]domain.Movie, error)
}
