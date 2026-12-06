package http

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"

	"github.com/arinamklvch/go-courses/internal/dto"
)

func (h *Handler) SearchMovies(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	query := strings.TrimSpace(string(r.URL.Query().Get("q")))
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

	w.Header().Set("Content-Type", "application/json")

	moviesFoundResponse := make([]dto.Movie, 0, len(moviesFound))
	for _, movie := range moviesFound {
		moviesFoundResponse = append(moviesFoundResponse, dto.Movie(movie))
	}

	err = json.NewEncoder(w).Encode(moviesFoundResponse)
	if err != nil {
		slog.Error("write HTTP JSON response failed", "path", r.URL.Path, "error", err)
	}
}
