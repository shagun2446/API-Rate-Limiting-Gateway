package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/yourusername/api-rate-limiting-gateway/internal/store"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Connect to PostgreSQL.

	db, err := store.ConnectPostgresFromEnv(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	fmt.Println("PostgreSQL connected!")

	// Generate a replacement key for existing client ID 2.
	apiKey, err := store.RotateAPIKey(ctx, db, 2)
	if err != nil {
		log.Fatal("API key rotation failed:", err)
	}

	fmt.Println("\nAPI key rotated successfully!")
	fmt.Println("Client ID: 2")
	fmt.Println("New API Key:", apiKey)

	fmt.Println("\nSave this key securely. It will not be displayed again.")
}
