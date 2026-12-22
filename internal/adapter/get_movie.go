package adapter

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/wwhoisriri/go-courses/internal/domain"
)

type movieResponse struct {
	ID              int     `json:"id"`
	Title           string  `json:"title"`
	Year            int     `json:"year"`
	Director        string  `json:"director"`
	Genre           string  `json:"genre"`
	DurationMinutes int     `json:"duration_minutes"`
	WikidataID      string  `json:"wikidata_id"`
	PosterURL       string  `json:"poster_image_url"`
	Rating          float32 `json:"ratings"`
}

func (c *MovieClient) GetMovie(ctx context.Context, filmID int) (domain.Movie, error) {
	startedAt := time.Now()
	url := fmt.Sprintf("%s/%d/info.0.json", strings.TrimRight(c.movieBaseURL, "/"), filmID)

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		recordDependencyCall(ctx, c.metrics, "movie_stand", "get_movie", startedAt, err, "movie_id", filmID, "stage", "create_request")
		return domain.Movie{}, fmt.Errorf("movie %d: %w: %w", filmID, domain.ErrCreateMovieRequest, err)
	}

	response, err := c.client.Do(request)
	if err != nil {
		recordDependencyCall(ctx, c.metrics, "movie_stand", "get_movie", startedAt, err, "movie_id", filmID, "stage", "send_request")
		return domain.Movie{}, fmt.Errorf("movie %d: send HTTP request: %w", filmID, err)
	}
	defer func() {
		_ = response.Body.Close()
	}()

	if response.StatusCode == http.StatusNotFound {
		recordDependencyCall(ctx, c.metrics, "movie_stand", "get_movie", startedAt, nil, "movie_id", filmID, "status_code", response.StatusCode, "found", false)
		return domain.Movie{}, fmt.Errorf("movie %d: %w", filmID, domain.ErrMovieNotFound)
	}
	if response.StatusCode != http.StatusOK {
		err := fmt.Errorf("movie %d: upstream returned HTTP %d", filmID, response.StatusCode)
		recordDependencyCall(ctx, c.metrics, "movie_stand", "get_movie", startedAt, err, "movie_id", filmID, "status_code", response.StatusCode)
		return domain.Movie{}, err
	}

	var movie movieResponse
	if err := json.NewDecoder(response.Body).Decode(&movie); err != nil {
		recordDependencyCall(ctx, c.metrics, "movie_stand", "get_movie", startedAt, err, "movie_id", filmID, "status_code", response.StatusCode, "stage", "decode_response")
		return domain.Movie{}, fmt.Errorf("movie %d: decode JSON response: %w", filmID, err)
	}

	recordDependencyCall(ctx, c.metrics, "movie_stand", "get_movie", startedAt, nil, "movie_id", filmID, "status_code", response.StatusCode, "found", true)
	return domain.Movie{
		ID:              movie.ID,
		Title:           movie.Title,
		Year:            movie.Year,
		Director:        movie.Director,
		Genre:           movie.Genre,
		DurationMinutes: movie.DurationMinutes,
		WikidataID:      movie.WikidataID,
		PosterURL:       movie.PosterURL,
		Rating:          movie.Rating,
	}, nil
}
