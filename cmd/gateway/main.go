package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/yourusername/api-rate-limiting-gateway/internal/policy"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/yourusername/api-rate-limiting-gateway/internal/activity"
	"github.com/yourusername/api-rate-limiting-gateway/internal/admin"
	appmetrics "github.com/yourusername/api-rate-limiting-gateway/internal/metrics"

	"github.com/yourusername/api-rate-limiting-gateway/internal/auth"
	"github.com/yourusername/api-rate-limiting-gateway/internal/config"
	"github.com/yourusername/api-rate-limiting-gateway/internal/limiter"
	"github.com/yourusername/api-rate-limiting-gateway/internal/middleware"
	"github.com/yourusername/api-rate-limiting-gateway/internal/proxy"
	"github.com/yourusername/api-rate-limiting-gateway/internal/store"
)

func run() error {
	// Load configuration
	cfg, err := config.LoadConfig("configs/config.yaml")
	if err != nil {
		return err
	}

	// Create PostgreSQL connection URL
	dsn := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(cfg.Postgres.User, cfg.Postgres.Password),
		Host:   net.JoinHostPort(cfg.Postgres.Host, cfg.Postgres.Port),
		Path:   cfg.Postgres.Database,
	}

	query := url.Values{}
	query.Set("sslmode", cfg.Postgres.SSLMode)
	dsn.RawQuery = query.Encode()

	// Connect PostgreSQL
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := store.ConnectPostgres(ctx, dsn.String())
	if err != nil {
		return fmt.Errorf("postgres connection failed: %w", err)
	}
	defer db.Close()

	log.Println("PostgreSQL connected successfully!")

	// Connect Redis
	redisAddress := net.JoinHostPort(cfg.Redis.Host, cfg.Redis.Port)

	redisClient, err := store.ConnectRedis(
		ctx,
		redisAddress,
		cfg.Redis.Password,
		cfg.Redis.DB,
	)
	if err != nil {
		return fmt.Errorf("redis connection failed: %w", err)
	}
	defer redisClient.Close()

	log.Println("Redis connected successfully!")
	// Load saved rate-limit policies from PostgreSQL.
	initialPolicies, err := store.ListRateLimitPolicies(ctx, db)
	if err != nil {
		return fmt.Errorf("failed to load rate-limit policies: %w", err)
	}

	// Initialize the runtime policy manager.
	policyManager := policy.NewManager(initialPolicies)

	log.Printf("Loaded %d rate-limit policies", len(initialPolicies))

	// Initialize token bucket
	tokenBucket := limiter.NewTokenBucket(redisClient)

	// Initialize Prometheus metrics.
	gatewayMetrics := appmetrics.NewMetrics()

	// Initialize API activity store.
	activityStore := activity.NewStore()

	// Initialize authentication
	authenticator := auth.NewAuthenticator(db)

	// Initialize rate limiting middleware
	rateLimitMiddleware := middleware.NewRateLimitMiddleware(tokenBucket, policyManager)

	rateLimitMiddleware.Metrics = gatewayMetrics

	// Initialize reverse proxy
	backendProxy, err := proxy.NewProxy(cfg.Server.BackendURL)
	if err != nil {
		return fmt.Errorf("proxy initialization failed: %w", err)
	}

	// Apply middleware
	// Normal API gateway routes
	gatewayHandler := authenticator.Middleware(
		rateLimitMiddleware.Middleware(backendProxy),
	)

	// Separate admin routes
	adminToken := os.Getenv("ADMIN_TOKEN")

	mux := http.NewServeMux()

	// Prometheus metrics endpoint.
	mux.Handle(
		"GET /metrics",
		promhttp.HandlerFor(
			gatewayMetrics.Registry,
			promhttp.HandlerOpts{},
		),
	)

	// Create Client API
	mux.Handle(
		"POST /admin/clients",
		admin.AdminAuth(
			adminToken,
			admin.CreateClientHandler(db),
		),
	)

	// List All Clients API
	mux.Handle(
		"GET /admin/clients",
		admin.AdminAuth(
			adminToken,
			admin.ListClientsHandler(db),
		),
	)
	// Recent API Activity
	mux.Handle(
		"GET /admin/activity",
		admin.AdminAuth(
			adminToken,
			admin.ActivityHandler(activityStore),
		),
	)

	// Get Single Client API
	mux.Handle(
		"GET /admin/clients/{id}",
		admin.AdminAuth(
			adminToken,
			admin.GetClientHandler(db),
		),
	)

	// Update Client API
	mux.Handle(
		"PUT /admin/clients/{id}",
		admin.AdminAuth(
			adminToken,
			admin.UpdateClientHandler(db),
		),
	)

	// Delete Client API
	mux.Handle(
		"DELETE /admin/clients/{id}",
		admin.AdminAuth(
			adminToken,
			admin.DeleteClientHandler(db),
		),
	)

	// Rotate API Key
	mux.Handle(
		"POST /admin/clients/{id}/rotate-key",
		admin.AdminAuth(
			adminToken,
			admin.RotateAPIKeyHandler(db),
		),
	)
	// API Keys Management API

	// List all API keys
	mux.Handle(
		"GET /admin/api-keys",
		admin.AdminAuth(
			adminToken,
			admin.ListAPIKeysHandler(db),
		),
	)

	// Revoke individual API key
	mux.Handle(
		"POST /admin/api-keys/{id}/revoke",
		admin.AdminAuth(
			adminToken,
			admin.RevokeAPIKeyHandler(db),
		),
	)
	// Rate Limit Policies API

	// List all policies
	mux.Handle(
		"GET /admin/policies",
		admin.AdminAuth(
			adminToken,
			admin.ListRateLimitPoliciesHandler(db),
		),
	)

	// Create policy
	mux.Handle(
		"POST /admin/policies",
		admin.AdminAuth(
			adminToken,
			admin.CreateRateLimitPolicyHandler(db, policyManager),
		),
	)

	// Update policy
	mux.Handle(
		"PUT /admin/policies/{id}",
		admin.AdminAuth(
			adminToken,
			admin.UpdateRateLimitPolicyHandler(db, policyManager),
		),
	)

	// Delete policy
	mux.Handle(
		"DELETE /admin/policies/{id}",
		admin.AdminAuth(
			adminToken,
			admin.DeleteRateLimitPolicyHandler(db, policyManager),
		),
	)

	// Infrastructure Health Check
	mux.Handle(
		"GET /admin/health",
		admin.AdminAuth(
			adminToken,
			http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				ctx, cancel := context.WithTimeout(
					r.Context(),
					3*time.Second,
				)
				defer cancel()

				postgresStatus := "up"
				redisStatus := "up"
				overallStatus := http.StatusOK

				if err := db.Ping(ctx); err != nil {
					postgresStatus = "down"
					overallStatus = http.StatusServiceUnavailable
				}

				if err := redisClient.Ping(ctx).Err(); err != nil {
					redisStatus = "down"
					overallStatus = http.StatusServiceUnavailable
				}

				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(overallStatus)

				fmt.Fprintf(
					w,
					`{"status":"%s","postgres":"%s","redis":"%s"}`,
					map[bool]string{true: "up", false: "down"}[overallStatus == http.StatusOK],
					postgresStatus,
					redisStatus,
				)
			}),
		),
	)

	// All other requests go through the normal gateway.
	mux.Handle("/", gatewayHandler)

	// Initialize structured logger.
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	// Apply structured logging and Request ID middleware.
	handler := middleware.RequestIDMiddleware(
		middleware.LoggingMiddleware(
			logger,
			middleware.ActivityMiddleware(
				activityStore,
				middleware.MetricsMiddleware(gatewayMetrics, mux),
			),
		),
	)

	// Parse server timeouts
	readTimeout, err := time.ParseDuration(cfg.Server.ReadTimeout)
	if err != nil {
		return fmt.Errorf("invalid read timeout: %w", err)
	}

	writeTimeout, err := time.ParseDuration(cfg.Server.WriteTimeout)
	if err != nil {
		return fmt.Errorf("invalid write timeout: %w", err)
	}

	// Create HTTP server
	server := &http.Server{
		Addr:         net.JoinHostPort(cfg.Server.Host, cfg.Server.Port),
		Handler:      handler,
		ReadTimeout:  readTimeout,
		WriteTimeout: writeTimeout,
	}

	log.Printf("API Gateway running at http://localhost:%s\n", cfg.Server.Port)
	log.Printf("Forwarding requests to %s\n", cfg.Server.BackendURL)

	signalCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	serverErrors := make(chan error, 1)

	go func() {
		serverErrors <- server.ListenAndServe()
	}()

	log.Println("API Gateway started successfully!")

	select {
	case err := <-serverErrors:
		if err != nil && err != http.ErrServerClosed {
			return fmt.Errorf("gateway server failed: %w", err)
		}

	case <-signalCtx.Done():
		log.Println("Shutdown signal received. Starting graceful shutdown...")
	}

	shutdownCtx, cancelShutdown := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancelShutdown()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("Graceful shutdown failed: %v", err)

		if closeErr := server.Close(); closeErr != nil {
			return fmt.Errorf("failed to close server: %w", closeErr)
		}

		return fmt.Errorf("server shutdown failed: %w", err)
	}

	log.Println("HTTP server stopped gracefully.")

	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
