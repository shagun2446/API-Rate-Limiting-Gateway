package store

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

func TestGenerateAPIKey(t *testing.T) {
	key1, err := GenerateAPIKey()
	if err != nil {
		t.Fatalf("failed to generate API key: %v", err)
	}

	key2, err := GenerateAPIKey()
	if err != nil {
		t.Fatalf("failed to generate second API key: %v", err)
	}

	if !strings.HasPrefix(key1, "ak_live_") {
		t.Error("API key does not have the expected prefix")
	}

	if len(key1) != 72 {
		t.Errorf("expected key length 72, got %d", len(key1))
	}

	if key1 == key2 {
		t.Error("generated API keys should be unique")
	}
}

func TestHashAPIKey(t *testing.T) {
	key := "ak_live_test123"

	hash1 := HashAPIKey(key)
	hash2 := HashAPIKey(key)

	if hash1 != hash2 {
		t.Error("same API key should produce the same hash")
	}

	if len(hash1) != 64 {
		t.Errorf("expected SHA-256 hash length 64, got %d", len(hash1))
	}

	if hash1 == key {
		t.Error("hash should not equal original API key")
	}
}

func TestClientDatabaseOperations(t *testing.T) {
	connectionString := os.Getenv("DATABASE_URL")

	if connectionString == "" {
		t.Skip("DATABASE_URL is not set; skipping database integration test")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)
	defer cancel()

	db, err := ConnectPostgres(ctx, connectionString)
	if err != nil {
		t.Fatalf("failed to connect to PostgreSQL: %v", err)
	}
	defer db.Close()

	email := fmt.Sprintf(
		"store-test-%d@example.com",
		time.Now().UnixNano(),
	)

	var clientID int

	// Create a temporary client.
	client, originalKey, err := CreateClient(
		ctx,
		db,
		"Store Test Client",
		email,
		1,
	)
	if err != nil {
		t.Fatalf("CreateClient failed: %v", err)
	}

	clientID = client.ID

	// Clean up only this test client.
	defer func() {
		_, _ = db.Exec(ctx,
			"DELETE FROM api_keys WHERE client_id = $1",
			clientID,
		)

		_, _ = db.Exec(ctx,
			"DELETE FROM clients WHERE id = $1",
			clientID,
		)
	}()

	if originalKey == "" {
		t.Fatal("expected a generated API key")
	}

	// Retrieve client using the original API key.
	foundClient, err := GetClientByAPIKey(ctx, db, originalKey)
	if err != nil {
		t.Fatalf("GetClientByAPIKey failed: %v", err)
	}

	if foundClient.ID != clientID {
		t.Errorf("expected client ID %d, got %d",
			clientID, foundClient.ID)
	}

	// Test invalid API key.
	_, err = GetClientByAPIKey(ctx, db, "invalid-api-key")
	if err == nil {
		t.Error("expected invalid API key to be rejected")
	}

	// Retrieve client by ID.
	foundClient, err = GetClientByID(ctx, db, clientID)
	if err != nil {
		t.Fatalf("GetClientByID failed: %v", err)
	}

	if foundClient.Name != "Store Test Client" {
		t.Errorf("unexpected client name: %s", foundClient.Name)
	}

	// Test client listing.
	clients, err := ListClients(ctx, db)
	if err != nil {
		t.Fatalf("ListClients failed: %v", err)
	}

	found := false
	for _, c := range clients {
		if c.ID == clientID {
			found = true
			break
		}
	}

	if !found {
		t.Error("created client was not found in client list")
	}

	// Update client.
	updatedClient, err := UpdateClient(
		ctx,
		db,
		clientID,
		"Updated Store Client",
		email,
		2,
	)
	if err != nil {
		t.Fatalf("UpdateClient failed: %v", err)
	}

	if updatedClient.Name != "Updated Store Client" {
		t.Errorf("unexpected updated name: %s", updatedClient.Name)
	}

	if updatedClient.PlanID != 2 {
		t.Errorf("expected plan ID 2, got %d", updatedClient.PlanID)
	}

	// Rotate API key.
	newKey, err := RotateAPIKey(ctx, db, clientID)
	if err != nil {
		t.Fatalf("RotateAPIKey failed: %v", err)
	}

	if newKey == originalKey {
		t.Error("rotated API key should be different")
	}

	// Old key must no longer work.
	_, err = GetClientByAPIKey(ctx, db, originalKey)
	if err == nil {
		t.Error("old API key should be rejected after rotation")
	}

	// New key must work.
	_, err = GetClientByAPIKey(ctx, db, newKey)
	if err != nil {
		t.Fatalf("new API key should work: %v", err)
	}

	// Deactivate client.
	err = DeleteClient(ctx, db, clientID)
	if err != nil {
		t.Fatalf("DeleteClient failed: %v", err)
	}

	// Inactive client should not be retrievable.
	_, err = GetClientByID(ctx, db, clientID)
	if err == nil {
		t.Error("expected inactive client to be unavailable")
	}

	// API key should no longer work.
	_, err = GetClientByAPIKey(ctx, db, newKey)
	if err == nil {
		t.Error("API key should be rejected after client deactivation")
	}

	// Repeated deletion should return an error.
	err = DeleteClient(ctx, db, clientID)
	if err == nil {
		t.Error("expected error when deleting an already inactive client")
	}
}
