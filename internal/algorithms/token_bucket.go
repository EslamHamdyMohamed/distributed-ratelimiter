package algorithms

import (
	"context"
	"time"

	"distributed-ratelimiter/internal/store"
)

type TokenBucket struct {
	limit  int
	window time.Duration
}

func NewTokenBucket(limit int, window time.Duration) *TokenBucket {
	return &TokenBucket{
		limit:  limit,
		window: window,
	}
}

func (t *TokenBucket) Allow(ctx context.Context, s store.Store, key string) (Result, error) {
	count, err := s.Increment(ctx, key, t.window)
	if err != nil {
		return Result{}, err
	}

	if count > t.limit {
		return Result{
			Allowed:    false,
			Remaining:  0,
			RetryAfter: t.window,
			ResetAfter: t.window,
		}, nil
	}

	return Result{
		Allowed:    true,
		Remaining:  t.limit - count,
		RetryAfter: 0,
		ResetAfter: t.window,
	}, nil
}
