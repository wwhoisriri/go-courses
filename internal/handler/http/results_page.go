package http

import (
	"html/template"
	"log/slog"
	"net/http"
	"strings"

	"github.com/arinamklvch/go-courses/internal/domain"
)

type resultsPageData struct {
	Query  string
	Movies []domain.Movie
}

func (h *Handler) ResultsPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if query == "" {
		slog.Warn("invalid HTTP search parameter", "path", r.URL.Path, "parameter", "q")
		http.Error(w, "query parameter 'q' is empty", http.StatusBadRequest)
		return
	}

	moviesFound, err := h.moviesUseCase.SearchMovies(ctx, query)
	if err != nil {
		slog.Error("search movies failed", "path", r.URL.Path, "error", err)
		http.Error(w, "failed to search movies", http.StatusInternalServerError)
		return
	}

	tmpl, err := template.ParseFiles("html/template/movies.html", "html/template/catalog_styles.html")
	if err != nil {
		http.Error(w, "failed to load results page", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	err = tmpl.Execute(w, resultsPageData{Query: query, Movies: moviesFound})
	if err != nil {
		slog.Error("failed to render results page", "error", err)
	}
}
