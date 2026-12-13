package middleware

import (
	"net/http"
	"strconv"
	"time"

	appmetrics "github.com/yourusername/api-rate-limiting-gateway/internal/metrics"
)

// MetricsMiddleware records HTTP request metrics.
func MetricsMiddleware(
	m *appmetrics.Metrics,
	next http.Handler,
) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		start := time.Now()

		recorder := &responseRecorder{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}

		next.ServeHTTP(recorder, r)

		duration := time.Since(start).Seconds()
		status := strconv.Itoa(recorder.statusCode)

		m.RequestsTotal.WithLabelValues(
			r.Method,
			status,
		).Inc()

		m.RequestDuration.WithLabelValues(
			r.Method,
		).Observe(duration)
	})
}
