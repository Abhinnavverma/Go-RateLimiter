package goratelimiter

import (
	"github.com/redis/go-redis/v9"
)

type Config struct {
	Capacity   int
	RefillRate float64
}

type Result struct {
	Allowed   bool
	Remaining int
}

type RateLimiter struct {
	RedisClient *redis.ClusterClient
	Config      *Config
}
