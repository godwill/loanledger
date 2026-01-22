package database

import (
	"database/sql"
	"fmt"
	"log"

	"loanledger/internal/auth"
)

func SeedDemoUsers(db *sql.DB) error {
	// Check if users already exist
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count); err != nil {
		return fmt.Errorf("failed to check existing users: %w", err)
	}
	if count > 0 {
		// Users already exist, skip seeding
		log.Printf("Demo users already exist (%d users), skipping seed", count)
		return nil
	}

	log.Println("Seeding demo users...")

	// Create demo users
	users := []struct {
		id        string
		name      string
		email     string
		password  string
		role      string
		managerID *string
	}{
		{
			id:       "owner-001",
			name:     "Demo Owner",
			email:    "owner@loanledger.local",
			password: "owner123",
			role:     "owner",
		},
		{
			id:       "manager-001",
			name:     "Demo Manager",
			email:    "manager@loanledger.local",
			password: "manager123",
			role:     "manager",
		},
		{
			id:        "agent-001",
			name:      "Demo Agent",
			email:     "agent@loanledger.local",
			password:  "agent123",
			role:      "agent",
			managerID: stringPtr("manager-001"),
		},
	}

	for _, u := range users {
		hash, err := auth.HashPassword(u.password)
		if err != nil {
			return fmt.Errorf("failed to hash password for %s: %w", u.email, err)
		}

		query := `INSERT INTO users (id, name, email, password_hash, role, manager_id, active) 
		          VALUES (?, ?, ?, ?, ?, ?, 1)`
		_, err = db.Exec(query, u.id, u.name, u.email, hash, u.role, u.managerID)
		if err != nil {
			return fmt.Errorf("failed to insert user %s: %w", u.email, err)
		}
		log.Printf("Created demo user: %s (%s)", u.email, u.role)
	}

	log.Println("Demo users seeded successfully")
	return nil
}

func stringPtr(s string) *string {
	return &s
}
