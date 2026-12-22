package adapter

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/wwhoisriri/go-courses/internal/domain"
)

const (
	cacheKeyPrefix = "cache:"
	cacheTTL       = 3600 * time.Second
)

type SearchCache struct {
	rdb     *redis.Client
	metrics *DependencyMetrics
}

func NewSearchCache(rdb *redis.Client, metrics *DependencyMetrics) *SearchCache {
	return &SearchCache{
		rdb:     rdb,
		metrics: metrics,
	}
}

func (s *SearchCache) Get(ctx context.Context, key string) ([]domain.Movie, bool, error) {
	startedAt := time.Now()
	data, err := s.rdb.Get(ctx, cacheKeyPrefix+key).Bytes()
	if errors.Is(err, redis.Nil) {
		recordDependencyCall(ctx, s.metrics, "redis", "get_search_cache", startedAt, nil, "cache_hit", false, "result_count", 0)
		return nil, false, nil
	}
	if err != nil {
		recordDependencyCall(ctx, s.metrics, "redis", "get_search_cache", startedAt, err)
		return nil, false, err
	}

	var movies []domain.Movie
	err = json.Unmarshal(data, &movies)
	if err != nil {
		recordDependencyCall(ctx, s.metrics, "redis", "get_search_cache", startedAt, err, "cache_hit", true)
		return nil, false, fmt.Errorf("decode cached movies: %w", err)
	}

	recordDependencyCall(ctx, s.metrics, "redis", "get_search_cache", startedAt, nil, "cache_hit", true, "result_count", len(movies))
	return movies, true, nil
}

func (s *SearchCache) Set(ctx context.Context, key string, movies []domain.Movie) error {
	startedAt := time.Now()
	movieData, err := json.Marshal(movies)
	if err != nil {
		recordDependencyCall(ctx, s.metrics, "redis", "set_search_cache", startedAt, err, "result_count", len(movies))
		return fmt.Errorf("encode movies for cache: %w", err)
	}

	err = s.rdb.Set(ctx, cacheKeyPrefix+key, movieData, cacheTTL).Err()
	if err != nil {
		recordDependencyCall(ctx, s.metrics, "redis", "set_search_cache", startedAt, err, "result_count", len(movies))
		return err
	}

	recordDependencyCall(ctx, s.metrics, "redis", "set_search_cache", startedAt, nil, "result_count", len(movies))
	return nil
}

func (s *SearchCache) Clear(ctx context.Context) error {
	startedAt := time.Now()
	iter := s.rdb.Scan(ctx, 0, cacheKeyPrefix+"*", 0).Iterator()

	cacheKeys := []string{}
	for key := range iter.Vals(ctx) {
		cacheKeys = append(cacheKeys, key)
	}

	err := iter.Err()
	if err != nil {
		recordDependencyCall(ctx, s.metrics, "redis", "clear_search_cache", startedAt, err, "key_count", len(cacheKeys))
		return fmt.Errorf("scan search cache keys: %w", err)
	}

	if len(cacheKeys) == 0 {
		recordDependencyCall(ctx, s.metrics, "redis", "clear_search_cache", startedAt, nil, "key_count", 0)
		return nil
	}

	err = s.rdb.Del(ctx, cacheKeys...).Err()
	if err != nil {
		recordDependencyCall(ctx, s.metrics, "redis", "clear_search_cache", startedAt, err, "key_count", len(cacheKeys))
		return fmt.Errorf("delete search cache keys: %w", err)
	}

	recordDependencyCall(ctx, s.metrics, "redis", "clear_search_cache", startedAt, nil, "key_count", len(cacheKeys))
	return nil
}
