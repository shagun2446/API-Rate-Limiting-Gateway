package policy

import (
	"strings"
	"sync"

	"github.com/yourusername/api-rate-limiting-gateway/internal/store"
)

// Manager stores active rate-limit policies in memory.
type Manager struct {
	mu       sync.RWMutex
	policies []store.RateLimitPolicy
}

// NewManager creates a policy manager with initial policies.
func NewManager(policies []store.RateLimitPolicy) *Manager {
	manager := &Manager{}
	manager.Replace(policies)
	return manager
}

// Replace safely replaces all stored policies.
func (m *Manager) Replace(policies []store.RateLimitPolicy) {
	copied := make([]store.RateLimitPolicy, len(policies))
	copy(copied, policies)

	m.mu.Lock()
	m.policies = copied
	m.mu.Unlock()
}

// List returns a copy of all stored policies.
func (m *Manager) List() []store.RateLimitPolicy {
	m.mu.RLock()
	defer m.mu.RUnlock()

	copied := make([]store.RateLimitPolicy, len(m.policies))
	copy(copied, m.policies)

	return copied
}

// Match returns enabled policies matching the route and HTTP method.
// Exact method policies take precedence over wildcard policies
// for the same identity type.
func (m *Manager) Match(route, method string) []store.RateLimitPolicy {
	m.mu.RLock()
	defer m.mu.RUnlock()

	method = strings.ToUpper(method)

	selected := make(map[string]store.RateLimitPolicy)
	exact := make(map[string]bool)

	for _, p := range m.policies {
		if !p.Enabled || p.RoutePattern != route {
			continue
		}

		identity := p.IdentityType

		if p.HTTPMethod == method {
			selected[identity] = p
			exact[identity] = true
			continue
		}

		if p.HTTPMethod == "*" && !exact[identity] {
			selected[identity] = p
		}
	}

	matched := make([]store.RateLimitPolicy, 0, len(selected))

	for _, p := range selected {
		matched = append(matched, p)
	}

	return matched
}
