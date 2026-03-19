package goratelimiter

import (
	"fmt"
	"log"

	"github.com/redis/go-redis/v9"
)

func main() {
	// Initialize Redis Cluster Client
	redisClient := redis.NewClusterClient(&redis.ClusterOptions{
		Addrs: []string{
			"localhost:7000",
			"localhost:7001",
			"localhost:7002",
		},
	})
	defer redisClient.Close()

	// Create rate limiter config
	cfg := &Config{
		Capacity:   10,  // max 10 tokens
		RefillRate: 2.0, // refill 2 tokens per second
	}

	// Initialize rate limiter
	limiter, err := NewRateLimiter(redisClient, cfg)
	if err != nil {
		log.Fatalf("Failed to create rate limiter: %v", err)
	}

	// Test the rate limiter
	userKey := "user:123"

	for i := 1; i <= 15; i++ {
		result, err := limiter.Consume(userKey, nil)
		if err != nil {
			log.Printf("Request %d: Error - %v", i, err)
			continue
		}

		status := "ALLOWED"
		if !result.Allowed {
			status = "BLOCKED"
		}

		fmt.Printf("Request %d: %s | Remaining tokens: %d\n", i, status, result.Remaining)
	}
}
