package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/wwhoisriri/go-courses/internal/domain"
	"github.com/wwhoisriri/go-courses/internal/dto"
)

func (s moviesUseCaseStub) GetLastMovie(context.Context) (domain.Movie, error) {
	return s.lastMovie, s.err
}

func TestGetLastMovieReturnsMovie(t *testing.T) {
	movie := domain.Movie{
		ID:              3,
		Title:           "Solaris",
		Year:            1972,
		Director:        "Andrei Tarkovsky",
		Genre:           "Science fiction",
		DurationMinutes: 167,
		WikidataID:      "Q123",
		PosterURL:       "https://example.com/solaris.jpg",
		Rating:          8.1,
	}
	stub := moviesUseCaseStub{lastMovie: movie}
	handler := NewHandler(stub).Routes(prometheus.NewRegistry())
	req := httptest.NewRequest(http.MethodGet, "/last-movie", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	contentType := rec.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", contentType)
	}

	var got dto.Movie
	err := json.Unmarshal(rec.Body.Bytes(), &got)
	if err != nil {
		t.Fatal(err)
	}
	if want := dto.Movie(movie); got != want {
		t.Errorf("got movie %+v, want %+v", got, want)
	}
}

func TestGetLastMovieReturnsNotFound(t *testing.T) {
	stub := moviesUseCaseStub{
		err: domain.ErrMovieNotFound,
	}
	handler := NewHandler(stub).Routes(prometheus.NewRegistry())
	req := httptest.NewRequest(http.MethodGet, "/last-movie", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}
