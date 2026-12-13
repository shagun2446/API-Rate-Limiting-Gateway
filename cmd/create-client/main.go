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

	// Connect to PostgreSQL

	db, err := store.ConnectPostgresFromEnv(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	fmt.Println("PostgreSQL connected!")

	// Create a test client with Free plan (plan ID = 1)
	client, apiKey, err := store.CreateClient(
		ctx,
		db,
		"Test Client",
		"test-client@example.com",
		1,
	)

	if err != nil {
		log.Fatal("Client creation failed:", err)
	}

	fmt.Println("\nClient created successfully!")
	fmt.Println("Client ID:", client.ID)
	fmt.Println("Client Name:", client.Name)
	fmt.Println("Client Email:", client.Email)
	fmt.Println("API Key:", apiKey)

	fmt.Println("\nIMPORTANT: Save your API key securely!")
}
