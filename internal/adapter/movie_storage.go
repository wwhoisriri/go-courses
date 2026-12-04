package adapter

import (
	"context"
	"errors"
	"log/slog"

	"github.com/arinamklvch/go-courses/internal/db"
	"github.com/arinamklvch/go-courses/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MovieStorage struct {
	queries *db.Queries
}

func NewMovieStorage(pool *pgxpool.Pool) *MovieStorage {
	return &MovieStorage{
		queries: db.New(pool),
	}
}

func (m *MovieStorage) InsertMovie(ctx context.Context, movie domain.Movie) error {
	err := m.queries.InsertMovie(ctx, db.InsertMovieParams{
		ID:       int64(movie.ID),
		Title:    movie.Title,
		Year:     int32(movie.Year),
		Director: movie.Director,
	})
	if err != nil {
		slog.Debug("insert movie into database failed", "movie_id", movie.ID, "error", err)
		return err
	}

	return nil
}

func (m *MovieStorage) GetLastMovie(ctx context.Context) (domain.Movie, error) {
	lastMovie, err := m.queries.GetLastMovie(ctx)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Movie{}, domain.ErrMovieNotFound
		}
		slog.Debug("get last movie from database failed", "error", err)
		return domain.Movie{}, err
	}

	return domain.Movie{
		ID:       int(lastMovie.ID),
		Title:    lastMovie.Title,
		Year:     int(lastMovie.Year),
		Director: lastMovie.Director,
	}, nil
}

func (m *MovieStorage) GetMoviesRange(ctx context.Context, from int, to int) ([]domain.Movie, error) {
	dbMovies, err := m.queries.GetMoviesRange(ctx, db.GetMoviesRangeParams{
		From: int64(from),
		To:   int64(to),
	})
	if err != nil {
		slog.Debug("get movies range from database failed", "from", from, "to", to, "error", err)
		return nil, err
	}

	movies := make([]domain.Movie, 0, len(dbMovies))
	for _, dbMovie := range dbMovies {
		movies = append(movies, domain.Movie{
			ID:       int(dbMovie.ID),
			Title:    dbMovie.Title,
			Year:     int(dbMovie.Year),
			Director: dbMovie.Director,
		})
	}

	return movies, nil
}

func (m *MovieStorage) GetSavedMoviesIDs(ctx context.Context) ([]int, error) {
	ids, err := m.queries.GetSavedMoviesIDs(ctx)
	if err != nil {
		slog.Debug("get saved movie IDs from database failed", "error", err)
		return nil, err
	}

	intIDs := make([]int, 0, len(ids))
	for _, id := range ids {
		intIDs = append(intIDs, int(id))
	}

	return intIDs, nil
}

func (m *MovieStorage) GetMoviesForIndex(ctx context.Context) ([]domain.MovieIndexEntry, error) {
	dbMovies, err := m.queries.GetMoviesForIndex(ctx)
	if err != nil {
		return nil, err
	}

	movies := make([]domain.MovieIndexEntry, 0, len(dbMovies))
	for _, dbMovie := range dbMovies {
		movies = append(movies, domain.MovieIndexEntry{
			ID:       int(dbMovie.ID),
			Title:    dbMovie.Title,
			Director: dbMovie.Director,
		})
	}

	return movies, nil
}

func (m *MovieStorage) GetMoviesByIDs(ctx context.Context, ids []int) ([]domain.Movie, error) {
	dbIDs := make([]int64, 0, len(ids))
	for _, id := range ids {
		dbIDs = append(dbIDs, int64(id))
	}

	dbMovies, err := m.queries.GetMoviesByIDs(ctx, dbIDs)
	if err != nil {
		return nil, err
	}

	movies := make([]domain.Movie, 0, len(dbMovies))
	for _, dbMovie := range dbMovies {
		movies = append(movies, domain.Movie{
			ID:       int(dbMovie.ID),
			Title:    dbMovie.Title,
			Year:     int(dbMovie.Year),
			Director: dbMovie.Director,
		})
	}

	return movies, nil
}
