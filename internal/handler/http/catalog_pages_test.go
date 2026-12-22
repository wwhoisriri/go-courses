package http

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/wwhoisriri/go-courses/internal/domain"
)

func TestSearchPageRendersSearchForm(t *testing.T) {
	t.Chdir("../../..")
	handler := NewHandler(nil).Routes(prometheus.NewRegistry())
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if contentType := rec.Header().Get("Content-Type"); contentType != "text/html; charset=utf-8" {
		t.Errorf("Content-Type = %q, want text/html; charset=utf-8", contentType)
	}

	for _, want := range []string{`action="/results"`, `method="get"`, `name="q"`} {
		if !strings.Contains(rec.Body.String(), want) {
			t.Errorf("search form is missing %q", want)
		}
	}
}

func TestResultsPageRendersMovie(t *testing.T) {
	t.Chdir("../../..")
	stub := moviesUseCaseStub{
		movies: []domain.Movie{{Title: "Solaris", PosterURL: "https://example.com/solaris.jpg", Rating: 8.5}},
	}
	handler := NewHandler(stub).Routes(prometheus.NewRegistry())
	req := httptest.NewRequest(http.MethodGet, "/results?q=Solaris", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if contentType := rec.Header().Get("Content-Type"); contentType != "text/html; charset=utf-8" {
		t.Errorf("Content-Type = %q, want text/html; charset=utf-8", contentType)
	}

	for _, want := range []string{`value="Solaris"`, `<h2>Solaris</h2>`, `src="https://example.com/solaris.jpg"`, `8.5</span>`} {
		if !strings.Contains(rec.Body.String(), want) {
			t.Errorf("results page is missing %q", want)
		}
	}
}

func TestResultsPageShowsNoMatchingMovies(t *testing.T) {
	t.Chdir("../../..")
	handler := NewHandler(moviesUseCaseStub{}).Routes(prometheus.NewRegistry())
	req := httptest.NewRequest(http.MethodGet, "/results?q=Unknown", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if !strings.Contains(rec.Body.String(), "No movies found") {
		t.Error("results page is missing the no movies found message")
	}
}
