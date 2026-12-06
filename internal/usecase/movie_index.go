package usecase

import (
	"context"
)

type MovieIndex interface {
	AddMovieToIndex(ctx context.Context, id int, words []string) error
	FindMoviesIDs(ctx context.Context, query []string) ([]int, error)
}
