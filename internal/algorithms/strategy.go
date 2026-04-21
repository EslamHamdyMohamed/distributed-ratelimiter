package algorithms

import (
	"context"
	"time"

	"distributed-ratelimiter/internal/store"
)

// Strategy defines the interface for rate limiting algorithms.
type Strategy interface {
	Allow(ctx context.Context, s store.Store, key string) (Result, error)
}

// Result represents the outcome of a rate limiting check.
type Result struct {
	Allowed    bool
	Remaining  int
	RetryAfter time.Duration
	ResetAfter time.Duration
}
