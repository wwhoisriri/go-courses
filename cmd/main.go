package main

import (
	"log/slog"
	"os"

	_ "github.com/wwhoisriri/go-courses/docs"
)

// @title Movies Downloader API
// @version 1.0
// @description HTTP API for reading movies from PostgreSQL. At startup, migrations are applied and missing movies are synchronized from the external movie service before the API starts accepting requests.
func main() {
	logLevel := new(slog.LevelVar)
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: logLevel})))
	err := run(logLevel)
	if err != nil {
		slog.Error("movie service failed", "error", err)
		os.Exit(1)
	}
}
