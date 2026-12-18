package policy

import (
	"testing"

	"github.com/yourusername/api-rate-limiting-gateway/internal/store"
)

func TestNewManager(t *testing.T) {
	policies := []store.RateLimitPolicy{
		{
			ID:            1,
			RoutePattern:  "/get",
			HTTPMethod:    "GET",
			IdentityType:  "api_key",
			Algorithm:     "token_bucket",
			RateLimit:     10,
			WindowSeconds: 60,
			Enabled:       true,
		},
	}

	manager := NewManager(policies)
	result := manager.List()

	if len(result) != 1 {
		t.Fatalf("expected 1 policy, got %d", len(result))
	}

	if result[0].RoutePattern != "/get" {
		t.Errorf("expected route /get, got %s", result[0].RoutePattern)
	}
}

func TestReplacePolicies(t *testing.T) {
	manager := NewManager(nil)

	policies := []store.RateLimitPolicy{
		{
			ID:            2,
			RoutePattern:  "/users",
			HTTPMethod:    "POST",
			IdentityType:  "ip",
			Algorithm:     "fixed_window",
			RateLimit:     20,
			WindowSeconds: 60,
			Enabled:       true,
		},
	}

	manager.Replace(policies)
	result := manager.List()

	if len(result) != 1 {
		t.Fatalf("expected 1 policy, got %d", len(result))
	}

	if result[0].ID != 2 {
		t.Errorf("expected policy ID 2, got %d", result[0].ID)
	}
}

func TestManagerCopiesPolicies(t *testing.T) {
	policies := []store.RateLimitPolicy{
		{
			ID:           1,
			RoutePattern: "/get",
		},
	}

	manager := NewManager(policies)

	policies[0].RoutePattern = "/changed"

	result := manager.List()

	if result[0].RoutePattern != "/get" {
		t.Errorf("manager policy changed unexpectedly: %s", result[0].RoutePattern)
	}

	result[0].RoutePattern = "/another-change"

	secondResult := manager.List()

	if secondResult[0].RoutePattern != "/get" {
		t.Errorf("manager internal policy was modified: %s", secondResult[0].RoutePattern)
	}
}

// TestMatchExactRoute tests exact route matching.
func TestMatchExactRoute(t *testing.T) {
	manager := NewManager([]store.RateLimitPolicy{
		{
			ID:           1,
			RoutePattern: "/get",
			HTTPMethod:   "GET",
			Enabled:      true,
		},
	})

	result := manager.Match("/get", "GET")

	if len(result) != 1 {
		t.Fatalf("expected 1 matching policy, got %d", len(result))
	}
}

// TestMatchHTTPMethod tests HTTP method matching.
func TestMatchHTTPMethod(t *testing.T) {
	manager := NewManager([]store.RateLimitPolicy{
		{
			ID:           1,
			RoutePattern: "/users",
			HTTPMethod:   "POST",
			Enabled:      true,
		},
	})

	result := manager.Match("/users", "GET")

	if len(result) != 0 {
		t.Errorf("expected no matching policies, got %d", len(result))
	}
}

// TestMatchDisabledPolicy ensures disabled policies are ignored.
func TestMatchDisabledPolicy(t *testing.T) {
	manager := NewManager([]store.RateLimitPolicy{
		{
			ID:           1,
			RoutePattern: "/get",
			HTTPMethod:   "GET",
			Enabled:      false,
		},
	})

	result := manager.Match("/get", "GET")

	if len(result) != 0 {
		t.Errorf("expected 0 matching policies, got %d", len(result))
	}
}

// TestMatchWildcardMethod tests policies using wildcard HTTP method.
func TestMatchWildcardMethod(t *testing.T) {
	manager := NewManager([]store.RateLimitPolicy{
		{
			ID:           1,
			RoutePattern: "/get",
			HTTPMethod:   "*",
			Enabled:      true,
		},
	})

	result := manager.Match("/get", "POST")

	if len(result) != 1 {
		t.Errorf("expected 1 matching policy, got %d", len(result))
	}
}
