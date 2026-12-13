package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yourusername/api-rate-limiting-gateway/internal/auth"
	"github.com/yourusername/api-rate-limiting-gateway/internal/store"
)

// MockRateLimiter simulates Redis rate limiter responses.
type MockRateLimiter struct {
	allowed bool
	err     error
}

func (m *MockRateLimiter) Allow(
	ctx context.Context,
	key string,
	capacity int,
	refillRate float64,
) (bool, error) {
	return m.allowed, m.err
}

// Test unauthenticated requests.
func TestUnauthenticatedRequest(t *testing.T) {
	mock := &MockRateLimiter{allowed: true}
	middleware := NewRateLimitMiddleware(mock)

	handler := middleware.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("Expected 401, got %d", rec.Code)
	}
}

// Test requests within rate limit.
func TestAllowedRequest(t *testing.T) {
	mock := &MockRateLimiter{allowed: true}
	middleware := NewRateLimitMiddleware(mock)

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	handler := middleware.Middleware(next)

	client := &store.Client{
		ID:                1,
		RequestsPerMinute: 60,
	}

	ctx := auth.WithClient(context.Background(), client)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d", rec.Code)
	}
}

// Test exceeded rate limit.
func TestRateLimitExceeded(t *testing.T) {
	mock := &MockRateLimiter{allowed: false}
	middleware := NewRateLimitMiddleware(mock)

	handler := middleware.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("Next handler should not be called")
	}))

	client := &store.Client{
		ID:                2,
		RequestsPerMinute: 60,
	}

	ctx := auth.WithClient(context.Background(), client)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusTooManyRequests {
		t.Errorf("Expected 429, got %d", rec.Code)
	}

	if rec.Header().Get("Retry-After") != "1" {
		t.Error("Expected Retry-After header to be 1")
	}
}

// Test invalid client rate limit.
func TestInvalidClientRateLimit(t *testing.T) {
	mock := &MockRateLimiter{allowed: true}
	middleware := NewRateLimitMiddleware(mock)

	handler := middleware.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("Next handler should not be called")
	}))

	client := &store.Client{
		ID:                3,
		RequestsPerMinute: 0,
	}

	ctx := auth.WithClient(context.Background(), client)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("Expected 500, got %d", rec.Code)
	}
}

// Test Redis rate limiter error.
func TestRateLimiterError(t *testing.T) {
	mock := &MockRateLimiter{
		allowed: false,
		err:     errors.New("Redis connection failed"),
	}

	middleware := NewRateLimitMiddleware(mock)

	handler := middleware.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("Next handler should not be called")
	}))

	client := &store.Client{
		ID:                4,
		RequestsPerMinute: 60,
	}

	ctx := auth.WithClient(context.Background(), client)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("Expected 500, got %d", rec.Code)
	}
}
