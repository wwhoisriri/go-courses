package adapter

import "net/http"

type MovieClient struct {
	client       *http.Client
	movieBaseURL string
	metrics      *DependencyMetrics
}

func NewMovieClient(client *http.Client, movieBaseURL string, metrics *DependencyMetrics) *MovieClient {
	return &MovieClient{
		client:       client,
		movieBaseURL: movieBaseURL,
		metrics:      metrics,
	}
}
