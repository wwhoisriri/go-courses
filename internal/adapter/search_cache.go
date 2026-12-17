package adapter

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/arinamklvch/go-courses/internal/domain"
	"github.com/redis/go-redis/v9"
)

const (
	cacheKeyPrefix = "cache:"
	cacheTTL       = 3600 * time.Second
)

type SearchCache struct {
	rdb *redis.Client
}

func NewSearchCache(rdb *redis.Client) *SearchCache {
	return &SearchCache{
		rdb: rdb,
	}
}

func (s *SearchCache) Get(ctx context.Context, key string) ([]domain.Movie, bool, error) {
	data, err := s.rdb.Get(ctx, cacheKeyPrefix+key).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}

	var movies []domain.Movie
	err = json.Unmarshal(data, &movies)
	if err != nil {
		return nil, false, fmt.Errorf("decode cached movies: %w", err)
	}

	return movies, true, nil
}

func (s *SearchCache) Set(ctx context.Context, key string, movies []domain.Movie) error {
	movieData, err := json.Marshal(movies)
	if err != nil {
		return fmt.Errorf("encode movies for cache: %w", err)
	}

	err = s.rdb.Set(ctx, cacheKeyPrefix+key, movieData, cacheTTL).Err()
	if err != nil {
		return err
	}

	return nil
}

func (s *SearchCache) Clear(ctx context.Context) error {
	iter := s.rdb.Scan(ctx, 0, cacheKeyPrefix+"*", 0).Iterator()

	cacheKeys := []string{}
	for key := range iter.Vals(ctx) {
		cacheKeys = append(cacheKeys, key)
	}

	err := iter.Err()
	if err != nil {
		return fmt.Errorf("scan search cache keys: %w", err)
	}

	if len(cacheKeys) == 0 {
		return nil
	}

	err = s.rdb.Del(ctx, cacheKeys...).Err()
	if err != nil {
		return fmt.Errorf("delete search cache keys: %w", err)
	}

	return nil
}
