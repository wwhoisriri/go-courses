package usecase

import (
	"context"

	"github.com/arinamklvch/go-courses/internal/domain"
)

type MovieStorage interface {
	InsertMovie(ctx context.Context, movie domain.Movie) error
	GetLastMovie(ctx context.Context) (domain.Movie, error)
	GetMoviesRange(ctx context.Context, from int, to int) ([]domain.Movie, error)
	GetSavedMoviesIDs(ctx context.Context) ([]int, error)
}
