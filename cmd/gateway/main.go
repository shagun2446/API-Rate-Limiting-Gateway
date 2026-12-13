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

	"github.com/prometheus/client_golang/prometheus/promhttp"
	appmetrics "github.com/yourusername/api-rate-limiting-gateway/internal/metrics"

	"github.com/yourusername/api-rate-limiting-gateway/internal/admin"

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

	// Initialize token bucket
	tokenBucket := limiter.NewTokenBucket(redisClient)

	// Initialize Prometheus metrics.
	gatewayMetrics := appmetrics.NewMetrics()

	// Initialize authentication
	authenticator := auth.NewAuthenticator(db)

	// Initialize rate limiting middleware
	rateLimitMiddleware := middleware.NewRateLimitMiddleware(tokenBucket)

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

	// All other requests go through the normal gateway.
	mux.Handle("/", gatewayHandler)

	// Initialize structured logger.
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	// Apply structured logging and Request ID middleware.
	handler := middleware.RequestIDMiddleware(
		middleware.LoggingMiddleware(
			logger,
			middleware.MetricsMiddleware(gatewayMetrics, mux),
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
