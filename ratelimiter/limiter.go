package ratelimiter

import (
	"context"
	"distributed-ratelimiter/internal/algorithms"
	"distributed-ratelimiter/internal/store"
)

type Limiter interface {
	Allow(ctx context.Context, key string) (algorithms.Result, error)
}

type limiter struct {
	store    store.Store
	strategy algorithms.Strategy
}

func (l *limiter) Allow(ctx context.Context, key string) (algorithms.Result, error) {
	return l.strategy.Allow(ctx, l.store, key)
}

func New(opts ...Option) (Limiter, error) {
	options := &Options{}

	for _, opt := range opts {
		opt(options)
	}

	if options.store == nil {
		return nil, ErrNoStoreConfigured
	}

	if options.strategy == nil {
		return nil, ErrNoStrategyConfigured
	}

	return &limiter{
		store:    options.store,
		strategy: options.strategy,
	}, nil
}
