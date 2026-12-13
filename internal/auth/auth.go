package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/yourusername/api-rate-limiting-gateway/internal/store"
)

// contextKey is used to store authenticated client information.
type contextKey string

const clientContextKey contextKey = "authenticated_client"

// Authenticator handles API key authentication.
type Authenticator struct {
	DB *pgxpool.Pool
}

// NewAuthenticator creates a new authenticator.
func NewAuthenticator(db *pgxpool.Pool) *Authenticator {
	return &Authenticator{
		DB: db,
	}
}

// Middleware validates API keys before processing requests.
func (a *Authenticator) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		// Read API key from request header.
		apiKey := strings.TrimSpace(r.Header.Get("X-API-Key"))

		// Also support Bearer token authentication.
		if apiKey == "" {
			authHeader := r.Header.Get("Authorization")
			token, found := strings.CutPrefix(authHeader, "Bearer ")

			if found {
				apiKey = strings.TrimSpace(token)
			}
		}

		// Check whether API key exists.
		if apiKey == "" {
			writeError(w, http.StatusUnauthorized, "API key is missing")
			return
		}

		// Validate API key using PostgreSQL.
		client, err := store.GetClientByAPIKey(
			r.Context(),
			a.DB,
			apiKey,
		)

		if err != nil {
			writeError(w, http.StatusUnauthorized, "Invalid API key")
			return
		}

		// Store authenticated client in request context.
		ctx := context.WithValue(
			r.Context(),
			clientContextKey,
			client,
		)

		// Continue request processing.
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// GetClient retrieves authenticated client information.
func GetClient(ctx context.Context) (*store.Client, bool) {
	client, ok := ctx.Value(clientContextKey).(*store.Client)
	return client, ok
}

// WithClient adds an authenticated client to the request context.
func WithClient(ctx context.Context, client *store.Client) context.Context {
	return context.WithValue(ctx, clientContextKey, client)
}

// writeError sends a JSON error response.
func writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	json.NewEncoder(w).Encode(map[string]string{
		"error": message,
	})
}
