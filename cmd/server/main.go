package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"catraca/internal/database"
)

func main() {
	seedFlag := flag.Bool("seed", false, "Run database migrations and seed only, then exit")
	flag.Parse()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://catraca:catracapassword@localhost:5432/catraca?sslmode=disable"
	}

	db, err := database.Connect(dbURL)
	if err != nil {
		log.Fatalf("Database connection error: %v", err)
	}
	defer db.Close()

	if err := database.Migrate(db); err != nil {
		log.Fatalf("Migration error: %v", err)
	}

	if *seedFlag {
		if err := database.Seed(db); err != nil {
			log.Fatalf("Seed error: %v", err)
		}
		log.Println("Seed completed successfully.")
		return
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"status":"ok"}`)
	})

	log.Printf("Catraca server starting on port %s...", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
