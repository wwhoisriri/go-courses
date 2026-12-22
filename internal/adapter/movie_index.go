package adapter

import (
	"context"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

const indexKeyPrefix = "index:"

type MovieIndex struct {
	rdb     *redis.Client
	metrics *DependencyMetrics
}

func NewMovieIndex(rdb *redis.Client, metrics *DependencyMetrics) *MovieIndex {
	return &MovieIndex{
		rdb:     rdb,
		metrics: metrics,
	}
}

func (m *MovieIndex) AddMovieToIndex(ctx context.Context, id int, words []string) error {
	if len(words) == 0 {
		return nil
	}
	startedAt := time.Now()
	for _, key := range words {
		_, err := m.rdb.SAdd(ctx, indexKeyPrefix+key, id).Result()
		if err != nil {
			recordDependencyCall(ctx, m.metrics, "redis", "add_movie_to_index", startedAt, err, "movie_id", id, "word_count", len(words))
			return err
		}
	}

	recordDependencyCall(ctx, m.metrics, "redis", "add_movie_to_index", startedAt, nil, "movie_id", id, "word_count", len(words))
	return nil
}

func (m *MovieIndex) FindMoviesIDs(ctx context.Context, query []string) ([]int, error) {
	if len(query) == 0 {
		return []int{}, nil
	}

	startedAt := time.Now()
	keys := make([]string, 0, len(query))
	for _, word := range query {
		keys = append(keys, indexKeyPrefix+word)
	}

	idsStr, err := m.rdb.SInter(ctx, keys...).Result()
	if err != nil {
		recordDependencyCall(ctx, m.metrics, "redis", "find_movies_ids", startedAt, err, "word_count", len(query))
		return nil, err
	}

	ids := make([]int, 0, len(idsStr))
	for _, idStr := range idsStr {
		id, err := strconv.Atoi(idStr)
		if err != nil {
			recordDependencyCall(ctx, m.metrics, "redis", "find_movies_ids", startedAt, err, "word_count", len(query))
			return nil, err
		}
		ids = append(ids, id)
	}

	recordDependencyCall(ctx, m.metrics, "redis", "find_movies_ids", startedAt, nil, "word_count", len(query), "result_count", len(ids))
	return ids, nil
}
