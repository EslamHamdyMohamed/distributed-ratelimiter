package ratelimiter

import (
	"distributed-ratelimiter/internal/algorithms"
	"distributed-ratelimiter/internal/store"
	"time"
)

type Options struct {
	store    store.Store
	strategy algorithms.Strategy
}

type Option func(*Options)

func WithMemoryStore() Option {
	return func(o *Options) {
		o.store = store.NewMemoryStore()
	}
}

func WithRedis(addr string) Option {
	return func(o *Options) {
		o.store = store.NewRedisStore(addr)
	}
}

func WithSlidingWindow(limit int, window time.Duration) Option {
	return func(o *Options) {
		o.strategy = algorithms.NewSlidingWindow(limit, window)
	}
}

func WithTokenBucket(limit int, window time.Duration) Option {
	return func(o *Options) {
		o.strategy = algorithms.NewTokenBucket(limit, window)
	}
}
