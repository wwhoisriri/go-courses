package usecase

import (
	"context"
	"strconv"

	"github.com/prometheus/client_golang/prometheus"
)

type BusinessMetrics struct {
	searchRequests     *prometheus.CounterVec
	searchResults      prometheus.Counter
	movieLoads         *prometheus.CounterVec
	movieLookupResults *prometheus.CounterVec
	catalogMovies      prometheus.Gauge
	moviesByYear       *prometheus.GaugeVec
}

func NewBusinessMetrics(registry *prometheus.Registry) *BusinessMetrics {
	metrics := &BusinessMetrics{
		searchRequests: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "movie_search_requests_total",
				Help: "Total number of movie searches.",
			},
			[]string{"outcome"},
		),
		searchResults: prometheus.NewCounter(
			prometheus.CounterOpts{
				Name: "movie_search_results_total",
				Help: "Total number of movies returned by search.",
			},
		),
		movieLoads: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "movie_loads_total",
				Help: "Total number of movie loading attempts.",
			},
			[]string{"outcome"},
		),
		movieLookupResults: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "movie_lookup_results_total",
				Help: "Total number of found and missing movies.",
			},
			[]string{"outcome"},
		),
		catalogMovies: prometheus.NewGauge(
			prometheus.GaugeOpts{
				Name: "catalog_movies",
				Help: "Current number of movies in the catalog.",
			},
		),
		moviesByYear: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "catalog_movies_by_year",
				Help: "Number of movies by release year.",
			},
			[]string{"year"},
		),
	}

	registry.MustRegister(
		metrics.searchRequests,
		metrics.searchResults,
		metrics.movieLoads,
		metrics.movieLookupResults,
		metrics.catalogMovies,
		metrics.moviesByYear,
	)
	metrics.searchRequests.WithLabelValues("found")
	metrics.searchRequests.WithLabelValues("empty")
	metrics.searchRequests.WithLabelValues("error")
	metrics.movieLoads.WithLabelValues("success")
	metrics.movieLoads.WithLabelValues("error")

	return metrics
}

func (m *BusinessMetrics) recordSearch(resultCount int, err error) {
	outcome := "found"

	if err != nil {
		outcome = "error"
	} else if resultCount == 0 {
		outcome = "empty"
	}

	m.searchRequests.WithLabelValues(outcome).Inc()

	if err == nil {
		m.searchResults.Add(float64(resultCount))
	}
}

func (m *BusinessMetrics) recordMovieLoad(err error) {
	outcome := "success"

	if err != nil {
		outcome = "error"
	}

	m.movieLoads.WithLabelValues(outcome).Inc()
}

func (m *BusinessMetrics) recordMovieLookup(found int, notFound int) {
	m.movieLookupResults.WithLabelValues("found").Add(float64(found))
	m.movieLookupResults.WithLabelValues("not_found").Add(float64(notFound))
}

func (m *MovieService) RefreshCatalogMetrics(ctx context.Context) error {
	counts, err := m.MovieStorage.GetMovieCountsByYear(ctx)
	if err != nil {
		return err
	}

	var total int64

	m.metrics.moviesByYear.Reset()

	for _, count := range counts {
		total += count.Count

		m.metrics.moviesByYear.
			WithLabelValues(strconv.Itoa(count.Year)).
			Set(float64(count.Count))
	}

	m.metrics.catalogMovies.Set(float64(total))

	return nil
}
