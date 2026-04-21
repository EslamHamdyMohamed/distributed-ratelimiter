package algorithms

import (
	"context"
	"time"

	"distributed-ratelimiter/internal/store"
)

// SlidingWindow implements the sliding window rate limiting algorithm.
type SlidingWindow struct {
	limit  int
	window time.Duration
}

func NewSlidingWindow(limit int, window time.Duration) *SlidingWindow {
	return &SlidingWindow{
		limit:  limit,
		window: window,
	}
}

func (s *SlidingWindow) Allow(ctx context.Context, store store.Store, key string) (Result, error) {
	count, err := store.Increment(ctx, key, s.window)
	if err != nil {
		return Result{}, err
	}

	if count > s.limit {
		return Result{
			Allowed:    false,
			Remaining:  0,
			RetryAfter: s.window,
			ResetAfter: s.window,
		}, nil
	}

	return Result{
		Allowed:    true,
		Remaining:  s.limit - count,
		RetryAfter: 0,
		ResetAfter: s.window,
	}, nil
}
