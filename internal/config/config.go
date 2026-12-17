package config

import (
	"errors"
	"os"
)

type Config struct {
	MovieBaseURL string
	HTTPAddr     string
	DatabaseURL  string
	LogLevel     string
	RedisAddr    string
}

func LoadConfig() (Config, error) {
	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel == "" {
		logLevel = "INFO"
	}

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

	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		return Config{}, errors.New("REDIS_ADDR не задан")
	}

	return Config{
		MovieBaseURL: movieBaseURL,
		HTTPAddr:     httpAddr,
		DatabaseURL:  databaseURL,
		LogLevel:     logLevel,
		RedisAddr:    redisAddr,
	}, nil
}
