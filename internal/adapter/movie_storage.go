package adapter

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"math/big"

	"github.com/arinamklvch/go-courses/internal/db"
	"github.com/arinamklvch/go-courses/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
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
		Genre: pgtype.Text{
			String: movie.Genre,
			Valid:  movie.Genre != "",
		},
		DurationMinutes: pgtype.Int4{
			Int32: int32(movie.DurationMinutes),
			Valid: movie.DurationMinutes != 0,
		},
		WikidataID: pgtype.Text{
			String: movie.WikidataID,
			Valid:  movie.WikidataID != "",
		},
		PosterUrl: pgtype.Text{
			String: movie.PosterURL,
			Valid:  movie.PosterURL != "",
		},
		Rating: pgtype.Numeric{
			Int:   big.NewInt(int64(math.Round(float64(movie.Rating) * 10))),
			Exp:   -1,
			Valid: movie.Rating != 0,
		},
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

	lastMovieList, err := mapDbMoviesToDomainMovies([]db.Movie{lastMovie})
	if err != nil {
		return domain.Movie{}, err
	}

	return lastMovieList[0], nil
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

	movies, err := mapDbMoviesToDomainMovies(dbMovies)
	if err != nil {
		return nil, err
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

	movies, err := mapDbMoviesToDomainMovies(dbMovies)
	if err != nil {
		return nil, err
	}

	return movies, nil
}

func mapDbMoviesToDomainMovies(dbMovies []db.Movie) ([]domain.Movie, error) {
	movies := make([]domain.Movie, 0, len(dbMovies))
	for _, dbMovie := range dbMovies {
		dbRating, err := dbMovie.Rating.Float64Value()
		if err != nil {
			return nil, fmt.Errorf("decode rating for movie %d: %w", dbMovie.ID, err)
		}

		movies = append(movies, domain.Movie{
			ID:              int(dbMovie.ID),
			Title:           dbMovie.Title,
			Year:            int(dbMovie.Year),
			Director:        dbMovie.Director,
			Genre:           dbMovie.Genre.String,
			DurationMinutes: int(dbMovie.DurationMinutes.Int32),
			WikidataID:      dbMovie.WikidataID.String,
			PosterURL:       dbMovie.PosterUrl.String,
			Rating:          float32(dbRating.Float64),
		})
	}

	return movies, nil
}
