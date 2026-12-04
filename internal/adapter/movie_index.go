package adapter

import (
	"context"
	"strconv"

	"github.com/redis/go-redis/v9"
)

const indexKeyPrefix = "index:"

type MovieIndex struct {
	rdb *redis.Client
}

func NewMovieIndex(rdb *redis.Client) *MovieIndex {
	return &MovieIndex{
		rdb: rdb,
	}
}

func (m *MovieIndex) AddMovieToIndex(ctx context.Context, id int, words []string) error {
	for _, key := range words {
		_, err := m.rdb.SAdd(ctx, indexKeyPrefix+key, id).Result()
		if err != nil {
			return err
		}
	}

	return nil
}

func (m *MovieIndex) FindMoviesIDs(ctx context.Context, query []string) ([]int, error) {
	if len(query) == 0 {
		return []int{}, nil
	}

	keys := make([]string, 0, len(query))
	for _, word := range query {
		keys = append(keys, indexKeyPrefix+word)
	}

	idsStr, err := m.rdb.SUnion(ctx, keys...).Result()
	if err != nil {
		return nil, err
	}

	ids := make([]int, 0, len(idsStr))
	for _, idStr := range idsStr {
		id, err := strconv.Atoi(idStr)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}

	return ids, nil
}
