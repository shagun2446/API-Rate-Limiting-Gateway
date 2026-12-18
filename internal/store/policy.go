package store

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RateLimitPolicy struct {
	ID            int       `json:"id"`
	RoutePattern  string    `json:"route_pattern"`
	HTTPMethod    string    `json:"http_method"`
	IdentityType  string    `json:"identity_type"`
	Algorithm     string    `json:"algorithm"`
	RateLimit     int       `json:"rate_limit"`
	WindowSeconds int       `json:"window_seconds"`
	Burst         int       `json:"burst"`
	Enabled       bool      `json:"enabled"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func ValidatePolicy(p *RateLimitPolicy) error {
	if p == nil {
		return fmt.Errorf("policy is required")
	}

	p.RoutePattern = strings.TrimSpace(p.RoutePattern)
	p.HTTPMethod = strings.ToUpper(strings.TrimSpace(p.HTTPMethod))
	p.IdentityType = strings.ToLower(strings.TrimSpace(p.IdentityType))
	p.Algorithm = strings.ToLower(strings.TrimSpace(p.Algorithm))

	if p.RoutePattern == "" || !strings.HasPrefix(p.RoutePattern, "/") {
		return fmt.Errorf("route pattern must start with /")
	}

	if len(p.RoutePattern) > 255 {
		return fmt.Errorf("route pattern is too long")
	}

	if p.HTTPMethod == "" {
		p.HTTPMethod = "*"
	}

	if p.HTTPMethod != "*" {
		switch p.HTTPMethod {
		case "GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS":
		default:
			return fmt.Errorf("unsupported HTTP method")
		}
	}

	if p.IdentityType != "api_key" && p.IdentityType != "ip" {
		return fmt.Errorf("identity type must be api_key or ip")
	}

	switch p.Algorithm {
	case "token_bucket", "sliding_window", "leaky_bucket", "fixed_window":
	default:
		return fmt.Errorf("unsupported rate limit algorithm")
	}

	if p.RateLimit <= 0 || p.RateLimit > 1000000 {
		return fmt.Errorf("rate limit must be between 1 and 1000000")
	}

	if p.WindowSeconds <= 0 || p.WindowSeconds > 86400 {
		return fmt.Errorf("window must be between 1 and 86400 seconds")
	}

	if p.Burst < 0 || p.Burst > 1000000 {
		return fmt.Errorf("burst must be between 0 and 1000000")
	}

	return nil
}

func ListRateLimitPolicies(
	ctx context.Context,
	db *pgxpool.Pool,
) ([]RateLimitPolicy, error) {
	rows, err := db.Query(ctx, `
		SELECT id, route_pattern, http_method, identity_type,
		       algorithm, rate_limit, window_seconds, burst,
		       enabled, created_at, updated_at
		FROM rate_limit_policies
		ORDER BY id
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to list policies: %w", err)
	}
	defer rows.Close()

	policies := make([]RateLimitPolicy, 0)

	for rows.Next() {
		var p RateLimitPolicy

		err := rows.Scan(
			&p.ID, &p.RoutePattern, &p.HTTPMethod,
			&p.IdentityType, &p.Algorithm, &p.RateLimit,
			&p.WindowSeconds, &p.Burst, &p.Enabled,
			&p.CreatedAt, &p.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan policy: %w", err)
		}

		policies = append(policies, p)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read policies: %w", err)
	}

	return policies, nil
}

func CreateRateLimitPolicy(
	ctx context.Context,
	db *pgxpool.Pool,
	p *RateLimitPolicy,
) (*RateLimitPolicy, error) {
	if err := ValidatePolicy(p); err != nil {
		return nil, err
	}

	err := db.QueryRow(ctx, `
		INSERT INTO rate_limit_policies (
			route_pattern, http_method, identity_type,
			algorithm, rate_limit, window_seconds, burst, enabled
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at, updated_at
	`,
		p.RoutePattern, p.HTTPMethod, p.IdentityType,
		p.Algorithm, p.RateLimit, p.WindowSeconds,
		p.Burst, p.Enabled,
	).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to create policy: %w", err)
	}

	return p, nil
}

func UpdateRateLimitPolicy(
	ctx context.Context,
	db *pgxpool.Pool,
	id int,
	p *RateLimitPolicy,
) (*RateLimitPolicy, error) {
	if id <= 0 {
		return nil, fmt.Errorf("invalid policy ID")
	}

	if err := ValidatePolicy(p); err != nil {
		return nil, err
	}

	err := db.QueryRow(ctx, `
		UPDATE rate_limit_policies
		SET route_pattern = $1,
		    http_method = $2,
		    identity_type = $3,
		    algorithm = $4,
		    rate_limit = $5,
		    window_seconds = $6,
		    burst = $7,
		    enabled = $8,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $9
		RETURNING id, created_at, updated_at
	`,
		p.RoutePattern, p.HTTPMethod, p.IdentityType,
		p.Algorithm, p.RateLimit, p.WindowSeconds,
		p.Burst, p.Enabled, id,
	).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("policy not found")
		}
		return nil, fmt.Errorf("failed to update policy: %w", err)
	}

	return p, nil
}

func DeleteRateLimitPolicy(
	ctx context.Context,
	db *pgxpool.Pool,
	id int,
) error {
	if id <= 0 {
		return fmt.Errorf("invalid policy ID")
	}

	result, err := db.Exec(ctx, `
		DELETE FROM rate_limit_policies WHERE id = $1
	`, id)

	if err != nil {
		return fmt.Errorf("failed to delete policy: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("policy not found")
	}

	return nil
}
