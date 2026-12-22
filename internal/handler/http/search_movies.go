package http

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/wwhoisriri/go-courses/internal/dto"
	"github.com/wwhoisriri/go-courses/internal/logging"
)

func (h *Handler) SearchMovies(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := logging.RequestLogger(ctx)

	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if query == "" {
		logger.Warn("invalid HTTP search parameter", "path", r.URL.Path, "parameter", "q")
		http.Error(w, "query parameter 'q' is empty", http.StatusBadRequest)
		return
	}

	moviesFound, err := h.moviesUseCase.SearchMovies(ctx, query)
	if err != nil {
		logger.Error("search movies failed", "path", r.URL.Path, "error", err)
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
		logger.Error("write HTTP JSON response failed", "path", r.URL.Path, "error", err)
	}
}
