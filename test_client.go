package main

import (
	"context"
	"fmt"
	"log"

	"github.com/yourusername/api-rate-limiting-gateway/internal/store"
)

func main() {

	ctx := context.Background()

	// Connect PostgreSQL
	db, err := store.ConnectPostgresFromEnv(ctx)

	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	fmt.Println("PostgreSQL connected!")

	// Register a new client
	client, apiKey, err := store.CreateClient(
		ctx,
		db,
		"Test Company",
		"testcompany@example.com",
		1,
	)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("\nClient registered successfully!")
	fmt.Println("Client ID:", client.ID)
	fmt.Println("Client Name:", client.Name)
	fmt.Println("API Key:", apiKey)

	// Validate API key
	validClient, err := store.GetClientByAPIKey(
		ctx,
		db,
		apiKey,
	)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("\nAPI Key validated successfully!")
	fmt.Println("Client:", validClient.Name)
	fmt.Println("Plan:", validClient.PlanName)
	fmt.Println("Requests per minute:", validClient.RequestsPerMinute)
}
