package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"catraca/internal/database"
	"catraca/internal/handler"
	"catraca/internal/service"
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

	authService := service.NewAuthService(db)
	eventService := service.NewEventService(db)
	paymentGateway := service.NewPaymentGateway(db)
	ticketService := service.NewTicketService(db, paymentGateway)
	partnerService := service.NewPartnerService(db, eventService, paymentGateway)
	operationsService := service.NewOperationsService(db, eventService)

	organizerHandler := handler.NewOrganizerHandler(authService, eventService, operationsService)
	storefrontHandler := handler.NewStorefrontHandler(authService, eventService, ticketService)
	partnerHandler := handler.NewPartnerHandler(partnerService)

	mux := http.NewServeMux()

	// Health check
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"status":"ok"}`)
	})

	// Partner API routes
	mux.Handle("/api/partner/", partnerHandler)

	// Storefront routes
	mux.HandleFunc("/", storefrontHandler.HandleVitrine)
	mux.HandleFunc("/register", storefrontHandler.HandleRegister)
	mux.HandleFunc("/login", storefrontHandler.HandleLogin)
	mux.HandleFunc("/logout", storefrontHandler.HandleLogout)
	mux.HandleFunc("/my-tickets", storefrontHandler.HandleMyTickets)
	mux.HandleFunc("/events/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/buy") {
			storefrontHandler.HandleBuyTicket(w, r)
			return
		}
		http.NotFound(w, r)
	})

	// Organizer routes
	mux.HandleFunc("/organizer/login", organizerHandler.HandleLogin)
	mux.HandleFunc("/organizer/logout", organizerHandler.HandleLogout)
	mux.HandleFunc("/organizer/events/new", organizerHandler.HandleCreateEvent)
	mux.HandleFunc("/organizer/events", organizerHandler.HandleListEvents)
	mux.HandleFunc("/organizer/events/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/organizer/events/" {
			organizerHandler.HandleListEvents(w, r)
			return
		}
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		if len(parts) == 3 {
			organizerHandler.HandleManageEvent(w, r)
			return
		}
		if len(parts) == 4 {
			switch parts[3] {
			case "publish":
				organizerHandler.HandlePublishEvent(w, r)
				return
			case "edit":
				organizerHandler.HandleEditEvent(w, r)
				return
			case "checkin":
				organizerHandler.HandleCheckIn(w, r)
				return
			case "cancel":
				organizerHandler.HandleCancelEvent(w, r)
				return
			}
		}
		http.NotFound(w, r)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Catraca server starting on port %s...", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
