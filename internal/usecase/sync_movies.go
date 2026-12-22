package usecase

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/wwhoisriri/go-courses/internal/domain"
	"github.com/wwhoisriri/go-courses/internal/logging"
)

const workersCnt = 10

func (m *MovieService) SyncMovies(ctx context.Context) error {
	logger := logging.RequestLogger(ctx)
	syncErrors := []error{}
	startedAt := time.Now()
	logger.Info("movie sync started")

	lastRemoteMovieID, err := FindLastRemoteMovieID(ctx, m.MovieProvider)
	if err != nil {
		return fmt.Errorf("find last remote movie ID: %w", err)
	}

	savedMoviesIDs, err := m.MovieStorage.GetSavedMoviesIDs(ctx)
	if err != nil {
		return fmt.Errorf("get saved movies IDs: %w", err)
	}

	idsInDatabase := make(map[int]struct{}, len(savedMoviesIDs))

	for _, savedMovieID := range savedMoviesIDs {
		idsInDatabase[savedMovieID] = struct{}{}
	}
	missingCount := lastRemoteMovieID
	for id := range idsInDatabase {
		if id >= 1 && id <= lastRemoteMovieID {
			missingCount--
		}
	}
	logger.Info("movie sync planned", "last_remote_id", lastRemoteMovieID, "missing", missingCount)

	jobs := make(chan int, workersCnt)
	moviesRequestsResponses := make(chan domain.MovieResult, workersCnt)
	wg := sync.WaitGroup{}

	// start workers for downloading movies
	for range workersCnt {
		wg.Add(1)
		go worker(ctx, m.MovieProvider, jobs, moviesRequestsResponses, &wg)
	}

	// start jobs-sending goroutine
	go func() {
		defer close(jobs)

		for id := 1; id <= lastRemoteMovieID; id++ {
			_, alreadySaved := idsInDatabase[id]
			if !alreadySaved {
				select {
				case <-ctx.Done():
					return
				case jobs <- id:
				}
			}
		}
	}()

	// start results-waiting goroutine
	go func() {
		wg.Wait()
		close(moviesRequestsResponses)

	}()

	processedCount, savedCount := 0, 0
	for movieResult := range moviesRequestsResponses {
		processedCount++
		if movieResult.Error != nil {
			m.metrics.recordMovieLoad(movieResult.Error)
			logger.Error("movie download failed", "movie_id", movieResult.ID, "error", movieResult.Error)
			syncErrors = append(syncErrors, fmt.Errorf("download movie %d: %w", movieResult.ID, movieResult.Error))
		} else {
			err := m.MovieStorage.InsertMovie(ctx, movieResult.Movie)
			m.metrics.recordMovieLoad(err)
			if err != nil {
				logger.Error("movie save failed", "movie_id", movieResult.ID, "error", err)
				syncErrors = append(syncErrors, fmt.Errorf("save movie %d to database: %w", movieResult.ID, err))
			} else {
				savedCount++
				logger.Info("movie loaded", "movie_id", movieResult.Movie.ID, "title", movieResult.Movie.Title, "year", movieResult.Movie.Year)
			}
		}
		if processedCount%5000 == 0 {
			logger.Info("movie sync progress", "processed", processedCount, "total", missingCount, "saved", savedCount, "failed", processedCount-savedCount, "elapsed", time.Since(startedAt).Round(time.Second))
		}
	}

	if ctx.Err() != nil {
		syncErrors = append(syncErrors, fmt.Errorf("sync movies interrupted: %w", ctx.Err()))
	}
	if len(syncErrors) > 0 {
		logger.Warn("movie sync failed", "processed", processedCount, "total", missingCount, "saved", savedCount, "failed", processedCount-savedCount, "elapsed", time.Since(startedAt).Round(time.Second))
	} else {
		logger.Info("movie sync completed", "processed", processedCount, "total", missingCount, "saved", savedCount, "failed", processedCount-savedCount, "elapsed", time.Since(startedAt).Round(time.Second))
	}
	return errors.Join(syncErrors...)
}

func worker(ctx context.Context, movieProvider MovieProvider, jobs <-chan int, responses chan<- domain.MovieResult, wg *sync.WaitGroup) {
	defer wg.Done()

	for {
		var movieID int
		var ok bool

		select {
		case <-ctx.Done():
			return
		case movieID, ok = <-jobs:
			if !ok {
				return
			}
		}

		movie, err := movieProvider.GetMovie(ctx, movieID)

		select {
		case <-ctx.Done():
			return
		case responses <- domain.MovieResult{
			ID:    movieID,
			Movie: movie,
			Error: err,
		}:
		}
	}
}
