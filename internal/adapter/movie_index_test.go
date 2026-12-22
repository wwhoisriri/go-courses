package adapter

import (
	"errors"
	"reflect"
	"slices"
	"strconv"
	"testing"

	"github.com/redis/go-redis/v9"
)

type movieIndexRedisStub struct {
	redisCommandStub
	ids []string
	err error
}

func newMovieIndexWithStub(t *testing.T, stub *movieIndexRedisStub) *MovieIndex {
	t.Helper()
	stub.reply = func(cmd redis.Cmder) error {
		if result, ok := cmd.(*redis.StringSliceCmd); ok {
			result.SetVal(stub.ids)
		}
		return stub.err
	}
	return NewMovieIndex(newRedisClientWithStub(t, &stub.redisCommandStub), newTestDependencyMetrics())
}

func TestMovieIndexAddMovieToIndexAddsIDForEachWord(t *testing.T) {
	stub := &movieIndexRedisStub{}
	index := newMovieIndexWithStub(t, stub)

	if err := index.AddMovieToIndex(t.Context(), 3, []string{"solaris", "tarkovsky"}); err != nil {
		t.Fatalf("AddMovieToIndex() error = %v, want nil", err)
	}
	want := [][]any{{"sadd", "index:solaris", 3}, {"sadd", "index:tarkovsky", 3}}
	if !reflect.DeepEqual(stub.calls, want) {
		t.Errorf("Redis commands = %v, want %v", stub.calls, want)
	}
}

func TestMovieIndexAddMovieToIndexSkipsEmptyWords(t *testing.T) {
	stub := &movieIndexRedisStub{}
	index := newMovieIndexWithStub(t, stub)

	if err := index.AddMovieToIndex(t.Context(), 3, nil); err != nil {
		t.Errorf("AddMovieToIndex() error = %v, want nil", err)
	}
	if len(stub.calls) != 0 {
		t.Errorf("Redis commands = %v, want none", stub.calls)
	}
}

func TestMovieIndexAddMovieToIndexStopsOnRedisError(t *testing.T) {
	redisErr := errors.New("Redis write failed")
	stub := &movieIndexRedisStub{err: redisErr}
	index := newMovieIndexWithStub(t, stub)

	if err := index.AddMovieToIndex(t.Context(), 3, []string{"solaris", "tarkovsky"}); !errors.Is(err, redisErr) {
		t.Errorf("AddMovieToIndex() error = %v, want %v", err, redisErr)
	}
	want := [][]any{{"sadd", "index:solaris", 3}}
	if !reflect.DeepEqual(stub.calls, want) {
		t.Errorf("Redis commands = %v, want %v", stub.calls, want)
	}
}

func TestMovieIndexFindMoviesIDsIntersectsWords(t *testing.T) {
	stub := &movieIndexRedisStub{ids: []string{"3", "7"}}
	index := newMovieIndexWithStub(t, stub)

	ids, err := index.FindMoviesIDs(t.Context(), []string{"science", "fiction"})
	if err != nil {
		t.Fatalf("FindMoviesIDs() error = %v, want nil", err)
	}
	if want := []int{3, 7}; !slices.Equal(ids, want) {
		t.Errorf("FindMoviesIDs() = %v, want %v", ids, want)
	}
	want := [][]any{{"sinter", "index:science", "index:fiction"}}
	if !reflect.DeepEqual(stub.calls, want) {
		t.Errorf("Redis commands = %v, want %v", stub.calls, want)
	}
}

func TestMovieIndexFindMoviesIDsReturnsEmptyListWithoutMatches(t *testing.T) {
	stub := &movieIndexRedisStub{}
	index := newMovieIndexWithStub(t, stub)

	ids, err := index.FindMoviesIDs(t.Context(), []string{"missing"})
	if err != nil || ids == nil || len(ids) != 0 {
		t.Errorf("FindMoviesIDs() = %v, %v, want empty list and nil error", ids, err)
	}
	want := [][]any{{"sinter", "index:missing"}}
	if !reflect.DeepEqual(stub.calls, want) {
		t.Errorf("Redis commands = %v, want %v", stub.calls, want)
	}
}

func TestMovieIndexFindMoviesIDsSkipsEmptyQuery(t *testing.T) {
	stub := &movieIndexRedisStub{}
	index := newMovieIndexWithStub(t, stub)

	ids, err := index.FindMoviesIDs(t.Context(), nil)
	if err != nil || ids == nil || len(ids) != 0 {
		t.Errorf("FindMoviesIDs() = %v, %v, want empty list and nil error", ids, err)
	}
	if len(stub.calls) != 0 {
		t.Errorf("Redis commands = %v, want none", stub.calls)
	}
}

func TestMovieIndexFindMoviesIDsReturnsRedisError(t *testing.T) {
	redisErr := errors.New("Redis read failed")
	index := newMovieIndexWithStub(t, &movieIndexRedisStub{err: redisErr})

	ids, err := index.FindMoviesIDs(t.Context(), []string{"solaris"})
	if !errors.Is(err, redisErr) || ids != nil {
		t.Errorf("FindMoviesIDs() = %v, %v, want nil and %v", ids, err, redisErr)
	}
}

func TestMovieIndexFindMoviesIDsReturnsInvalidIDError(t *testing.T) {
	index := newMovieIndexWithStub(t, &movieIndexRedisStub{ids: []string{"3", "invalid"}})

	ids, err := index.FindMoviesIDs(t.Context(), []string{"solaris"})
	if !errors.Is(err, strconv.ErrSyntax) || ids != nil {
		t.Errorf("FindMoviesIDs() = %v, %v, want nil and an invalid ID error", ids, err)
	}
}
