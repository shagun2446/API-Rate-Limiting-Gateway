package proxy

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNewProxyInvalidURL(t *testing.T) {
	tests := []struct {
		name string
		url  string
	}{
		{
			name: "invalid URL",
			url:  "%",
		},
		{
			name: "unsupported scheme",
			url:  "ftp://example.com",
		},
		{
			name: "missing host",
			url:  "http://",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewProxy(tt.url)

			if err == nil {
				t.Fatal("expected an error, got nil")
			}
		})
	}
}

func TestProxyForwardsRequest(t *testing.T) {
	var receivedMethod string
	var receivedPath string
	var receivedQuery string
	var receivedBody string
	var receivedGatewayHeader string

	backend := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			receivedMethod = r.Method
			receivedPath = r.URL.Path
			receivedQuery = r.URL.RawQuery
			receivedGatewayHeader = r.Header.Get("X-Gateway")

			body, _ := io.ReadAll(r.Body)
			receivedBody = string(body)

			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("Backend response"))
		},
	))
	defer backend.Close()

	proxy, err := NewProxy(backend.URL)
	if err != nil {
		t.Fatalf("failed to create proxy: %v", err)
	}

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/users?id=10",
		strings.NewReader("test request body"),
	)

	recorder := httptest.NewRecorder()

	proxy.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", recorder.Code)
	}

	if recorder.Body.String() != "Backend response" {
		t.Errorf("unexpected response body: %s", recorder.Body.String())
	}

	if receivedMethod != http.MethodPost {
		t.Errorf("expected POST method, got %s", receivedMethod)
	}

	if receivedPath != "/api/users" {
		t.Errorf("expected /api/users path, got %s", receivedPath)
	}

	if receivedQuery != "id=10" {
		t.Errorf("expected query id=10, got %s", receivedQuery)
	}

	if receivedBody != "test request body" {
		t.Errorf("unexpected request body: %s", receivedBody)
	}

	if receivedGatewayHeader != "API-Rate-Limiting-Gateway" {
		t.Errorf("unexpected X-Gateway header: %s", receivedGatewayHeader)
	}
}

func TestProxyBackendUnavailable(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {},
	))

	proxy, err := NewProxy(backend.URL)
	if err != nil {
		backend.Close()
		t.Fatalf("failed to create proxy: %v", err)
	}

	backend.Close()

	req := httptest.NewRequest(
		http.MethodGet,
		"/test",
		nil,
	)

	recorder := httptest.NewRecorder()

	proxy.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusBadGateway {
		t.Errorf(
			"expected status 502, got %d",
			recorder.Code,
		)
	}

	if !strings.Contains(
		recorder.Body.String(),
		"Backend service unavailable",
	) {
		t.Errorf(
			"unexpected error response: %s",
			recorder.Body.String(),
		)
	}
}
