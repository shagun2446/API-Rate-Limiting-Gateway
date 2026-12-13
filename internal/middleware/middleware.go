package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/yourusername/api-rate-limiting-gateway/internal/auth"
	appmetrics "github.com/yourusername/api-rate-limiting-gateway/internal/metrics"
)

// RateLimiter defines the rate limiter interface.
type RateLimiter interface {
	Allow(
		ctx context.Context,
		key string,
		capacity int,
		refillRate float64,
	) (bool, error)
}

// RateLimitMiddleware handles request rate limiting.
type RateLimitMiddleware struct {
	Limiter RateLimiter
	Metrics *appmetrics.Metrics
}

// NewRateLimitMiddleware creates a new rate limit middleware.
func NewRateLimitMiddleware(
	limiterInstance RateLimiter,
) *RateLimitMiddleware {
	return &RateLimitMiddleware{
		Limiter: limiterInstance,
	}
}

// Middleware checks and enforces client rate limits.
func (m *RateLimitMiddleware) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		client, ok := auth.GetClient(r.Context())
		if !ok {
			writeError(w, http.StatusUnauthorized, "Authentication required")
			return
		}

		// Get rate limit from the client's subscription plan.
		requestsPerMinute := client.RequestsPerMinute

		if requestsPerMinute <= 0 {
			writeError(w, http.StatusInternalServerError, "Invalid client rate limit")
			return
		}

		// Maintain an independent bucket for each client.
		key := "rate_limit:client:" + strconv.Itoa(client.ID)

		// Refill tokens according to the subscription plan.
		refillRate := float64(requestsPerMinute) / 60.0

		allowed, err := m.Limiter.Allow(
			r.Context(),
			key,
			requestsPerMinute,
			refillRate,
		)

		if err != nil {
			writeError(w, http.StatusInternalServerError, "Rate limiter unavailable")
			return
		}

		if !allowed {
			// Record rate-limit rejections in Prometheus.
			if m.Metrics != nil {
				m.Metrics.RateLimitRejected.Inc()
			}

			w.Header().Set("Retry-After", "1")
			writeError(w, http.StatusTooManyRequests, "Rate limit exceeded")
			return
		}

		next.ServeHTTP(w, r)
	})
}

// writeError sends a JSON error response.
func writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	json.NewEncoder(w).Encode(map[string]string{
		"error": message,
	})
}
