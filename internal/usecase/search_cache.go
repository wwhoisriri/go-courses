package usecase

import (
	"context"

	"github.com/arinamklvch/go-courses/internal/domain"
)

type SearchCache interface {
	Get(ctx context.Context, key string) ([]domain.Movie, bool, error)
	Set(ctx context.Context, key string, movies []domain.Movie) error
	Clear(ctx context.Context) error
}
