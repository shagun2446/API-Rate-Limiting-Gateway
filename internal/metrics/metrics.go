package metrics

import "github.com/prometheus/client_golang/prometheus"

type Metrics struct {
	Registry          *prometheus.Registry
	RequestsTotal     *prometheus.CounterVec
	RequestDuration   *prometheus.HistogramVec
	RateLimitRejected prometheus.Counter
}

func NewMetrics() *Metrics {
	registry := prometheus.NewRegistry()

	requestsTotal := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "gateway_http_requests_total",
			Help: "Total number of HTTP requests.",
		},
		[]string{"method", "status"},
	)

	requestDuration := prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "gateway_http_request_duration_seconds",
			Help:    "HTTP request processing duration in seconds.",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method"},
	)

	rateLimitRejected := prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "gateway_rate_limit_rejected_total",
			Help: "Total number of requests rejected by rate limiting.",
		},
	)

	registry.MustRegister(
		requestsTotal,
		requestDuration,
		rateLimitRejected,
	)

	return &Metrics{
		Registry:          registry,
		RequestsTotal:     requestsTotal,
		RequestDuration:   requestDuration,
		RateLimitRejected: rateLimitRejected,
	}
}
