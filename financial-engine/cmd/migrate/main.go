package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"financial-engine/internal/database"
	"financial-engine/internal/migrations"
)

func main() {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)
	defer cancel()

	pool, err := database.OpenPostgres(ctx)
	if err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}
	defer pool.Close()

	if err := migrations.Apply(ctx, pool); err != nil {
		log.Fatalf("Migration failed: %v", err)
	}

	fmt.Println("All database migrations completed successfully.")
}
