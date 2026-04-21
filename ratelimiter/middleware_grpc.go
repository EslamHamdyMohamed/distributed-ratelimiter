package ratelimiter

import (
	"context"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func UnaryServerInterceptor(l Limiter) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {

		key := info.FullMethod // limit per endpoint

		result, err := l.Allow(ctx, key)
		if err != nil {
			return nil, status.Error(codes.Internal, err.Error())
		}

		if !result.Allowed {
			return nil, status.Errorf(
				codes.ResourceExhausted,
				"rate limit exceeded, retry in %v",
				result.RetryAfter.Round(time.Second),
			)
		}

		return handler(ctx, req)
	}
}
