package store

import (
	"context"
	"time"
)

// RedisStore implements the Store interface using Redis.
type RedisStore struct{}

func NewRedisStore(addr string) *RedisStore {
	return &RedisStore{}
}

func (s *RedisStore) Increment(ctx context.Context, key string, ttl time.Duration) (int, error) {
	return 0, nil
}

func (s *RedisStore) Get(ctx context.Context, key string) (int, error) {
	return 0, nil
}

func (s *RedisStore) Set(ctx context.Context, key string, value int, ttl time.Duration) error {
	return nil
}
