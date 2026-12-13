package limiter

import (
	"context"
	"fmt"
	"testing"

	"github.com/redis/go-redis/v9"
)

func setupTestRedis(t *testing.T) (*TokenBucket, func()) {
	t.Helper()

	client := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	ctx := context.Background()

	if err := client.Ping(ctx).Err(); err != nil {
		t.Fatalf("Redis connection failed: %v", err)
	}

	return NewTokenBucket(client), func() {
		client.Close()
	}
}

func TestTokenBucketAllowsRequests(t *testing.T) {
	limiter, cleanup := setupTestRedis(t)
	defer cleanup()

	ctx := context.Background()
	key := fmt.Sprintf("test:allow:%s", t.Name())

	defer redis.NewClient(&redis.Options{Addr: "localhost:6379"}).Del(ctx, key)

	for i := 0; i < 3; i++ {
		allowed, err := limiter.Allow(ctx, key, 3, 1)

		if err != nil {
			t.Fatalf("Allow returned error: %v", err)
		}

		if !allowed {
			t.Fatalf("Request %d should have been allowed", i+1)
		}
	}
}

func TestTokenBucketRejectsExcessRequests(t *testing.T) {
	limiter, cleanup := setupTestRedis(t)
	defer cleanup()

	ctx := context.Background()
	key := fmt.Sprintf("test:reject:%s", t.Name())

	defer redis.NewClient(&redis.Options{Addr: "localhost:6379"}).Del(ctx, key)

	for i := 0; i < 3; i++ {
		_, err := limiter.Allow(ctx, key, 3, 0.001)
		if err != nil {
			t.Fatalf("Allow returned error: %v", err)
		}
	}

	allowed, err := limiter.Allow(ctx, key, 3, 0.001)

	if err != nil {
		t.Fatalf("Allow returned error: %v", err)
	}

	if allowed {
		t.Fatal("Request should have been rejected after bucket exhaustion")
	}
}

func TestTokenBucketRejectsInvalidConfiguration(t *testing.T) {
	limiter, cleanup := setupTestRedis(t)
	defer cleanup()

	ctx := context.Background()

	_, err := limiter.Allow(ctx, "test:invalid", 0, 1)

	if err == nil {
		t.Fatal("Expected error for zero capacity")
	}

	_, err = limiter.Allow(ctx, "test:invalid", 10, 0)

	if err == nil {
		t.Fatal("Expected error for zero refill rate")
	}
}
