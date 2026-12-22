package usecase

import (
	"context"

	"github.com/wwhoisriri/go-courses/internal/domain"
)

type MoviesUseCase interface {
	GetMoviesRange(ctx context.Context, from int, to int) ([]domain.MovieResult, int, error)
	GetLastMovie(ctx context.Context) (domain.Movie, error)
	SearchMovies(ctx context.Context, query string) ([]domain.Movie, error)
}

type MovieIndex interface {
	AddMovieToIndex(ctx context.Context, id int, words []string) error
	FindMoviesIDs(ctx context.Context, query []string) ([]int, error)
}

type MovieProvider interface {
	GetMovie(ctx context.Context, id int) (domain.Movie, error)
}

type SearchCache interface {
	Get(ctx context.Context, key string) ([]domain.Movie, bool, error)
	Set(ctx context.Context, key string, movies []domain.Movie) error
	Clear(ctx context.Context) error
}

type MovieStorage interface {
	InsertMovie(ctx context.Context, movie domain.Movie) error
	GetLastMovie(ctx context.Context) (domain.Movie, error)
	GetMoviesRange(ctx context.Context, from int, to int) ([]domain.Movie, error)
	GetSavedMoviesIDs(ctx context.Context) ([]int, error)
	GetMoviesForIndex(ctx context.Context) ([]domain.MovieIndexEntry, error)
	GetMoviesByIDs(ctx context.Context, ids []int) ([]domain.Movie, error)
	GetMovieCountsByYear(ctx context.Context) ([]domain.MovieYearCount, error)
}
