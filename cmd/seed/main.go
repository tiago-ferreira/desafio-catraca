package main

import (
	"log"
	"os"

	"catraca/internal/database"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://catraca:catracapassword@localhost:5432/catraca?sslmode=disable"
	}

	db, err := database.Connect(dbURL)
	if err != nil {
		log.Fatalf("Could not connect to database: %v", err)
	}
	defer db.Close()

	if err := database.Migrate(db); err != nil {
		log.Fatalf("Could not run migrations: %v", err)
	}

	if err := database.Seed(db); err != nil {
		log.Fatalf("Could not seed database: %v", err)
	}
}
