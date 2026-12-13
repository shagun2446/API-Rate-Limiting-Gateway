package limiter

import (
	"context"
	_ "embed"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// TokenBucket implements Redis-based rate limiting.
type TokenBucket struct {
	client *redis.Client
}

// NewTokenBucket creates a new token bucket limiter.
func NewTokenBucket(client *redis.Client) *TokenBucket {
	return &TokenBucket{
		client: client,
	}
}

// Lua script for atomic token bucket operations.
//
//go:embed token_bucket.lua
var tokenBucketScript string

// Allow checks whether a request is allowed.
func (tb *TokenBucket) Allow(
	ctx context.Context,
	key string,
	capacity int,
	refillRate float64,
) (bool, error) {

	if capacity <= 0 || refillRate <= 0 {
		return false, fmt.Errorf("capacity and refill rate must be positive")
	}

	now := time.Now().UnixMilli()

	result, err := tb.client.Eval(
		ctx,
		tokenBucketScript,
		[]string{key},
		capacity,
		refillRate,
		now,
	).Slice()

	if err != nil {
		return false, fmt.Errorf("rate limiter failed: %w", err)
	}

	if len(result) < 2 {
		return false, fmt.Errorf("unexpected Redis response")
	}

	allowed, err := redisInt(result[0])
	if err != nil {
		return false, err
	}

	return allowed == 1, nil
}

func redisInt(value interface{}) (int64, error) {
	switch v := value.(type) {
	case int64:
		return v, nil
	case string:
		var n int64
		_, err := fmt.Sscan(v, &n)
		return n, err
	default:
		return 0, fmt.Errorf("unexpected Redis value: %T", value)
	}
}
