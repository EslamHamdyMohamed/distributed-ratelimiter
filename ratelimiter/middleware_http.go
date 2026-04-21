package ratelimiter

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"
)

type httpErrorResponse struct {
	Message    string `json:"message"`
	RetryAfter int64  `json:"retry_after_seconds"`
}

func HTTPMiddleware(l Limiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := extractKey(r)

			result, err := l.Allow(r.Context(), key)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			// Add useful headers (production touch)
			w.Header().Set("X-RateLimit-Remaining", intToString(result.Remaining))
			w.Header().Set("X-RateLimit-Reset", durationToSeconds(result.ResetAfter))

			if !result.Allowed {
				w.Header().Set("Retry-After", durationToSeconds(result.RetryAfter))
				w.WriteHeader(http.StatusTooManyRequests)

				resp := httpErrorResponse{
					Message:    "rate limit exceeded",
					RetryAfter: int64(result.RetryAfter.Seconds()),
				}

				_ = json.NewEncoder(w).Encode(resp)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func extractKey(r *http.Request) string {
	// v1 simple version:
	// Use IP address as rate limit key
	ip := r.Header.Get("X-Forwarded-For")
	if ip == "" {
		ip = r.RemoteAddr
	}
	return ip
}

func durationToSeconds(d time.Duration) string {
	return intToString(int(d.Seconds()))
}

func intToString(v int) string {
	return strconv.Itoa(v)
}
