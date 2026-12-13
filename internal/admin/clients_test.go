package admin

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Test Admin Authentication
func TestAdminAuth(t *testing.T) {

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	tests := []struct {
		name       string
		token      string
		header     string
		wantStatus int
	}{
		{"Valid token", "secret123", "secret123", http.StatusOK},
		{"Invalid token", "secret123", "wrong", http.StatusUnauthorized},
		{"Missing token", "secret123", "", http.StatusUnauthorized},
		{"Unconfigured token", "", "secret123", http.StatusServiceUnavailable},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			handler := AdminAuth(tt.token, next)

			req := httptest.NewRequest(http.MethodGet, "/admin/clients", nil)

			if tt.header != "" {
				req.Header.Set("X-Admin-Token", tt.header)
			}

			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("Expected status %d, got %d",
					tt.wantStatus, rec.Code)
			}
		})
	}
}

// Test Create Client Validation
func TestCreateClientValidation(t *testing.T) {

	tests := []struct {
		name       string
		method     string
		body       string
		wantStatus int
	}{
		{
			"Wrong HTTP method",
			http.MethodGet,
			"",
			http.StatusMethodNotAllowed,
		},
		{
			"Invalid JSON",
			http.MethodPost,
			"{invalid}",
			http.StatusBadRequest,
		},
		{
			"Missing name",
			http.MethodPost,
			`{"email":"test@example.com","plan_id":1}`,
			http.StatusBadRequest,
		},
		{
			"Invalid plan ID",
			http.MethodPost,
			`{"name":"Test","email":"test@example.com","plan_id":0}`,
			http.StatusBadRequest,
		},
		{
			"Unknown field",
			http.MethodPost,
			`{"name":"Test","email":"test@example.com","plan_id":1,"extra":"value"}`,
			http.StatusBadRequest,
		},
		{
			"Multiple JSON objects",
			http.MethodPost,
			`{"name":"Test","email":"test@example.com","plan_id":1} {"extra":true}`,
			http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			req := httptest.NewRequest(
				tt.method,
				"/admin/clients",
				bytes.NewBufferString(tt.body),
			)

			rec := httptest.NewRecorder()

			CreateClientHandler(nil).ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("Expected status %d, got %d",
					tt.wantStatus, rec.Code)
			}
		})
	}
}

// Test Client ID Validation
func TestClientIDValidation(t *testing.T) {

	tests := []struct {
		name       string
		method     string
		id         string
		handler    func(*http.Request) http.HandlerFunc
		wantStatus int
	}{
		{
			"Invalid Get ID",
			http.MethodGet,
			"abc",
			func(r *http.Request) http.HandlerFunc {
				return GetClientHandler(nil)
			},
			http.StatusBadRequest,
		},
		{
			"Invalid Update ID",
			http.MethodPut,
			"abc",
			func(r *http.Request) http.HandlerFunc {
				return UpdateClientHandler(nil)
			},
			http.StatusBadRequest,
		},
		{
			"Invalid Delete ID",
			http.MethodDelete,
			"abc",
			func(r *http.Request) http.HandlerFunc {
				return DeleteClientHandler(nil)
			},
			http.StatusBadRequest,
		},
		{
			"Invalid Rotate ID",
			http.MethodPost,
			"abc",
			func(r *http.Request) http.HandlerFunc {
				return RotateAPIKeyHandler(nil)
			},
			http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			req := httptest.NewRequest(tt.method, "/admin/clients/abc", nil)
			req.SetPathValue("id", tt.id)

			rec := httptest.NewRecorder()

			tt.handler(req).ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("Expected status %d, got %d",
					tt.wantStatus, rec.Code)
			}
		})
	}
}

// Test Update Client Validation
func TestUpdateClientValidation(t *testing.T) {

	req := httptest.NewRequest(
		http.MethodPut,
		"/admin/clients/1",
		bytes.NewBufferString(`{"name":"","email":"test@example.com","plan_id":1}`),
	)

	req.SetPathValue("id", "1")

	rec := httptest.NewRecorder()

	UpdateClientHandler(nil).ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", rec.Code)
	}
}

// Test JSON Error Response
func TestWriteError(t *testing.T) {

	rec := httptest.NewRecorder()

	writeError(rec, http.StatusBadRequest, "Test error")

	if rec.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", rec.Code)
	}

	if !bytes.Contains(rec.Body.Bytes(), []byte("Test error")) {
		t.Error("Expected error message in response")
	}

	if !strings.Contains(rec.Header().Get("Content-Type"), "application/json") {
		t.Error("Expected JSON content type")
	}
}
