package ratelimiter

import (
	"errors"
)

var (
	ErrLimitExceeded        = errors.New("rate limit exceeded")
	ErrNoStoreConfigured    = errors.New("ratelimiter: no store configured")
	ErrNoStrategyConfigured = errors.New("ratelimiter: no strategy configured")
)
