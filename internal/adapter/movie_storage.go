package adapter

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/big"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/wwhoisriri/go-courses/internal/db"
	"github.com/wwhoisriri/go-courses/internal/domain"
)

type MovieStorage struct {
	queries *db.Queries
	metrics *DependencyMetrics
}

func NewMovieStorage(pool *pgxpool.Pool, metrics *DependencyMetrics) *MovieStorage {
	return &MovieStorage{
		queries: db.New(pool),
		metrics: metrics,
	}
}

func (m *MovieStorage) InsertMovie(ctx context.Context, movie domain.Movie) error {
	startedAt := time.Now()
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
	recordDependencyCall(ctx, m.metrics, "postgresql", "insert_movie", startedAt, err, "movie_id", movie.ID)
	return err
}

func (m *MovieStorage) GetLastMovie(ctx context.Context) (domain.Movie, error) {
	startedAt := time.Now()
	lastMovie, err := m.queries.GetLastMovie(ctx)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			recordDependencyCall(ctx, m.metrics, "postgresql", "get_last_movie", startedAt, nil, "found", false)
			return domain.Movie{}, domain.ErrMovieNotFound
		}
		recordDependencyCall(ctx, m.metrics, "postgresql", "get_last_movie", startedAt, err)
		return domain.Movie{}, err
	}

	lastMovieList, err := mapDbMoviesToDomainMovies([]db.Movie{lastMovie})
	if err != nil {
		recordDependencyCall(ctx, m.metrics, "postgresql", "get_last_movie", startedAt, err, "movie_id", lastMovie.ID)
		return domain.Movie{}, err
	}

	recordDependencyCall(ctx, m.metrics, "postgresql", "get_last_movie", startedAt, nil, "movie_id", lastMovie.ID, "found", true)
	return lastMovieList[0], nil
}

func (m *MovieStorage) GetMoviesRange(ctx context.Context, from int, to int) ([]domain.Movie, error) {
	startedAt := time.Now()
	dbMovies, err := m.queries.GetMoviesRange(ctx, db.GetMoviesRangeParams{
		From: int64(from),
		To:   int64(to),
	})
	if err != nil {
		recordDependencyCall(ctx, m.metrics, "postgresql", "get_movies_range", startedAt, err, "from", from, "to", to)
		return nil, err
	}

	movies, err := mapDbMoviesToDomainMovies(dbMovies)
	if err != nil {
		recordDependencyCall(ctx, m.metrics, "postgresql", "get_movies_range", startedAt, err, "from", from, "to", to)
		return nil, err
	}

	recordDependencyCall(ctx, m.metrics, "postgresql", "get_movies_range", startedAt, nil, "from", from, "to", to, "result_count", len(movies))
	return movies, nil
}

func (m *MovieStorage) GetSavedMoviesIDs(ctx context.Context) ([]int, error) {
	startedAt := time.Now()
	ids, err := m.queries.GetSavedMoviesIDs(ctx)
	if err != nil {
		recordDependencyCall(ctx, m.metrics, "postgresql", "get_saved_movies_ids", startedAt, err)
		return nil, err
	}

	intIDs := make([]int, 0, len(ids))
	for _, id := range ids {
		intIDs = append(intIDs, int(id))
	}

	recordDependencyCall(ctx, m.metrics, "postgresql", "get_saved_movies_ids", startedAt, nil, "result_count", len(intIDs))
	return intIDs, nil
}

func (m *MovieStorage) GetMoviesForIndex(ctx context.Context) ([]domain.MovieIndexEntry, error) {
	startedAt := time.Now()
	dbMovies, err := m.queries.GetMoviesForIndex(ctx)
	if err != nil {
		recordDependencyCall(ctx, m.metrics, "postgresql", "get_movies_for_index", startedAt, err)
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

	recordDependencyCall(ctx, m.metrics, "postgresql", "get_movies_for_index", startedAt, nil, "result_count", len(movies))
	return movies, nil
}

func (m *MovieStorage) GetMoviesByIDs(ctx context.Context, ids []int) ([]domain.Movie, error) {
	startedAt := time.Now()
	dbIDs := make([]int64, 0, len(ids))
	for _, id := range ids {
		dbIDs = append(dbIDs, int64(id))
	}

	dbMovies, err := m.queries.GetMoviesByIDs(ctx, dbIDs)
	if err != nil {
		recordDependencyCall(ctx, m.metrics, "postgresql", "get_movies_by_ids", startedAt, err, "requested_count", len(ids))
		return nil, err
	}

	movies, err := mapDbMoviesToDomainMovies(dbMovies)
	if err != nil {
		recordDependencyCall(ctx, m.metrics, "postgresql", "get_movies_by_ids", startedAt, err, "requested_count", len(ids))
		return nil, err
	}

	recordDependencyCall(ctx, m.metrics, "postgresql", "get_movies_by_ids", startedAt, nil, "requested_count", len(ids), "result_count", len(movies))
	return movies, nil
}

func (m *MovieStorage) GetMovieCountsByYear(ctx context.Context) ([]domain.MovieYearCount, error) {
	startedAt := time.Now()

	rows, err := m.queries.GetMovieCountsByYear(ctx)
	recordDependencyCall(ctx, m.metrics, "postgresql", "get_movie_counts_by_year", startedAt, err)

	if err != nil {
		return nil, err
	}

	counts := make([]domain.MovieYearCount, 0, len(rows))
	for _, row := range rows {
		counts = append(counts, domain.MovieYearCount{
			Year:  int(row.Year),
			Count: row.MovieCount,
		})
	}

	return counts, nil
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
