package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"loanledger/internal/database"
	"loanledger/internal/handlers"
	"loanledger/internal/middleware"

	"github.com/gorilla/mux"
)

func main() {
	// Initialize database
	db, err := database.InitDB("loanledger.db")
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Run migrations
	if err := database.RunMigrations(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Seed demo users if needed
	if err := database.SeedDemoUsers(db); err != nil {
		log.Printf("Warning: Failed to seed demo users: %v", err)
	} else {
		log.Println("Database initialized and demo users checked")
	}

	// Setup router
	r := mux.NewRouter()

	// CORS middleware for local development
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			// Allow specific origins for development
			origin := req.Header.Get("Origin")
			if origin == "http://localhost:3000" || origin == "http://localhost:3001" {
				w.Header().Set("Access-Control-Allow-Origin", origin)
			} else {
				// Fallback to allow all for other cases
				w.Header().Set("Access-Control-Allow-Origin", "*")
			}
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			
			// Handle preflight requests
			if req.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}
			next.ServeHTTP(w, req)
		})
	})

	// Handle OPTIONS for all routes
	r.Methods("OPTIONS").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin == "http://localhost:3000" || origin == "http://localhost:3001" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
		} else {
			w.Header().Set("Access-Control-Allow-Origin", "*")
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.WriteHeader(http.StatusOK)
	})

	// Public routes
	r.HandleFunc("/api/health", healthCheck).Methods("GET")
	r.HandleFunc("/api/login", handlers.Login(db)).Methods("POST")

	// Protected routes
	api := r.PathPrefix("/api").Subrouter()
	api.Use(middleware.AuthMiddleware)

	// Users (Owner and Manager can access, with role-based filtering)
	api.HandleFunc("/users", handlers.GetUsers(db)).Methods("GET")
	api.HandleFunc("/users", handlers.CreateUser(db)).Methods("POST")
	api.HandleFunc("/users/{id}", handlers.GetUser(db)).Methods("GET")
	api.HandleFunc("/users/{id}", handlers.UpdateUser(db)).Methods("PUT")
	api.HandleFunc("/users/{id}/activate", handlers.ActivateUser(db)).Methods("POST")
	api.HandleFunc("/users/{id}/deactivate", handlers.DeactivateUser(db)).Methods("POST")

	// Agents (for dropdowns)
	api.HandleFunc("/agents/assignable", handlers.GetAssignableAgents(db)).Methods("GET")

	// Clients
	api.HandleFunc("/clients", handlers.GetClients(db)).Methods("GET")
	api.HandleFunc("/clients", handlers.CreateClient(db)).Methods("POST")
	api.HandleFunc("/clients/{id}", handlers.GetClient(db)).Methods("GET")
	api.HandleFunc("/clients/{id}", handlers.UpdateClient(db)).Methods("PUT")

	// Loans
	api.HandleFunc("/loans", handlers.GetLoans(db)).Methods("GET")
	api.HandleFunc("/loans", handlers.CreateLoan(db)).Methods("POST")
	api.HandleFunc("/loans/{id}", handlers.GetLoan(db)).Methods("GET")
	api.HandleFunc("/loans/{id}", handlers.UpdateLoan(db)).Methods("PUT")
	api.HandleFunc("/loans/{id}/status", handlers.UpdateLoanStatus(db)).Methods("PUT")

	// Payments
	api.HandleFunc("/payments", handlers.GetPayments(db)).Methods("GET")
	api.HandleFunc("/payments", handlers.CreatePayment(db)).Methods("POST")
	api.HandleFunc("/payments/{id}", handlers.GetPayment(db)).Methods("GET")

	// Dashboard
	api.HandleFunc("/dashboard", handlers.GetDashboard(db)).Methods("GET")

	// Reports
	api.HandleFunc("/reports/client-statement/{clientId}", handlers.GetClientStatement(db)).Methods("GET")
	api.HandleFunc("/reports/loan-statement/{loanId}", handlers.GetLoanStatement(db)).Methods("GET")
	api.HandleFunc("/reports/overdue", handlers.GetOverdueLoans(db)).Methods("GET")
	api.HandleFunc("/reports/collections", handlers.GetCollectionsReport(db)).Methods("GET")

	// Email
	api.HandleFunc("/email/send-reminder", handlers.SendReminder(db)).Methods("POST")

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}

	log.Printf("Server starting on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}

func healthCheck(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
		"time":   time.Now().Format(time.RFC3339),
	})
}
