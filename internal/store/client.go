package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Client represents an API client.
type Client struct {
	ID                int
	Name              string
	Email             string
	PlanID            int
	PlanName          string
	RequestsPerMinute int
	IsActive          bool
}

// GenerateAPIKey generates a secure random API key.
func GenerateAPIKey() (string, error) {

	randomBytes := make([]byte, 32)

	_, err := rand.Read(randomBytes)
	if err != nil {
		return "", fmt.Errorf("failed to generate API key: %w", err)
	}

	apiKey := "ak_live_" + hex.EncodeToString(randomBytes)

	return apiKey, nil
}

// HashAPIKey generates SHA-256 hash of an API key.
func HashAPIKey(apiKey string) string {

	hash := sha256.Sum256([]byte(apiKey))

	return hex.EncodeToString(hash[:])
}

// CreateClient registers a new API client.
func CreateClient(
	ctx context.Context,
	db *pgxpool.Pool,
	name string,
	email string,
	planID int,
) (*Client, string, error) {

	// Generate API key.
	apiKey, err := GenerateAPIKey()
	if err != nil {
		return nil, "", err
	}

	// Hash API key before storing.
	keyHash := HashAPIKey(apiKey)

	// Begin transaction.
	tx, err := db.Begin(ctx)
	if err != nil {
		return nil, "", fmt.Errorf("failed to begin transaction: %w", err)
	}

	defer tx.Rollback(ctx)

	client := &Client{}

	// Insert client.
	err = tx.QueryRow(ctx, `
		INSERT INTO clients (name, email, plan_id)
		VALUES ($1, $2, $3)
		RETURNING id
	`, name, email, planID).Scan(&client.ID)

	if err != nil {
		return nil, "", fmt.Errorf("failed to create client: %w", err)
	}

	// Insert hashed API key.
	keyPrefix := apiKey[:16]

	_, err = tx.Exec(ctx, `
		INSERT INTO api_keys
		(client_id, key_hash, key_prefix)
		VALUES ($1, $2, $3)
	`, client.ID, keyHash, keyPrefix)

	if err != nil {
		return nil, "", fmt.Errorf("failed to store API key: %w", err)
	}

	// Commit transaction.
	if err := tx.Commit(ctx); err != nil {
		return nil, "", fmt.Errorf("failed to commit transaction: %w", err)
	}

	client.Name = name
	client.Email = email
	client.PlanID = planID

	return client, apiKey, nil
}

// GetClientByAPIKey validates an API key
// and retrieves the associated client details.
func GetClientByAPIKey(
	ctx context.Context,
	db *pgxpool.Pool,
	apiKey string,
) (*Client, error) {

	keyHash := HashAPIKey(apiKey)

	client := &Client{}

	err := db.QueryRow(ctx, `
		SELECT
			c.id,
			c.name,
			c.email,
			p.id,
			p.name,
			p.requests_per_minute
		FROM api_keys ak
		JOIN clients c ON ak.client_id = c.id
		JOIN plans p ON c.plan_id = p.id
		WHERE ak.key_hash = $1
		AND ak.is_active = TRUE
		AND c.is_active = TRUE
	`, keyHash).Scan(
		&client.ID,
		&client.Name,
		&client.Email,
		&client.PlanID,
		&client.PlanName,
		&client.RequestsPerMinute,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("invalid or inactive API key")
		}

		return nil, fmt.Errorf("failed to retrieve client: %w", err)
	}

	// Update API key last used timestamp.
	_, err = db.Exec(ctx, `
		UPDATE api_keys
		SET last_used_at = CURRENT_TIMESTAMP
		WHERE key_hash = $1
	`, keyHash)

	if err != nil {
		return nil, fmt.Errorf("failed to update API key usage: %w", err)
	}

	return client, nil
}

// RotateAPIKey generates and stores a new API key for an existing client.
// RotateAPIKey generates and stores a new API key for an active client.
func RotateAPIKey(
	ctx context.Context,
	db *pgxpool.Pool,
	clientID int,
) (string, error) {

	apiKey, err := GenerateAPIKey()
	if err != nil {
		return "", err
	}

	keyHash := HashAPIKey(apiKey)
	keyPrefix := apiKey[:16]

	tx, err := db.Begin(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Verify that the client exists and is active.
	var existingID int

	err = tx.QueryRow(ctx, `
		SELECT id
		FROM clients
		WHERE id = $1 AND is_active = TRUE
		FOR UPDATE
	`, clientID).Scan(&existingID)

	if err != nil {
		if err == pgx.ErrNoRows {
			return "", fmt.Errorf("client not found")
		}
		return "", fmt.Errorf("failed to verify client: %w", err)
	}

	// Deactivate previous API keys.
	_, err = tx.Exec(ctx, `
		UPDATE api_keys
		SET is_active = FALSE
		WHERE client_id = $1
	`, clientID)

	if err != nil {
		return "", fmt.Errorf("failed to deactivate old keys: %w", err)
	}

	// Insert the new API key.
	_, err = tx.Exec(ctx, `
		INSERT INTO api_keys (client_id, key_hash, key_prefix)
		VALUES ($1, $2, $3)
	`, clientID, keyHash, keyPrefix)

	if err != nil {
		return "", fmt.Errorf("failed to insert new API key: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return "", fmt.Errorf("failed to commit transaction: %w", err)
	}

	return apiKey, nil
}

// ListClients retrieves all registered API clients.
func ListClients(ctx context.Context, db *pgxpool.Pool) ([]Client, error) {

	rows, err := db.Query(ctx, `
    SELECT
        c.id,
        c.name,
        c.email,
        p.id,
        p.name,
        p.requests_per_minute,
        c.is_active
    FROM clients c
    JOIN plans p ON c.plan_id = p.id
    ORDER BY c.id
`)
	if err != nil {
		return nil, fmt.Errorf("failed to list clients: %w", err)
	}
	defer rows.Close()

	var clients []Client

	for rows.Next() {
		var client Client

		err := rows.Scan(
			&client.ID,
			&client.Name,
			&client.Email,
			&client.PlanID,
			&client.PlanName,
			&client.RequestsPerMinute,
			&client.IsActive,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to scan client: %w", err)
		}

		clients = append(clients, client)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read clients: %w", err)
	}

	return clients, nil
}

// GetClientByID retrieves a single API client using its ID.
func GetClientByID(
	ctx context.Context,
	db *pgxpool.Pool,
	clientID int,
) (*Client, error) {

	client := &Client{}

	err := db.QueryRow(ctx, `
		SELECT
			c.id,
			c.name,
			c.email,
			p.id,
			p.name,
			p.requests_per_minute
		FROM clients c
		JOIN plans p ON c.plan_id = p.id
		WHERE c.id = $1
		AND c.is_active = TRUE
	`, clientID).Scan(
		&client.ID,
		&client.Name,
		&client.Email,
		&client.PlanID,
		&client.PlanName,
		&client.RequestsPerMinute,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("client not found")
		}

		return nil, fmt.Errorf("failed to retrieve client: %w", err)
	}

	return client, nil
}

// UpdateClient updates an existing API client's details.
func UpdateClient(
	ctx context.Context,
	db *pgxpool.Pool,
	clientID int,
	name string,
	email string,
	planID int,
) (*Client, error) {

	client := &Client{}

	err := db.QueryRow(ctx, `
		UPDATE clients
		SET name = $1,
		    email = $2,
		    plan_id = $3
		WHERE id = $4
		  AND is_active = TRUE
		RETURNING id, name, email, plan_id
	`, name, email, planID, clientID).Scan(
		&client.ID,
		&client.Name,
		&client.Email,
		&client.PlanID,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("client not found")
		}

		return nil, fmt.Errorf("failed to update client: %w", err)
	}

	// Retrieve updated plan details.
	err = db.QueryRow(ctx, `
		SELECT name, requests_per_minute
		FROM plans
		WHERE id = $1
	`, client.PlanID).Scan(
		&client.PlanName,
		&client.RequestsPerMinute,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to retrieve updated plan: %w", err)
	}

	return client, nil
}

// DeleteClient deactivates an existing API client.
// DeleteClient deactivates an existing API client and its API keys.
func DeleteClient(
	ctx context.Context,
	db *pgxpool.Pool,
	clientID int,
) error {

	// Begin transaction.
	tx, err := db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Verify that the client exists and is active.
	var existingID int

	err = tx.QueryRow(ctx, `
		SELECT id
		FROM clients
		WHERE id = $1 AND is_active = TRUE
		FOR UPDATE
	`, clientID).Scan(&existingID)

	if err != nil {
		if err == pgx.ErrNoRows {
			return fmt.Errorf("client not found")
		}

		return fmt.Errorf("failed to verify client: %w", err)
	}

	// Deactivate the client.
	_, err = tx.Exec(ctx, `
		UPDATE clients
		SET is_active = FALSE
		WHERE id = $1
	`, clientID)

	if err != nil {
		return fmt.Errorf("failed to deactivate client: %w", err)
	}

	// Deactivate all API keys belonging to this client.
	_, err = tx.Exec(ctx, `
		UPDATE api_keys
		SET is_active = FALSE
		WHERE client_id = $1
	`, clientID)

	if err != nil {
		return fmt.Errorf("failed to deactivate client API keys: %w", err)
	}

	// Commit transaction.
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}
