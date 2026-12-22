package http

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	httpSwagger "github.com/swaggo/http-swagger/v2"
)

func (h *Handler) Routes(registry *prometheus.Registry) http.Handler {
	mux := http.NewServeMux()
	metrics := newRequestMetrics(registry)

	mux.Handle("GET /{$}", metrics.metricsMiddleware("/", h.SearchPage))
	mux.Handle("GET /results", metrics.metricsMiddleware("/results", h.ResultsPage))
	mux.Handle("GET /swagger/", metrics.metricsMiddleware("/swagger", httpSwagger.WrapHandler))
	mux.Handle("GET /load-movies", metrics.metricsMiddleware("/load-movies", h.GetMoviesRange))
	mux.Handle("GET /last-movie", metrics.metricsMiddleware("/last-movie", h.GetLastMovie))
	mux.Handle("GET /search", metrics.metricsMiddleware("/search", h.SearchMovies))
	mux.Handle("GET /metrics", promhttp.HandlerFor(registry, promhttp.HandlerOpts{}))

	return requestIDMiddleware(mux)
}
