package http

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/arinamklvch/go-courses/internal/domain"
	"github.com/arinamklvch/go-courses/internal/dto"
)

// @Summary Get the last available movie
// @Description Returns the movie with the highest ID stored in PostgreSQL. The external movie service is used only during startup synchronization.
// @Tags movies
// @Produce json,plain
// @Success 200 {object} dto.Movie "The stored movie with the highest ID"
// @Failure 404 {string} string "No movies found; plain-text error"
// @Failure 500 {string} string "Internal server error; plain-text error"
// @Failure 502 {string} string "Failed to read the last movie from the database; plain-text error"
// @Router /last-movie [get]
func (h *Handler) GetLastMovie(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	lastMovieResult, err := h.moviesUseCase.GetLastMovie(ctx)
	if ctx.Err() != nil {
		slog.Debug("HTTP request ended", "path", r.URL.Path, "error", ctx.Err())
		return
	}
	if err != nil {
		if errors.Is(err, domain.ErrMovieNotFound) {
			slog.Debug("no movies found", "path", r.URL.Path)
			http.Error(w, "no movies found", http.StatusNotFound)
			return
		}
		slog.Error("get last movie failed", "path", r.URL.Path, "error", err)
		status := http.StatusBadGateway
		if errors.Is(err, domain.ErrCreateMovieRequest) {
			status = http.StatusInternalServerError
		}
		http.Error(w, "failed to find last movie", status)
		return
	}

	lastMovieResponse := dto.Movie{
		ID:       lastMovieResult.ID,
		Title:    lastMovieResult.Title,
		Year:     lastMovieResult.Year,
		Director: lastMovieResult.Director,
	}

	w.Header().Set("Content-Type", "application/json")

	err = json.NewEncoder(w).Encode(lastMovieResponse)
	if err != nil {
		slog.Error("write HTTP JSON response failed", "path", r.URL.Path, "error", err)
	}
}
