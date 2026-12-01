package config

import (
	"errors"
	"os"
)

type Config struct {
	MovieBaseURL string
	HTTPAddr     string
	DatabaseURL  string
}

func LoadConfig() (Config, error) {
	movieBaseURL := os.Getenv("MOVIE_BASE_URL")
	if movieBaseURL == "" {
		movieBaseURL = "https://homeworksite.site"
	}

	httpAddr := os.Getenv("HTTP_ADDR")
	if httpAddr == "" {
		httpAddr = ":8080"
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return Config{}, errors.New("DATABASE_URL не задана")
	}

	return Config{
		MovieBaseURL: movieBaseURL,
		HTTPAddr:     httpAddr,
		DatabaseURL:  databaseURL,
	}, nil
}
