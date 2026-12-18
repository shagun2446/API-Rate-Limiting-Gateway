package middleware

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strconv"

	"github.com/yourusername/api-rate-limiting-gateway/internal/auth"
	appmetrics "github.com/yourusername/api-rate-limiting-gateway/internal/metrics"
	"github.com/yourusername/api-rate-limiting-gateway/internal/policy"
	"github.com/yourusername/api-rate-limiting-gateway/internal/store"
)

// RateLimiter defines the existing Token Bucket interface.
type RateLimiter interface {
	Allow(
		ctx context.Context,
		key string,
		capacity int,
		refillRate float64,
	) (bool, error)
}

// PolicyRateLimiter supports saved rate-limit policies.
type PolicyRateLimiter interface {
	AllowPolicy(
		ctx context.Context,
		key string,
		p store.RateLimitPolicy,
	) (bool, error)
}

// RateLimitMiddleware handles request rate limiting.
type RateLimitMiddleware struct {
	Limiter  RateLimiter
	Metrics  *appmetrics.Metrics
	Policies *policy.Manager
}

// NewRateLimitMiddleware creates a new rate limit middleware.
func NewRateLimitMiddleware(
	limiterInstance RateLimiter,
	policyManagers ...*policy.Manager,
) *RateLimitMiddleware {

	m := &RateLimitMiddleware{
		Limiter: limiterInstance,
	}

	if len(policyManagers) > 0 {
		m.Policies = policyManagers[0]
	}

	return m
}

// Middleware checks and enforces client rate limits.
func (m *RateLimitMiddleware) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		client, ok := auth.GetClient(r.Context())
		if !ok {
			writeError(w, http.StatusUnauthorized, "Authentication required")
			return
		}

		// Check for matching custom policies.
		if m.Policies != nil {
			matchedPolicies := m.Policies.Match(
				r.URL.Path,
				r.Method,
			)

			if len(matchedPolicies) > 0 {
				policyLimiter, ok := m.Limiter.(PolicyRateLimiter)
				if !ok {
					writeError(
						w,
						http.StatusInternalServerError,
						"Policy rate limiter unavailable",
					)
					return
				}

				for _, p := range matchedPolicies {

					var identity string

					switch p.IdentityType {

					case "api_key":
						identity = "client:" + strconv.Itoa(client.ID)

					case "ip":
						ip, err := requestIP(r)
						if err != nil {
							writeError(
								w,
								http.StatusInternalServerError,
								"Unable to determine client IP",
							)
							return
						}

						identity = "ip:" + ip

					default:
						writeError(
							w,
							http.StatusInternalServerError,
							"Unsupported policy identity",
						)
						return
					}

					key := fmt.Sprintf(
						"rate_limit:policy:%d:%s",
						p.ID,
						identity,
					)

					allowed, err := policyLimiter.AllowPolicy(
						r.Context(),
						key,
						p,
					)

					if err != nil {
						writeError(
							w,
							http.StatusInternalServerError,
							"Rate limiter unavailable",
						)
						return
					}

					if !allowed {
						m.recordRejection()

						w.Header().Set("Retry-After", "1")

						writeError(
							w,
							http.StatusTooManyRequests,
							"Rate limit exceeded",
						)
						return
					}
				}

				// All matching custom policies passed.
				next.ServeHTTP(w, r)
				return
			}
		}

		// No custom policy matched: use subscription-based fallback.
		requestsPerMinute := client.RequestsPerMinute

		if requestsPerMinute <= 0 {
			writeError(
				w,
				http.StatusInternalServerError,
				"Invalid client rate limit",
			)
			return
		}

		key := "rate_limit:client:" + strconv.Itoa(client.ID)
		refillRate := float64(requestsPerMinute) / 60.0

		allowed, err := m.Limiter.Allow(
			r.Context(),
			key,
			requestsPerMinute,
			refillRate,
		)

		if err != nil {
			writeError(
				w,
				http.StatusInternalServerError,
				"Rate limiter unavailable",
			)
			return
		}

		if !allowed {
			m.recordRejection()

			w.Header().Set("Retry-After", "1")

			writeError(
				w,
				http.StatusTooManyRequests,
				"Rate limit exceeded",
			)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// requestIP extracts the IP from the direct TCP connection.
// It deliberately does not trust arbitrary X-Forwarded-For headers.
func requestIP(r *http.Request) (string, error) {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return "", fmt.Errorf("invalid remote address: %w", err)
	}

	ip := net.ParseIP(host)
	if ip == nil {
		return "", fmt.Errorf("invalid client IP")
	}

	return ip.String(), nil
}

// recordRejection updates the rate-limit rejection metric.
func (m *RateLimitMiddleware) recordRejection() {
	if m.Metrics != nil {
		m.Metrics.RateLimitRejected.Inc()
	}
}

// writeError sends a JSON error response.
func writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(map[string]string{
		"error": message,
	})
}
