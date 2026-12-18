package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yourusername/api-rate-limiting-gateway/internal/auth"
	"github.com/yourusername/api-rate-limiting-gateway/internal/policy"
	"github.com/yourusername/api-rate-limiting-gateway/internal/store"
)

// MockRateLimiter simulates Redis rate limiter responses.
type MockRateLimiter struct {
	allowed       bool
	err           error
	policyAllowed bool
	policyErr     error
	policyCalls   int
	lastPolicyKey string
	lastPolicy    store.RateLimitPolicy
}

func (m *MockRateLimiter) Allow(
	ctx context.Context,
	key string,
	capacity int,
	refillRate float64,
) (bool, error) {
	return m.allowed, m.err
}

// AllowPolicy simulates custom policy rate limiting.
func (m *MockRateLimiter) AllowPolicy(
	ctx context.Context,
	key string,
	p store.RateLimitPolicy,
) (bool, error) {
	m.policyCalls++
	m.lastPolicyKey = key
	m.lastPolicy = p
	return m.policyAllowed, m.policyErr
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

// Test API key-based custom policy.
func TestAPIKeyPolicyEnforcement(t *testing.T) {
	mock := &MockRateLimiter{
		policyAllowed: true,
	}

	p := store.RateLimitPolicy{
		ID:            101,
		RoutePattern:  "/",
		HTTPMethod:    "GET",
		IdentityType:  "api_key",
		Algorithm:     "token_bucket",
		RateLimit:     10,
		WindowSeconds: 60,
		Burst:         2,
		Enabled:       true,
	}

	manager := policy.NewManager([]store.RateLimitPolicy{p})
	middleware := NewRateLimitMiddleware(mock, manager)

	handler := middleware.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	client := &store.Client{
		ID:                10,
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

	if mock.policyCalls != 1 {
		t.Errorf("Expected 1 policy call, got %d", mock.policyCalls)
	}

	if mock.lastPolicyKey != "rate_limit:policy:101:client:10" {
		t.Errorf("Unexpected policy key: %s", mock.lastPolicyKey)
	}
}

// Test IP-based custom policy.
func TestIPPolicyEnforcement(t *testing.T) {
	mock := &MockRateLimiter{
		policyAllowed: true,
	}

	p := store.RateLimitPolicy{
		ID:            102,
		RoutePattern:  "/",
		HTTPMethod:    "GET",
		IdentityType:  "ip",
		Algorithm:     "fixed_window",
		RateLimit:     5,
		WindowSeconds: 60,
		Burst:         0,
		Enabled:       true,
	}

	manager := policy.NewManager([]store.RateLimitPolicy{p})
	middleware := NewRateLimitMiddleware(mock, manager)

	handler := middleware.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	client := &store.Client{
		ID:                11,
		RequestsPerMinute: 60,
	}

	ctx := auth.WithClient(context.Background(), client)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req = req.WithContext(ctx)
	req.RemoteAddr = "192.0.2.10:12345"

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d", rec.Code)
	}

	if mock.policyCalls != 1 {
		t.Errorf("Expected 1 policy call, got %d", mock.policyCalls)
	}

	if mock.lastPolicyKey != "rate_limit:policy:102:ip:192.0.2.10" {
		t.Errorf("Unexpected policy key: %s", mock.lastPolicyKey)
	}
}

// Test custom policy rejection.
func TestCustomPolicyRateLimitExceeded(t *testing.T) {
	mock := &MockRateLimiter{
		policyAllowed: false,
	}

	p := store.RateLimitPolicy{
		ID:            103,
		RoutePattern:  "/",
		HTTPMethod:    "GET",
		IdentityType:  "api_key",
		Algorithm:     "sliding_window",
		RateLimit:     2,
		WindowSeconds: 60,
		Enabled:       true,
	}

	manager := policy.NewManager([]store.RateLimitPolicy{p})
	middleware := NewRateLimitMiddleware(mock, manager)

	handler := middleware.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("Next handler should not be called")
	}))

	client := &store.Client{
		ID:                12,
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
}
