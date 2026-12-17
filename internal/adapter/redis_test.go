package adapter

import (
	"context"
	"slices"
	"testing"

	"github.com/redis/go-redis/v9"
)

type redisCommandStub struct {
	calls [][]any
	reply func(redis.Cmder) error
}

func (s *redisCommandStub) DialHook(next redis.DialHook) redis.DialHook {
	return next
}

func (s *redisCommandStub) ProcessHook(_ redis.ProcessHook) redis.ProcessHook {
	return func(_ context.Context, cmd redis.Cmder) error {
		s.calls = append(s.calls, slices.Clone(cmd.Args()))
		if s.reply != nil {
			return s.reply(cmd)
		}
		return nil
	}
}

func (s *redisCommandStub) ProcessPipelineHook(next redis.ProcessPipelineHook) redis.ProcessPipelineHook {
	return next
}

func newRedisClientWithStub(t *testing.T, stub *redisCommandStub) *redis.Client {
	t.Helper()
	client := redis.NewClient(&redis.Options{})
	client.AddHook(stub)
	t.Cleanup(func() { _ = client.Close() })
	return client
}
