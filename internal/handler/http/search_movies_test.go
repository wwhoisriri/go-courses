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
	"github.com/wwhoisriri/go-courses/internal/usecase"
)

type moviesUseCaseStub struct {
	usecase.MoviesUseCase
	movies       []domain.Movie
	lastMovie    domain.Movie
	movieResults []domain.MovieResult
	successCount int
	err          error
}

func (s moviesUseCaseStub) SearchMovies(context.Context, string) ([]domain.Movie, error) {
	return s.movies, s.err
}

func TestSearchMoviesRejectsEmptyQuery(t *testing.T) {
	handler := NewHandler(nil).Routes(prometheus.NewRegistry())
	req := httptest.NewRequest(http.MethodGet, "/search", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestSearchMoviesWithQueryReturnsMovie(t *testing.T) {
	stub := moviesUseCaseStub{
		movies: []domain.Movie{{Title: "Solaris"}},
	}
	handler := NewHandler(stub).Routes(prometheus.NewRegistry())
	req := httptest.NewRequest(http.MethodGet, "/search?q=Solaris", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	contentType := rec.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", contentType)
	}

	var movies []dto.Movie
	err := json.Unmarshal(rec.Body.Bytes(), &movies)
	if err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(movies) != 1 || movies[0].Title != "Solaris" {
		t.Errorf("got movies %+v, want one movie titled Solaris", movies)
	}
}

func TestSearchMoviesReturnsEmptyList(t *testing.T) {
	stub := moviesUseCaseStub{}
	handler := NewHandler(stub).Routes(prometheus.NewRegistry())
	req := httptest.NewRequest(http.MethodGet, "/search?q=cjnSDJV", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var movies []dto.Movie
	err := json.Unmarshal(rec.Body.Bytes(), &movies)
	if err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if movies == nil || len(movies) != 0 {
		t.Errorf("got %+v, want empty list", movies)
	}
}

func TestSearchMoviesReturnsInternalServerError(t *testing.T) {
	stub := moviesUseCaseStub{err: errors.New("search failed")}
	handler := NewHandler(stub).Routes(prometheus.NewRegistry())
	req := httptest.NewRequest(http.MethodGet, "/search?q=Solaris", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}
