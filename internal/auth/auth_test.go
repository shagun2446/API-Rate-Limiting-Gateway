package auth

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yourusername/api-rate-limiting-gateway/internal/store"
)

func setupAuthTest(t *testing.T) (*Authenticator, *pgxpool.Pool, string, int) {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	ctx := context.Background()

	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("Database connection failed: %v", err)
	}

	if err := db.Ping(ctx); err != nil {
		db.Close()
		t.Fatalf("Database ping failed: %v", err)
	}

	email := fmt.Sprintf("auth-test-%d@example.com", time.Now().UnixNano())

	client, apiKey, err := store.CreateClient(
		ctx, db, "Auth Test Client", email, 1,
	)
	if err != nil {
		db.Close()
		t.Fatalf("Client creation failed: %v", err)
	}

	t.Cleanup(func() {
		_, _ = db.Exec(ctx, "DELETE FROM clients WHERE id = $1", client.ID)
		db.Close()
	})

	return NewAuthenticator(db), db, apiKey, client.ID
}

func performRequest(handler http.Handler, apiKey string, bearer bool) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/test", nil)

	if apiKey != "" {
		if bearer {
			req.Header.Set("Authorization", "Bearer "+apiKey)
		} else {
			req.Header.Set("X-API-Key", apiKey)
		}
	}

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	return rec
}

func TestMissingAPIKey(t *testing.T) {
	auth := NewAuthenticator(nil)

	handler := auth.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	rec := performRequest(handler, "", false)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("Expected 401, got %d", rec.Code)
	}
}

func TestInvalidAPIKey(t *testing.T) {
	auth, _, _, _ := setupAuthTest(t)

	handler := auth.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	rec := performRequest(handler, "invalid-api-key", false)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("Expected 401, got %d", rec.Code)
	}
}

func TestValidAPIKey(t *testing.T) {
	auth, _, apiKey, clientID := setupAuthTest(t)

	handler := auth.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		client, ok := GetClient(r.Context())

		if !ok || client.ID != clientID {
			t.Error("Authenticated client was not stored in context")
		}

		w.WriteHeader(http.StatusOK)
	}))

	rec := performRequest(handler, apiKey, false)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d", rec.Code)
	}
}

func TestBearerTokenAuthentication(t *testing.T) {
	auth, _, apiKey, _ := setupAuthTest(t)

	handler := auth.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	rec := performRequest(handler, apiKey, true)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d", rec.Code)
	}
}

func TestInactiveAPIKey(t *testing.T) {
	auth, db, apiKey, _ := setupAuthTest(t)

	_, err := db.Exec(
		context.Background(),
		"UPDATE api_keys SET is_active = FALSE WHERE key_hash = $1",
		store.HashAPIKey(apiKey),
	)
	if err != nil {
		t.Fatalf("Failed to deactivate API key: %v", err)
	}

	handler := auth.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	rec := performRequest(handler, apiKey, false)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("Expected 401 for inactive key, got %d", rec.Code)
	}
}
