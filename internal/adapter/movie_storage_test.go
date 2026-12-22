package adapter

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"reflect"
	"slices"
	"strconv"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/wwhoisriri/go-courses/internal/db"
	"github.com/wwhoisriri/go-courses/internal/domain"
)

type movieStorageDBStub struct {
	args    []any
	rows    [][]any
	err     error
	scanErr error
	rowsErr error
}

func (s *movieStorageDBStub) Exec(_ context.Context, _ string, args ...any) (pgconn.CommandTag, error) {
	s.args = args
	return pgconn.CommandTag{}, s.err
}

func (s *movieStorageDBStub) Query(_ context.Context, _ string, args ...any) (pgx.Rows, error) {
	s.args = args
	return &movieStorageRowsStub{rows: s.rows, scanErr: s.scanErr, err: s.rowsErr}, s.err
}

func (s *movieStorageDBStub) QueryRow(context.Context, string, ...any) pgx.Row {
	if s.err != nil {
		return movieStorageRowStub{err: s.err}
	}
	if len(s.rows) == 0 {
		return movieStorageRowStub{err: pgx.ErrNoRows}
	}
	return movieStorageRowStub{values: s.rows[0], err: s.scanErr}
}

type movieStorageRowStub struct {
	values []any
	err    error
}

func (s movieStorageRowStub) Scan(dest ...any) error {
	if s.err != nil {
		return s.err
	}
	if len(dest) != len(s.values) {
		return fmt.Errorf("scan got %d destinations for %d values", len(dest), len(s.values))
	}
	for i, value := range s.values {
		reflect.ValueOf(dest[i]).Elem().Set(reflect.ValueOf(value))
	}
	return nil
}

type movieStorageRowsStub struct {
	pgx.Rows
	rows    [][]any
	read    int
	scanErr error
	err     error
}

func (s *movieStorageRowsStub) Next() bool {
	if s.read == len(s.rows) {
		return false
	}
	s.read++
	return true
}

func (s *movieStorageRowsStub) Scan(dest ...any) error {
	row := movieStorageRowStub{values: s.rows[s.read-1], err: s.scanErr}
	return row.Scan(dest...)
}

func (s *movieStorageRowsStub) Close() {}

func (s *movieStorageRowsStub) Err() error {
	return s.err
}

var movieWithMetadata = domain.Movie{
	ID:              3,
	Title:           "Solaris",
	Year:            1972,
	Director:        "Andrei Tarkovsky",
	Genre:           "Science fiction",
	DurationMinutes: 167,
	WikidataID:      "Q12345",
	PosterURL:       "https://example.com/solaris.jpg",
	Rating:          8.8,
}

func movieRowWithMetadata() []any {
	return []any{
		int64(3), "Solaris", int32(1972), "Andrei Tarkovsky",
		pgtype.Text{String: "Science fiction", Valid: true},
		pgtype.Int4{Int32: 167, Valid: true},
		pgtype.Text{String: "Q12345", Valid: true},
		pgtype.Text{String: "https://example.com/solaris.jpg", Valid: true},
		pgtype.Numeric{Int: big.NewInt(88), Exp: -1, Valid: true},
	}
}

func movieRowWithoutMetadata() []any {
	return []any{
		int64(7), "Stalker", int32(1979), "Andrei Tarkovsky",
		pgtype.Text{}, pgtype.Int4{}, pgtype.Text{}, pgtype.Text{}, pgtype.Numeric{},
	}
}

func TestMovieStorageInsertMovieWithMetadata(t *testing.T) {
	stub := &movieStorageDBStub{}
	storage := &MovieStorage{queries: db.New(stub), metrics: newTestDependencyMetrics()}
	movie := movieWithMetadata
	movie.Rating = 8.76

	err := storage.InsertMovie(t.Context(), movie)
	if err != nil {
		t.Fatalf("InsertMovie() error = %v, want nil", err)
	}
	want := movieRowWithMetadata()
	if !reflect.DeepEqual(stub.args, want) {
		t.Errorf("InsertMovie() SQL arguments = %+v, want %+v", stub.args, want)
	}
}

func TestMovieStorageInsertMovieStoresMissingMetadataAsNull(t *testing.T) {
	stub := &movieStorageDBStub{}
	storage := &MovieStorage{queries: db.New(stub), metrics: newTestDependencyMetrics()}
	movie := domain.Movie{ID: 7, Title: "Stalker", Year: 1979, Director: "Andrei Tarkovsky"}

	err := storage.InsertMovie(t.Context(), movie)
	if err != nil {
		t.Fatalf("InsertMovie() error = %v, want nil", err)
	}
	if len(stub.args) != 9 {
		t.Fatalf("InsertMovie() passed %d SQL arguments, want 9", len(stub.args))
	}
	want := movieRowWithoutMetadata()[:8]
	if !reflect.DeepEqual(stub.args[:8], want) {
		t.Errorf("InsertMovie() SQL arguments = %+v, want %+v before rating", stub.args[:8], want)
	}
	if rating, ok := stub.args[8].(pgtype.Numeric); !ok || rating.Valid {
		t.Errorf("InsertMovie() SQL rating = %+v, want a NULL numeric", stub.args[8])
	}
}

func TestMovieStorageInsertMovieReturnsConnectionError(t *testing.T) {
	connectionErr := errors.New("database unavailable")
	config, err := pgxpool.ParseConfig("postgres://localhost/movies")
	if err != nil {
		t.Fatal(err)
	}
	config.BeforeConnect = func(context.Context, *pgx.ConnConfig) error {
		return connectionErr
	}
	pool, err := pgxpool.NewWithConfig(t.Context(), config)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	storage := NewMovieStorage(pool, newTestDependencyMetrics())

	err = storage.InsertMovie(t.Context(), movieWithMetadata)
	if !errors.Is(err, connectionErr) {
		t.Errorf("InsertMovie() error = %v, want %v", err, connectionErr)
	}
}

func TestMovieStorageGetLastMovieReturnsMovie(t *testing.T) {
	stub := &movieStorageDBStub{rows: [][]any{movieRowWithMetadata()}}
	storage := &MovieStorage{queries: db.New(stub), metrics: newTestDependencyMetrics()}

	movie, err := storage.GetLastMovie(t.Context())
	if err != nil {
		t.Fatalf("GetLastMovie() error = %v, want nil", err)
	}
	if movie != movieWithMetadata {
		t.Errorf("GetLastMovie() = %+v, want %+v", movie, movieWithMetadata)
	}
}

func TestMovieStorageGetLastMovieReturnsNotFound(t *testing.T) {
	storage := &MovieStorage{queries: db.New(&movieStorageDBStub{}), metrics: newTestDependencyMetrics()}

	movie, err := storage.GetLastMovie(t.Context())
	if !errors.Is(err, domain.ErrMovieNotFound) {
		t.Errorf("GetLastMovie() error = %v, want %v", err, domain.ErrMovieNotFound)
	}
	if movie != (domain.Movie{}) {
		t.Errorf("GetLastMovie() = %+v, want zero-value movie", movie)
	}
}

func TestMovieStorageGetLastMovieReturnsDatabaseError(t *testing.T) {
	databaseErr := errors.New("query failed")
	storage := &MovieStorage{queries: db.New(&movieStorageDBStub{err: databaseErr}), metrics: newTestDependencyMetrics()}

	movie, err := storage.GetLastMovie(t.Context())
	if !errors.Is(err, databaseErr) {
		t.Errorf("GetLastMovie() error = %v, want %v", err, databaseErr)
	}
	if movie != (domain.Movie{}) {
		t.Errorf("GetLastMovie() = %+v, want zero-value movie", movie)
	}
}

func TestMovieStorageGetMoviesRangeReturnsMovies(t *testing.T) {
	stub := &movieStorageDBStub{rows: [][]any{movieRowWithMetadata(), movieRowWithoutMetadata()}}
	storage := &MovieStorage{queries: db.New(stub), metrics: newTestDependencyMetrics()}

	movies, err := storage.GetMoviesRange(t.Context(), 3, 7)
	if err != nil {
		t.Fatalf("GetMoviesRange() error = %v, want nil", err)
	}
	if want := []any{int64(3), int64(7)}; !reflect.DeepEqual(stub.args, want) {
		t.Errorf("GetMoviesRange() SQL arguments = %v, want %v", stub.args, want)
	}

	want := []domain.Movie{movieWithMetadata, {ID: 7, Title: "Stalker", Year: 1979, Director: "Andrei Tarkovsky"}}
	if !slices.Equal(movies, want) {
		t.Errorf("GetMoviesRange() = %+v, want %+v", movies, want)
	}
}

func TestMovieStorageGetMoviesByIDsReturnsMovies(t *testing.T) {
	stub := &movieStorageDBStub{rows: [][]any{movieRowWithMetadata()}}
	storage := &MovieStorage{queries: db.New(stub), metrics: newTestDependencyMetrics()}

	movies, err := storage.GetMoviesByIDs(t.Context(), []int{8, 3})
	if err != nil {
		t.Fatalf("GetMoviesByIDs() error = %v, want nil", err)
	}
	if want := []any{[]int64{8, 3}}; !reflect.DeepEqual(stub.args, want) {
		t.Errorf("GetMoviesByIDs() SQL arguments = %v, want %v", stub.args, want)
	}
	if want := []domain.Movie{movieWithMetadata}; !slices.Equal(movies, want) {
		t.Errorf("GetMoviesByIDs() = %+v, want %+v", movies, want)
	}
}

func TestMovieStorageGetMoviesForIndexReturnsEntries(t *testing.T) {
	stub := &movieStorageDBStub{rows: [][]any{{int64(3), "Solaris", "Andrei Tarkovsky"}}}
	storage := &MovieStorage{queries: db.New(stub), metrics: newTestDependencyMetrics()}

	entries, err := storage.GetMoviesForIndex(t.Context())
	if err != nil {
		t.Fatalf("GetMoviesForIndex() error = %v, want nil", err)
	}
	want := []domain.MovieIndexEntry{{ID: 3, Title: "Solaris", Director: "Andrei Tarkovsky"}}
	if !slices.Equal(entries, want) {
		t.Errorf("GetMoviesForIndex() = %+v, want %+v", entries, want)
	}
}

func TestMovieStorageGetSavedMoviesIDsReturnsIDs(t *testing.T) {
	stub := &movieStorageDBStub{rows: [][]any{{int64(3)}, {int64(7)}}}
	storage := &MovieStorage{queries: db.New(stub), metrics: newTestDependencyMetrics()}

	ids, err := storage.GetSavedMoviesIDs(t.Context())
	if err != nil {
		t.Fatalf("GetSavedMoviesIDs() error = %v, want nil", err)
	}
	want := []int{3, 7}
	if !slices.Equal(ids, want) {
		t.Errorf("GetSavedMoviesIDs() = %v, want %v", ids, want)
	}
}

func TestMovieStorageReturnsEmptyLists(t *testing.T) {
	storage := &MovieStorage{queries: db.New(&movieStorageDBStub{}), metrics: newTestDependencyMetrics()}
	ctx := t.Context()

	if movies, err := storage.GetMoviesRange(ctx, 3, 7); err != nil || movies == nil || len(movies) != 0 {
		t.Errorf("GetMoviesRange() = %+v, %v, want empty list and nil error", movies, err)
	}
	if movies, err := storage.GetMoviesByIDs(ctx, nil); err != nil || movies == nil || len(movies) != 0 {
		t.Errorf("GetMoviesByIDs() = %+v, %v, want empty list and nil error", movies, err)
	}
	if entries, err := storage.GetMoviesForIndex(ctx); err != nil || entries == nil || len(entries) != 0 {
		t.Errorf("GetMoviesForIndex() = %+v, %v, want empty list and nil error", entries, err)
	}
	if ids, err := storage.GetSavedMoviesIDs(ctx); err != nil || ids == nil || len(ids) != 0 {
		t.Errorf("GetSavedMoviesIDs() = %v, %v, want empty list and nil error", ids, err)
	}
}

func TestMovieStorageReturnsErrorsWhenReadingLists(t *testing.T) {
	databaseErr := errors.New("reading from database failed")
	tests := []struct {
		name string
		stub movieStorageDBStub
	}{
		{name: "query", stub: movieStorageDBStub{err: databaseErr}},
		{name: "scan", stub: movieStorageDBStub{rows: [][]any{{}}, scanErr: databaseErr}},
		{name: "iterate", stub: movieStorageDBStub{rowsErr: databaseErr}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			storage := &MovieStorage{queries: db.New(&test.stub), metrics: newTestDependencyMetrics()}
			ctx := t.Context()

			if movies, err := storage.GetMoviesRange(ctx, 3, 7); !errors.Is(err, databaseErr) || movies != nil {
				t.Errorf("GetMoviesRange() = %+v, %v, want nil and %v", movies, err, databaseErr)
			}
			if movies, err := storage.GetMoviesByIDs(ctx, []int{3}); !errors.Is(err, databaseErr) || movies != nil {
				t.Errorf("GetMoviesByIDs() = %+v, %v, want nil and %v", movies, err, databaseErr)
			}
			if entries, err := storage.GetMoviesForIndex(ctx); !errors.Is(err, databaseErr) || entries != nil {
				t.Errorf("GetMoviesForIndex() = %+v, %v, want nil and %v", entries, err, databaseErr)
			}
			if ids, err := storage.GetSavedMoviesIDs(ctx); !errors.Is(err, databaseErr) || ids != nil {
				t.Errorf("GetSavedMoviesIDs() = %v, %v, want nil and %v", ids, err, databaseErr)
			}
		})
	}
}

func TestMovieStorageReturnsRatingDecodeError(t *testing.T) {
	row := movieRowWithMetadata()
	row[8] = pgtype.Numeric{Int: big.NewInt(1), Exp: 309, Valid: true}
	storage := &MovieStorage{queries: db.New(&movieStorageDBStub{rows: [][]any{row}}), metrics: newTestDependencyMetrics()}
	ctx := t.Context()

	if movie, err := storage.GetLastMovie(ctx); !errors.Is(err, strconv.ErrRange) || movie != (domain.Movie{}) {
		t.Errorf("GetLastMovie() = %+v, %v, want zero-value movie and rating range error", movie, err)
	}
	if movies, err := storage.GetMoviesRange(ctx, 3, 7); !errors.Is(err, strconv.ErrRange) || movies != nil {
		t.Errorf("GetMoviesRange() = %+v, %v, want nil and rating range error", movies, err)
	}
	if movies, err := storage.GetMoviesByIDs(ctx, []int{3}); !errors.Is(err, strconv.ErrRange) || movies != nil {
		t.Errorf("GetMoviesByIDs() = %+v, %v, want nil and rating range error", movies, err)
	}
}
