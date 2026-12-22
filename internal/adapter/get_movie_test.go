package adapter

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/wwhoisriri/go-courses/internal/domain"
)

func TestGetMovieReturnsMovie(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/1/info.0.json" {
			t.Errorf("request = %s %s, want GET /1/info.0.json", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":1,"title":"Solaris"}`))
	}))
	defer server.Close()
	client := NewMovieClient(server.Client(), server.URL+"/", newTestDependencyMetrics())

	movie, err := client.GetMovie(t.Context(), 1)
	if err != nil {
		t.Fatalf("GetMovie() error = %v, want nil", err)
	}

	want := domain.Movie{ID: 1, Title: "Solaris"}
	if movie != want {
		t.Errorf("GetMovie() = %+v, want %+v", movie, want)
	}
}

func TestGetMovieReturnsMovieWithMetadata(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id": 1,
			"title": "Solaris",
			"year": 1972,
			"director": "Andrei Tarkovsky",
			"genre": "Science fiction",
			"duration_minutes": 167,
			"wikidata_id": "Q12345",
			"poster_image_url": "https://example.com/solaris.jpg",
			"ratings": 8.1
		}`))
	}))
	defer server.Close()
	client := NewMovieClient(server.Client(), server.URL, newTestDependencyMetrics())

	movie, err := client.GetMovie(t.Context(), 1)
	if err != nil {
		t.Fatalf("GetMovie() error = %v, want nil", err)
	}

	want := domain.Movie{
		ID:              1,
		Title:           "Solaris",
		Year:            1972,
		Director:        "Andrei Tarkovsky",
		Genre:           "Science fiction",
		DurationMinutes: 167,
		WikidataID:      "Q12345",
		PosterURL:       "https://example.com/solaris.jpg",
		Rating:          8.1,
	}
	if movie != want {
		t.Errorf("GetMovie() = %+v, want %+v", movie, want)
	}
}

func TestGetMovieReturnsNotFound(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()
	client := NewMovieClient(server.Client(), server.URL, newTestDependencyMetrics())

	movie, err := client.GetMovie(t.Context(), 1)
	if !errors.Is(err, domain.ErrMovieNotFound) {
		t.Errorf("GetMovie() error = %v, want %v", err, domain.ErrMovieNotFound)
	}
	if movie != (domain.Movie{}) {
		t.Errorf("GetMovie() = %+v, want zero-value movie", movie)
	}
}

func TestGetMovieReturnsUpstreamStatusError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()
	client := NewMovieClient(server.Client(), server.URL, newTestDependencyMetrics())

	movie, err := client.GetMovie(t.Context(), 1)
	if err == nil || !strings.Contains(err.Error(), "HTTP 503") {
		t.Errorf("GetMovie() error = %v, want an upstream HTTP 503 error", err)
	}
	if movie != (domain.Movie{}) {
		t.Errorf("GetMovie() = %+v, want zero-value movie", movie)
	}
}

func TestGetMovieReturnsInvalidJSONError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":]}`))
	}))
	defer server.Close()
	client := NewMovieClient(server.Client(), server.URL, newTestDependencyMetrics())

	movie, err := client.GetMovie(t.Context(), 1)
	var syntaxErr *json.SyntaxError
	if !errors.As(err, &syntaxErr) {
		t.Errorf("GetMovie() error = %v, want a JSON syntax error", err)
	}
	if movie != (domain.Movie{}) {
		t.Errorf("GetMovie() = %+v, want zero-value movie", movie)
	}
}

func TestGetMovieReturnsRequestCreationError(t *testing.T) {
	client := NewMovieClient(http.DefaultClient, "http://invalid host", newTestDependencyMetrics())

	movie, err := client.GetMovie(t.Context(), 1)
	if !errors.Is(err, domain.ErrCreateMovieRequest) {
		t.Errorf("GetMovie() error = %v, want %v", err, domain.ErrCreateMovieRequest)
	}
	if movie != (domain.Movie{}) {
		t.Errorf("GetMovie() = %+v, want zero-value movie", movie)
	}
}

func TestGetMovieReturnsCanceledRequestError(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()
	client := NewMovieClient(server.Client(), server.URL, newTestDependencyMetrics())
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	movie, err := client.GetMovie(ctx, 1)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("GetMovie() error = %v, want %v", err, context.Canceled)
	}
	if movie != (domain.Movie{}) {
		t.Errorf("GetMovie() = %+v, want zero-value movie", movie)
	}
}
