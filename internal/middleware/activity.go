package middleware

import (
	"net/http"
	"strings"
	"time"

	"github.com/yourusername/api-rate-limiting-gateway/internal/activity"
)

func ActivityMiddleware(store *activity.Store, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		recorder := &responseRecorder{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}

		next.ServeHTTP(recorder, r)

		// Exclude admin and metrics endpoints from API activity.
		if store == nil || strings.HasPrefix(r.URL.Path, "/admin/") || r.URL.Path == "/metrics" {
			return
		}

		store.Add(activity.Entry{
			RequestID: GetRequestID(r.Context()),
			Method:    r.Method,
			Path:      r.URL.Path,
			Status:    recorder.statusCode,
			LatencyMs: float64(time.Since(start).Microseconds()) / 1000,
			Timestamp: time.Now(),
		})
	})
}
