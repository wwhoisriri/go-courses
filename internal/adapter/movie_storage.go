package adapter

import (
	"context"
	"errors"
	"log"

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
		log.Printf("insert movie into database (id=%d): %v", movie.ID, err)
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
		log.Printf("get last movie from database: %v", err)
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
		log.Printf("get movies range from database (from=%d, to=%d): %v", from, to, err)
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
		log.Printf("get saved movie IDs from database: %v", err)
		return nil, err
	}

	intIDs := make([]int, 0, len(ids))
	for _, id := range ids {
		intIDs = append(intIDs, int(id))
	}

	return intIDs, nil
}
