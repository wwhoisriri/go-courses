package adapter

import (
	"encoding/json"
	"errors"
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/redis/go-redis/v9"
	"github.com/wwhoisriri/go-courses/internal/domain"
)

func TestSearchCacheGetReturnsCachedMovies(t *testing.T) {
	stub := &redisCommandStub{reply: func(cmd redis.Cmder) error {
		cmd.(*redis.StringCmd).SetVal(`[{"ID":3,"Title":"Solaris","Rating":8.8}]`)
		return nil
	}}
	cache := NewSearchCache(newRedisClientWithStub(t, stub), newTestDependencyMetrics())

	movies, found, err := cache.Get(t.Context(), "Solaris")
	if err != nil {
		t.Fatalf("Get() error = %v, want nil", err)
	}
	want := []domain.Movie{{ID: 3, Title: "Solaris", Rating: 8.8}}
	if !found || !slices.Equal(movies, want) {
		t.Errorf("Get() = %+v, %t, want %+v and cache hit", movies, found, want)
	}
	if commands := [][]any{{"get", "cache:Solaris"}}; !reflect.DeepEqual(stub.calls, commands) {
		t.Errorf("Redis commands = %v, want %v", stub.calls, commands)
	}
}

func TestSearchCacheGetReturnsCachedEmptyList(t *testing.T) {
	stub := &redisCommandStub{reply: func(cmd redis.Cmder) error {
		cmd.(*redis.StringCmd).SetVal(`[]`)
		return nil
	}}
	cache := NewSearchCache(newRedisClientWithStub(t, stub), newTestDependencyMetrics())

	movies, found, err := cache.Get(t.Context(), "missing movie")
	if err != nil || !found || movies == nil || len(movies) != 0 {
		t.Errorf("Get() = %+v, %t, %v, want empty list, cache hit and nil error", movies, found, err)
	}
}

func TestSearchCacheGetReturnsMissWhenKeyIsMissing(t *testing.T) {
	stub := &redisCommandStub{reply: func(redis.Cmder) error { return redis.Nil }}
	cache := NewSearchCache(newRedisClientWithStub(t, stub), newTestDependencyMetrics())

	movies, found, err := cache.Get(t.Context(), "Solaris")
	if err != nil || found || movies != nil {
		t.Errorf("Get() = %+v, %t, %v, want nil, cache miss and nil error", movies, found, err)
	}
}

func TestSearchCacheGetReturnsRedisError(t *testing.T) {
	redisErr := errors.New("Redis read failed")
	stub := &redisCommandStub{reply: func(redis.Cmder) error { return redisErr }}
	cache := NewSearchCache(newRedisClientWithStub(t, stub), newTestDependencyMetrics())

	movies, found, err := cache.Get(t.Context(), "Solaris")
	if !errors.Is(err, redisErr) || found || movies != nil {
		t.Errorf("Get() = %+v, %t, %v, want nil, cache miss and %v", movies, found, err, redisErr)
	}
}

func TestSearchCacheGetReturnsInvalidJSONError(t *testing.T) {
	stub := &redisCommandStub{reply: func(cmd redis.Cmder) error {
		cmd.(*redis.StringCmd).SetVal(`[}`)
		return nil
	}}
	cache := NewSearchCache(newRedisClientWithStub(t, stub), newTestDependencyMetrics())

	movies, found, err := cache.Get(t.Context(), "Solaris")
	var syntaxErr *json.SyntaxError
	if !errors.As(err, &syntaxErr) || found || movies != nil {
		t.Errorf("Get() = %+v, %t, %v, want nil, cache miss and a JSON syntax error", movies, found, err)
	}
}

func TestSearchCacheSetWritesMoviesWithTTL(t *testing.T) {
	stub := &redisCommandStub{}
	cache := NewSearchCache(newRedisClientWithStub(t, stub), newTestDependencyMetrics())
	movies := []domain.Movie{{ID: 3, Title: "Solaris", PosterURL: "https://example.com/solaris.jpg", Rating: 8.8}}

	if err := cache.Set(t.Context(), "Solaris", movies); err != nil {
		t.Fatalf("Set() error = %v, want nil", err)
	}
	if len(stub.calls) != 1 || len(stub.calls[0]) != 5 {
		t.Fatalf("Redis commands = %v, want one SET with key, value and expiration", stub.calls)
	}
	args := stub.calls[0]
	if args[0] != "set" || args[1] != "cache:Solaris" || args[3] != "ex" || args[4] != int64(3600) {
		t.Errorf("Redis command = %v, want SET cache:Solaris with a 3600 second TTL", args)
	}

	data, ok := args[2].([]byte)
	if !ok {
		t.Fatalf("SET value = %T, want JSON bytes", args[2])
	}
	var stored []domain.Movie
	if err := json.Unmarshal(data, &stored); err != nil {
		t.Fatalf("decode SET value: %v", err)
	}
	if !slices.Equal(stored, movies) {
		t.Errorf("stored movies = %+v, want %+v", stored, movies)
	}
}

func TestSearchCacheSetWritesEmptyList(t *testing.T) {
	stub := &redisCommandStub{}
	cache := NewSearchCache(newRedisClientWithStub(t, stub), newTestDependencyMetrics())

	if err := cache.Set(t.Context(), "missing movie", []domain.Movie{}); err != nil {
		t.Fatalf("Set() error = %v, want nil", err)
	}
	want := [][]any{{"set", "cache:missing movie", []byte(`[]`), "ex", int64(3600)}}
	if !reflect.DeepEqual(stub.calls, want) {
		t.Errorf("Redis commands = %v, want %v", stub.calls, want)
	}
}

func TestSearchCacheSetReturnsEncodingError(t *testing.T) {
	stub := &redisCommandStub{}
	cache := NewSearchCache(newRedisClientWithStub(t, stub), newTestDependencyMetrics())
	movies := []domain.Movie{{ID: 3, Rating: float32(math.NaN())}}

	err := cache.Set(t.Context(), "Solaris", movies)
	var encodingErr *json.UnsupportedValueError
	if !errors.As(err, &encodingErr) {
		t.Errorf("Set() error = %v, want a JSON encoding error", err)
	}
	if len(stub.calls) != 0 {
		t.Errorf("Redis commands = %v, want none", stub.calls)
	}
}

func TestSearchCacheSetReturnsRedisError(t *testing.T) {
	redisErr := errors.New("Redis write failed")
	stub := &redisCommandStub{reply: func(redis.Cmder) error { return redisErr }}
	cache := NewSearchCache(newRedisClientWithStub(t, stub), newTestDependencyMetrics())

	if err := cache.Set(t.Context(), "Solaris", []domain.Movie{{ID: 3}}); !errors.Is(err, redisErr) {
		t.Errorf("Set() error = %v, want %v", err, redisErr)
	}
}

func TestSearchCacheClearDeletesKeysAcrossScanPages(t *testing.T) {
	stub := &redisCommandStub{reply: func(cmd redis.Cmder) error {
		switch result := cmd.(type) {
		case *redis.ScanCmd:
			switch cursor := cmd.Args()[1]; cursor {
			case uint64(0):
				result.SetVal([]string{"cache:Solaris"}, 7)
			case uint64(7):
				result.SetVal(nil, 12)
			case uint64(12):
				result.SetVal([]string{"cache:Stalker"}, 0)
			default:
				t.Fatalf("unexpected SCAN cursor: %v", cursor)
			}
		case *redis.IntCmd:
			result.SetVal(2)
		default:
			t.Fatalf("unexpected Redis command: %v", cmd.Args())
		}
		return nil
	}}
	cache := NewSearchCache(newRedisClientWithStub(t, stub), newTestDependencyMetrics())

	if err := cache.Clear(t.Context()); err != nil {
		t.Fatalf("Clear() error = %v, want nil", err)
	}
	want := [][]any{
		{"scan", uint64(0), "match", "cache:*"},
		{"scan", uint64(7), "match", "cache:*"},
		{"scan", uint64(12), "match", "cache:*"},
		{"del", "cache:Solaris", "cache:Stalker"},
	}
	if !reflect.DeepEqual(stub.calls, want) {
		t.Errorf("Redis commands = %v, want %v", stub.calls, want)
	}
}

func TestSearchCacheClearSkipsDeleteWhenCacheIsEmpty(t *testing.T) {
	stub := &redisCommandStub{}
	cache := NewSearchCache(newRedisClientWithStub(t, stub), newTestDependencyMetrics())

	if err := cache.Clear(t.Context()); err != nil {
		t.Fatalf("Clear() error = %v, want nil", err)
	}
	want := [][]any{{"scan", uint64(0), "match", "cache:*"}}
	if !reflect.DeepEqual(stub.calls, want) {
		t.Errorf("Redis commands = %v, want %v", stub.calls, want)
	}
}

func TestSearchCacheClearStopsOnScanError(t *testing.T) {
	redisErr := errors.New("Redis scan failed")
	stub := &redisCommandStub{reply: func(cmd redis.Cmder) error {
		if cmd.Args()[1] == uint64(0) {
			cmd.(*redis.ScanCmd).SetVal([]string{"cache:Solaris"}, 7)
			return nil
		}
		return redisErr
	}}
	cache := NewSearchCache(newRedisClientWithStub(t, stub), newTestDependencyMetrics())

	if err := cache.Clear(t.Context()); !errors.Is(err, redisErr) {
		t.Errorf("Clear() error = %v, want %v", err, redisErr)
	}
	want := [][]any{{"scan", uint64(0), "match", "cache:*"}, {"scan", uint64(7), "match", "cache:*"}}
	if !reflect.DeepEqual(stub.calls, want) {
		t.Errorf("Redis commands = %v, want %v", stub.calls, want)
	}
}

func TestSearchCacheClearReturnsDeleteError(t *testing.T) {
	redisErr := errors.New("Redis delete failed")
	stub := &redisCommandStub{reply: func(cmd redis.Cmder) error {
		if scan, ok := cmd.(*redis.ScanCmd); ok {
			scan.SetVal([]string{"cache:Solaris"}, 0)
			return nil
		}
		return redisErr
	}}
	cache := NewSearchCache(newRedisClientWithStub(t, stub), newTestDependencyMetrics())

	if err := cache.Clear(t.Context()); !errors.Is(err, redisErr) {
		t.Errorf("Clear() error = %v, want %v", err, redisErr)
	}
	want := [][]any{{"scan", uint64(0), "match", "cache:*"}, {"del", "cache:Solaris"}}
	if !reflect.DeepEqual(stub.calls, want) {
		t.Errorf("Redis commands = %v, want %v", stub.calls, want)
	}
}
