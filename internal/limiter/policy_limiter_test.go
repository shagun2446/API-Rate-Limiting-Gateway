package limiter

import (
	"context"
	"fmt"
	"testing"

	"github.com/yourusername/api-rate-limiting-gateway/internal/store"
)

func TestPolicyAlgorithms(t *testing.T) {
	limiter, cleanup := setupTestRedis(t)
	defer cleanup()

	ctx := context.Background()

	tests := []struct {
		name      string
		algorithm string
	}{
		{"Token Bucket", "token_bucket"},
		{"Fixed Window", "fixed_window"},
		{"Sliding Window", "sliding_window"},
		{"Leaky Bucket", "leaky_bucket"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			key := fmt.Sprintf("test:policy:%s:%s", tc.algorithm, t.Name())

			p := store.RateLimitPolicy{
				Algorithm:     tc.algorithm,
				RateLimit:     2,
				WindowSeconds: 60,
				Burst:         0,
				Enabled:       true,
			}

			for i := 0; i < 2; i++ {
				allowed, err := limiter.AllowPolicy(ctx, key, p)

				if err != nil {
					t.Fatalf("AllowPolicy returned error: %v", err)
				}

				if !allowed {
					t.Fatalf("Request %d should be allowed", i+1)
				}
			}

			allowed, err := limiter.AllowPolicy(ctx, key, p)

			if err != nil {
				t.Fatalf("AllowPolicy returned error: %v", err)
			}

			if allowed {
				t.Fatal("Third request should be rejected")
			}

			t.Cleanup(func() {
				limiter.client.Del(ctx, key, key+":seq")
			})
		})
	}
}
