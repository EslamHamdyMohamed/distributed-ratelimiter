package main

import (
	"fmt"
	"net/http"
	"time"

	"distributed-ratelimiter/ratelimiter"
)

func main() {
	limiter, err := ratelimiter.New(
		ratelimiter.WithMemoryStore(),
		ratelimiter.WithTokenBucket(5, time.Minute),
	)
	if err != nil {
		panic(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hello 👋")
	})

	handler := ratelimiter.HTTPMiddleware(limiter)(mux)

	fmt.Println("Server running on :8080")
	http.ListenAndServe(":8080", handler)
}
