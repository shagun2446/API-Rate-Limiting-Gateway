package store

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// APIKey represents API key metadata.
// The original API key secret is never stored or returned.
type APIKey struct {
	ID         int        `json:"id"`
	ClientID   int        `json:"client_id"`
	ClientName string     `json:"client_name"`
	ClientEmail string    `json:"client_email"`
	KeyPrefix  string     `json:"key_prefix"`
	IsActive   bool       `json:"is_active"`
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
}

// ListAPIKeys retrieves API key metadata with associated client details.
func ListAPIKeys(
	ctx context.Context,
	db *pgxpool.Pool,
) ([]APIKey, error) {

	rows, err := db.Query(ctx, `
		SELECT
			ak.id,
			ak.client_id,
			c.name,
			c.email,
			ak.key_prefix,
			ak.is_active,
			ak.created_at,
			ak.last_used_at
		FROM api_keys ak
		JOIN clients c ON ak.client_id = c.id
		ORDER BY ak.created_at DESC
	`)

	if err != nil {
		return nil, fmt.Errorf("failed to list API keys: %w", err)
	}

	defer rows.Close()

	var keys []APIKey

	for rows.Next() {
		var key APIKey

		err := rows.Scan(
			&key.ID,
			&key.ClientID,
			&key.ClientName,
			&key.ClientEmail,
			&key.KeyPrefix,
			&key.IsActive,
			&key.CreatedAt,
			&key.LastUsedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to scan API key: %w", err)
		}

		keys = append(keys, key)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read API keys: %w", err)
	}

	return keys, nil
}

// RevokeAPIKey deactivates one active API key.
func RevokeAPIKey(
	ctx context.Context,
	db *pgxpool.Pool,
	keyID int,
) error {

	var id int

	err := db.QueryRow(ctx, `
		UPDATE api_keys
		SET is_active = FALSE
		WHERE id = $1
		  AND is_active = TRUE
		RETURNING id
	`, keyID).Scan(&id)

	if err != nil {
		if err == pgx.ErrNoRows {
			return fmt.Errorf("API key not found or already inactive")
		}

		return fmt.Errorf("failed to revoke API key: %w", err)
	}

	return nil
}
