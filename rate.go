package goratelimiter

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

func NewRateLimiter(redisClient *redis.ClusterClient, cfg *Config) (*RateLimiter, error) {
	limiter := &RateLimiter{
		RedisClient: redisClient,
		Config:      cfg,
	}
	return limiter, nil
}

func (r *RateLimiter) Consume(key string, cfg *Config) (*Result, error) {
	if cfg == nil {
		cfg = r.Config
	}

	redisKey := "rate-limit:{" + key + "}"

	ctx := context.Background()

	// Redis Lua Script Evaluation here

	result, err := r.RedisClient.Eval(ctx, TokenBucket, []string{redisKey}, cfg.Capacity, cfg.RefillRate, time.Now().UnixMilli()).Result()

	if err != nil {
		LuaErr := fmt.Errorf("Error Executing Lua Script")
		return nil, LuaErr
	}

	// Evaluating Results
	resultArray, ok := result.([]interface{})
	if !ok || len(resultArray) < 2 {
		return nil, fmt.Errorf("invalid result format from Lua script")
	}

	allowed, ok := resultArray[0].(int64)
	if !ok {
		return nil, fmt.Errorf("failed to parse allowed value")
	}

	remaining, ok := resultArray[1].(int64)
	if !ok {
		return nil, fmt.Errorf("failed to parse remaining value")
	}

	executedResults := Result{
		Allowed:   allowed == 1,
		Remaining: int(remaining),
	}

	// returning output
	return &executedResults, nil

}
