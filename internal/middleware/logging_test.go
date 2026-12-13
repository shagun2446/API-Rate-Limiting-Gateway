package middleware

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLoggingMiddleware(t *testing.T) {
	var logBuffer bytes.Buffer

	logger := slog.New(slog.NewJSONHandler(&logBuffer, nil))

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
	})

	loggingHandler := LoggingMiddleware(logger, handler)

	req := httptest.NewRequest(http.MethodPost, "/test", nil)
	recorder := httptest.NewRecorder()

	loggingHandler.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", recorder.Code)
	}

	var logEntry map[string]interface{}

	if err := json.Unmarshal(logBuffer.Bytes(), &logEntry); err != nil {
		t.Fatalf("failed to parse JSON log: %v", err)
	}

	if logEntry["msg"] != "HTTP request completed" {
		t.Errorf("unexpected log message: %v", logEntry["msg"])
	}

	if logEntry["method"] != "POST" {
		t.Errorf("expected POST method, got %v", logEntry["method"])
	}

	if logEntry["path"] != "/test" {
		t.Errorf("expected /test path, got %v", logEntry["path"])
	}

	if logEntry["status"].(float64) != 201 {
		t.Errorf("expected status 201, got %v", logEntry["status"])
	}

	if _, exists := logEntry["duration"]; !exists {
		t.Error("duration field missing from log")
	}
}

func TestLoggingMiddlewareWithRequestID(t *testing.T) {
	var logBuffer bytes.Buffer

	logger := slog.New(slog.NewJSONHandler(&logBuffer, nil))

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	combinedHandler := RequestIDMiddleware(
		LoggingMiddleware(logger, handler),
	)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	recorder := httptest.NewRecorder()

	combinedHandler.ServeHTTP(recorder, req)

	requestID := recorder.Header().Get("X-Request-ID")

	if requestID == "" {
		t.Fatal("request ID missing from response")
	}

	if !strings.Contains(logBuffer.String(), requestID) {
		t.Error("request ID missing from structured log")
	}
}
