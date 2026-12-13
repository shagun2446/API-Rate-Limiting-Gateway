package main

import (
	"context"
	"fmt"
	"log"

	"github.com/yourusername/api-rate-limiting-gateway/internal/limiter"
	"github.com/yourusername/api-rate-limiting-gateway/internal/store"
)

func main() {
	ctx := context.Background()

	redisClient, err := store.ConnectRedis(
		ctx,
		"localhost:6379",
		"",
		0,
	)
	if err != nil {
		log.Fatal(err)
	}
	defer redisClient.Close()

	fmt.Println("Redis connected successfully!")

	tb := limiter.NewTokenBucket(redisClient)

	key := "test:client:123"
	capacity := 10
	refillRate := 0.1

	fmt.Println("\nTesting Token Bucket Rate Limiter...")
	fmt.Println("Bucket Capacity:", capacity)

	for i := 1; i <= 12; i++ {
		allowed, err := tb.Allow(
			ctx,
			key,
			capacity,
			refillRate,
		)

		if err != nil {
			log.Fatal(err)
		}

		if allowed {
			fmt.Printf("Request %d: ALLOWED\n", i)
		} else {
			fmt.Printf("Request %d: REJECTED\n", i)
		}
	}
}
