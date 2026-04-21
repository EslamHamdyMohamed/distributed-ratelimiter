# 🚀 Distributed Rate Limiter

A high-performance, flexible, and distributed rate-limiting library for Go. Designed for scalability and ease of integration into modern microservices architectures.

[![Go Report Card](https://goreportcard.com/badge/github.com/eslam/distributed-ratelimiter)](https://goreportcard.com/report/github.com/eslam/distributed-ratelimiter)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

## 🌟 Key Features

- **Distributed by Design**: Built to work across multiple instances using Redis.
- **Multiple Algorithms**:
  - **Token Bucket**: Classic algorithm for steady flow and burst handling.
  - **Sliding Window**: Precise rate limiting with granular control.
- **Pluggable Storage**:
  - **Memory Store**: Fast, localized limiting for single-instance apps.
  - **Redis Store**: Shared state for distributed systems.
- **Middleware Support**: Ready-to-use middleware for **HTTP** and **gRPC**.
- **Developer Friendly**: Clean API following the Options pattern for easy configuration.

---

## 🏗 Architecture

```mermaid
graph TD
    User([User Request]) --> Middleware{Middleware}
    Middleware -->|HTTP/gRPC| Limiter[Rate Limiter]
    Limiter --> Strategy{Strategy Interface}
    Strategy -->|Check| TB[Token Bucket]
    Strategy -->|Check| SW[Sliding Window]
    TB & SW --> Store{Store Interface}
    Store -->|Lookup/Incr| RS[Redis Store]
    Store -->|Lookup/Incr| MS[Memory Store]
    RS -.-> Redis[(Redis Cluster)]
```

---

## 🚀 Getting Started

### Installation

```bash
go get distributed-ratelimiter
```

### 🌐 HTTP Middleware Usage

Easily protect your REST APIs using the provided HTTP middleware.

```go
package main

import (
	"fmt"
	"net/http"
	"time"

	"distributed-ratelimiter/ratelimiter"
)

func main() {
	// 1. Initialize the limiter with desired options
	l, _ := ratelimiter.New(
		ratelimiter.WithMemoryStore(),
		ratelimiter.WithTokenBucket(10, time.Minute), // 10 req/min
	)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/data", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Access Granted ✅")
	})

	// 2. Wrap your handler with the middleware
	handler := ratelimiter.HTTPMiddleware(l)(mux)

	fmt.Println("Server protected on :8080")
	http.ListenAndServe(":8080", handler)
}
```

### ⚡ gRPC Interceptor Usage

For gRPC services, use the Unary Server Interceptor.

```go
import (
    "google.golang.org/grpc"
    "distributed-ratelimiter/ratelimiter"
)

func main() {
    l, _ := ratelimiter.New(...)
    
    server := grpc.NewServer(
        grpc.UnaryInterceptor(ratelimiter.UnaryServerInterceptor(l)),
    )
    // ... register services and serve
}
```

---

## 🛠 Design Patterns

This project leverages several Go idiomatic patterns:
- **Functional Options**: For clean and extensible configuration of the Limiter.
- **Strategy Pattern**: Decouples rate-limiting logic from the core limiter interface.
- **Middleware/Interceptors**: Separation of concerns for cross-cutting rate-limiting logic.

---

## 📊 Comparison

| Feature | Token Bucket | Sliding Window |
| :--- | :---: | :---: |
| **Burst Support** | ✅ Yes | ⚠️ Limited |
| **Precision** | Medium | ✅ High |
| **Memory Usage** | ✅ Low | Medium |

---

## 🛣 Roadmap

- [ ] Implementation of Leaky Bucket algorithm.
- [ ] Support for dynamic rate limits based on user identity/tenant.
- [ ] Redis Cluster and Sentinel support.
- [ ] Prometheus metrics export.

---

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
