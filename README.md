# Go Rate Limiter

A token bucket rate limiter backed by Redis. Distributed, scalable, and works with Redis Cluster.

## Features

- Token bucket algorithm implementation in Lua
- Redis Cluster support
- Millisecond precision
- Automatic token refill based on configured rate
- Per-user key isolation
- Auto-expiry of inactive users

## Install

```bash
go get github.com/Abhinnavverma/Go-RateLimiter
```

## Usage

```go
import "github.com/Abhinnavverma/Go-RateLimiter"

// Initialize Redis connection
redisClient := redis.NewClusterClient(&redis.ClusterOptions{
    Addrs: []string{"localhost:7000", "localhost:7001", "localhost:7002"},
})

// Create config
cfg := &Config{
    Capacity:   10,    // max 10 tokens
    RefillRate: 2.0,   // 2 tokens per second
}

// Create rate limiter
limiter, err := NewRateLimiter(redisClient, cfg)
if err != nil {
    log.Fatal(err)
}

// Check request
result, err := limiter.Consume("user:123", nil)
if err != nil {
    log.Fatal(err)
}

if result.Allowed {
    // Process request
    fmt.Printf("Remaining tokens: %d\n", result.Remaining)
} else {
    // Rate limited
    fmt.Println("Rate limit exceeded")
}
```

## Configuration

```go
type Config struct {
    Capacity   int       // Maximum tokens in bucket
    RefillRate float64   // Tokens added per second
}
```

## Requirements

- Redis Cluster
- Go 1.18 or higher
- github.com/redis/go-redis/v9
