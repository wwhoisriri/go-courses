package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/wwhoisriri/go-courses/internal/domain"
	"github.com/wwhoisriri/go-courses/internal/dto"
	"github.com/wwhoisriri/go-courses/internal/logging"
)

// @Summary Load a range of movies
// @Description Reads movies from PostgreSQL in the inclusive ID range [from, to]. Each requested ID has a result containing either a stored movie or a movie-not-found error. Results are ordered by ID. Returns 200 if at least one movie is found, or 502 if none are found. The external movie service is used only during startup synchronization.
// @Tags movies
// @Produce json,plain
// @Param from query int true "First movie ID (inclusive)" minimum(1)
// @Param to query int true "Last movie ID (inclusive); must be greater than or equal to from" minimum(1)
// @Success 200 {array} dto.MovieResponse "At least one movie found; missing IDs have individual errors"
// @Failure 400 {string} string "Missing or invalid parameters, or from is greater than to; plain-text error"
// @Failure 500 {string} string "Failed to read movies from the database; plain-text error"
// @Failure 502 {array} dto.MovieResponse "No movies found; the array contains an error for each requested ID"
// @Router /load-movies [get]
func (h *Handler) GetMoviesRange(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := logging.RequestLogger(ctx)

	from, err := strconv.Atoi(r.URL.Query().Get("from"))
	if err != nil {
		logger.Warn("invalid HTTP range parameter", "path", r.URL.Path, "parameter", "from")
		http.Error(w, "query parameter 'from' must be a positive integer", http.StatusBadRequest)
		return
	}

	to, err := strconv.Atoi(r.URL.Query().Get("to"))
	if err != nil {
		logger.Warn("invalid HTTP range parameter", "path", r.URL.Path, "parameter", "to")
		http.Error(w, "query parameter 'to' must be an integer", http.StatusBadRequest)
		return
	}

	loadMoviesRangeResult, successCount, err := h.moviesUseCase.GetMoviesRange(ctx, from, to)
	if ctx.Err() != nil {
		logger.Warn("HTTP request ended", "path", r.URL.Path, "from", from, "to", to, "error", ctx.Err())
		return
	}
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrIncorrectID):
			logger.Warn("invalid HTTP movie range", "path", r.URL.Path, "from", from, "to", to, "error", err)
			http.Error(w, "query parameter 'from' must be a positive integer", http.StatusBadRequest)
		case errors.Is(err, domain.ErrInvalidRange):
			logger.Warn("invalid HTTP movie range", "path", r.URL.Path, "from", from, "to", to, "error", err)
			http.Error(w, "query parameter 'from' must be less than or equal to 'to'", http.StatusBadRequest)
		default:
			logger.Error("get movies range failed", "path", r.URL.Path, "from", from, "to", to, "error", err)
			http.Error(w, "failed to load movies", http.StatusInternalServerError)
		}
		return
	}

	logger.Debug("HTTP movie range read", "path", r.URL.Path, "from", from, "to", to, "found", successCount, "requested", to-from+1)

	loadMoviesRangeResponse := make([]dto.MovieResponse, 0, len(loadMoviesRangeResult))
	for _, movieResult := range loadMoviesRangeResult {
		if movieResult.Error != nil {
			loadMoviesRangeResponse = append(loadMoviesRangeResponse, dto.MovieResponse{
				ID:    movieResult.ID,
				Error: movieResult.Error.Error(),
			})
			continue
		}
		dtoMovie := dto.Movie(movieResult.Movie)
		loadMoviesRangeResponse = append(loadMoviesRangeResponse, dto.MovieResponse{
			ID:    movieResult.ID,
			Movie: &dtoMovie,
		})
	}

	w.Header().Set("Content-Type", "application/json")

	if successCount == 0 {
		logger.Warn("no movies found in range", "path", r.URL.Path, "from", from, "to", to)
		w.WriteHeader(http.StatusBadGateway)
	}

	err = json.NewEncoder(w).Encode(loadMoviesRangeResponse)
	if err != nil {
		logger.Error("write HTTP JSON response failed", "path", r.URL.Path, "from", from, "to", to, "error", err)
	}
}
