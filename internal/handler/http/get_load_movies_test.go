package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/wwhoisriri/go-courses/internal/domain"
	"github.com/wwhoisriri/go-courses/internal/dto"
)

func (s moviesUseCaseStub) GetMoviesRange(context.Context, int, int) ([]domain.MovieResult, int, error) {
	return s.movieResults, s.successCount, s.err
}

func TestLoadMoviesReturnsMovie(t *testing.T) {
	movie := domain.Movie{
		ID:              1,
		Title:           "Solaris",
		Year:            1972,
		Director:        "Andrei Tarkovsky",
		Genre:           "Drama",
		DurationMinutes: 167,
		WikidataID:      "Q12345",
		PosterURL:       "https://example.com/solaris.jpg",
		Rating:          8.1,
	}
	stub := moviesUseCaseStub{
		movieResults: []domain.MovieResult{
			{ID: movie.ID, Movie: movie},
		},
		successCount: 1,
	}
	handler := NewHandler(stub).Routes(prometheus.NewRegistry())
	req := httptest.NewRequest(http.MethodGet, "/load-movies?from=1&to=1", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if contentType := rec.Header().Get("Content-Type"); contentType != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", contentType)
	}

	var results []dto.MovieResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &results); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("got %d results, want 1", len(results))
	}

	result := results[0]
	if result.Movie == nil || result.Error != "" {
		t.Fatalf("got response %s, want a movie without an error", rec.Body.String())
	}
	got := *result.Movie
	got.ID = result.ID
	if want := dto.Movie(movie); got != want {
		t.Errorf("got movie %+v, want %+v", got, want)
	}
}

func TestLoadMoviesReturnsMovieAndNotFoundError(t *testing.T) {
	stub := moviesUseCaseStub{
		movieResults: []domain.MovieResult{
			{ID: 1, Movie: domain.Movie{ID: 1, Title: "Solaris"}},
			{ID: 2, Error: domain.ErrMovieNotFound},
		},
		successCount: 1,
	}
	handler := NewHandler(stub).Routes(prometheus.NewRegistry())
	req := httptest.NewRequest(http.MethodGet, "/load-movies?from=1&to=2", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var results []dto.MovieResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &results); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("got %d results, want 2", len(results))
	}

	movie := results[0]
	if movie.ID != 1 || movie.Movie == nil || movie.Title != "Solaris" || movie.Error != "" {
		t.Errorf("got response %s, want the first result to be movie 1 titled Solaris without an error", rec.Body.String())
	}

	missing := results[1]
	if missing.ID != 2 || missing.Movie != nil || missing.Error != domain.ErrMovieNotFound.Error() {
		t.Errorf("got response %s, want the second result to be a not-found error for ID 2", rec.Body.String())
	}
}

func TestLoadMoviesReturnsBadGatewayWhenNoMoviesFound(t *testing.T) {
	stub := moviesUseCaseStub{
		movieResults: []domain.MovieResult{
			{ID: 1, Error: domain.ErrMovieNotFound},
			{ID: 2, Error: domain.ErrMovieNotFound},
		},
	}
	handler := NewHandler(stub).Routes(prometheus.NewRegistry())
	req := httptest.NewRequest(http.MethodGet, "/load-movies?from=1&to=2", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadGateway)
	}

	var results []dto.MovieResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &results); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("got %d results, want 2", len(results))
	}

	for i, result := range results {
		wantID := i + 1
		if result.ID != wantID || result.Movie != nil || result.Error != domain.ErrMovieNotFound.Error() {
			t.Errorf("got response %s, want a not-found error for ID %d at index %d", rec.Body.String(), wantID, i)
		}
	}
}

func TestLoadMoviesRejectsNonNumericFrom(t *testing.T) {
	handler := NewHandler(nil).Routes(prometheus.NewRegistry())
	req := httptest.NewRequest(http.MethodGet, "/load-movies?from=abc&to=2", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestLoadMoviesRejectsMissingTo(t *testing.T) {
	handler := NewHandler(nil).Routes(prometheus.NewRegistry())
	req := httptest.NewRequest(http.MethodGet, "/load-movies?from=1", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestLoadMoviesRejectsInvalidRange(t *testing.T) {
	stub := moviesUseCaseStub{err: domain.ErrInvalidRange}
	handler := NewHandler(stub).Routes(prometheus.NewRegistry())
	req := httptest.NewRequest(http.MethodGet, "/load-movies?from=3&to=1", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestLoadMoviesRejectsNonPositiveFrom(t *testing.T) {
	stub := moviesUseCaseStub{err: domain.ErrIncorrectID}
	handler := NewHandler(stub).Routes(prometheus.NewRegistry())
	req := httptest.NewRequest(http.MethodGet, "/load-movies?from=0&to=1", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestLoadMoviesReturnsInternalServerError(t *testing.T) {
	stub := moviesUseCaseStub{err: errors.New("storage failed")}
	handler := NewHandler(stub).Routes(prometheus.NewRegistry())
	req := httptest.NewRequest(http.MethodGet, "/load-movies?from=1&to=2", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}
