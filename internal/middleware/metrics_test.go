package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	appmetrics "github.com/yourusername/api-rate-limiting-gateway/internal/metrics"
)

func TestMetricsMiddleware(t *testing.T) {
	gatewayMetrics := appmetrics.NewMetrics()

	handler := MetricsMiddleware(
		gatewayMetrics,
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusCreated)
		}),
	)

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusCreated,
			rec.Code,
		)
	}

	metricFamilies, err := gatewayMetrics.Registry.Gather()
	if err != nil {
		t.Fatalf("failed to gather metrics: %v", err)
	}

	var requestsFound bool
	var durationFound bool

	for _, family := range metricFamilies {
		switch family.GetName() {

		case "gateway_http_requests_total":
			requestsFound = true

			if len(family.Metric) == 0 {
				t.Fatal("request counter has no recorded metrics")
			}

			if family.Metric[0].GetCounter().GetValue() != 1 {
				t.Error("expected request counter value to be 1")
			}

		case "gateway_http_request_duration_seconds":
			durationFound = true

			if len(family.Metric) == 0 {
				t.Fatal("request duration has no recorded metrics")
			}

			if family.Metric[0].GetHistogram().GetSampleCount() != 1 {
				t.Error("expected histogram sample count to be 1")
			}
		}
	}

	if !requestsFound {
		t.Error("HTTP request counter metric not found")
	}

	if !durationFound {
		t.Error("HTTP request duration metric not found")
	}
}
