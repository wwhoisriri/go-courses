package main

import (
	"log"
	"os"

	_ "github.com/arinamklvch/go-courses/docs"
)

// @title Movies Downloader API
// @version 1.0
// @description HTTP API for reading movies from PostgreSQL. At startup, migrations are applied and missing movies are synchronized from the external movie service before the API starts accepting requests.
func main() {
	err := run()
	if err != nil {
		log.Printf("server stopped with error: %v", err)
		os.Exit(1)
	}
}
