package main

import (
	"log/slog"
	"os"

	_ "github.com/arinamklvch/go-courses/docs"
)

// @title Movies Downloader API
// @version 1.0
// @description HTTP API for reading movies from PostgreSQL. At startup, migrations are applied and missing movies are synchronized from the external movie service before the API starts accepting requests.
func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, nil)))
	err := run()
	if err != nil {
		slog.Error("server stopped with error", "error", err)
		os.Exit(1)
	}
}
