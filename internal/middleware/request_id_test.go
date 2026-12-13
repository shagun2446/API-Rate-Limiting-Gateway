package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGenerateRequestID(t *testing.T) {
	id1, err := GenerateRequestID()
	if err != nil {
		t.Fatalf("failed to generate request ID: %v", err)
	}

	id2, err := GenerateRequestID()
	if err != nil {
		t.Fatalf("failed to generate request ID: %v", err)
	}

	if id1 == "" {
		t.Fatal("request ID should not be empty")
	}

	if id1 == id2 {
		t.Fatal("request IDs should be unique")
	}

	if len(id1) != 32 {
		t.Fatalf("expected 32 characters, got %d", len(id1))
	}
}

func TestRequestIDMiddleware(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := GetRequestID(r.Context())

		if requestID == "" {
			t.Error("request ID missing from context")
		}

		w.WriteHeader(http.StatusOK)
	})

	middleware := RequestIDMiddleware(handler)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	recorder := httptest.NewRecorder()

	middleware.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", recorder.Code)
	}

	requestID := recorder.Header().Get("X-Request-ID")

	if requestID == "" {
		t.Fatal("X-Request-ID header missing")
	}

	if len(requestID) != 32 {
		t.Fatalf("expected 32 characters, got %d", len(requestID))
	}
}
