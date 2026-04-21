package store

import (
	"context"
	"time"
)

type Store interface {
	// Increment counter and return new value
	Increment(ctx context.Context, key string, ttl time.Duration) (int, error)

	// Get current counter
	Get(ctx context.Context, key string) (int, error)

	// Set counter manually
	Set(ctx context.Context, key string, value int, ttl time.Duration) error
}
