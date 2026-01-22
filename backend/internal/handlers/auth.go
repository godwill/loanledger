package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"loanledger/internal/auth"
	"loanledger/internal/middleware"
	"loanledger/internal/models"
)

func Login(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req models.LoginRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			log.Printf("Login error: failed to decode request body: %v", err)
			middleware.WriteError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		var user models.User
		var passwordHash string
		var active int
		var managerID sql.NullString
		var createdAtStr, updatedAtStr string

		err := db.QueryRow(`
			SELECT id, name, email, password_hash, role, manager_id, active, created_at, updated_at
			FROM users WHERE email = ?
		`, req.Email).Scan(
			&user.ID, &user.Name, &user.Email, &passwordHash,
			&user.Role, &managerID, &active,
			&createdAtStr, &updatedAtStr,
		)

		if err == sql.ErrNoRows {
			log.Printf("Login error: user not found for email: %s", req.Email)
			middleware.WriteError(w, http.StatusUnauthorized, "Invalid credentials")
			return
		}
		if err != nil {
			log.Printf("Login error: database query failed: %v", err)
			middleware.WriteError(w, http.StatusInternalServerError, "Database error")
			return
		}

		if managerID.Valid {
			user.ManagerID = &managerID.String
		}

		// Parse time strings
		user.CreatedAt, _ = time.Parse(time.RFC3339, createdAtStr)
		user.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAtStr)

		if active == 0 {
			middleware.WriteError(w, http.StatusUnauthorized, "Account is inactive")
			return
		}

		if !auth.CheckPassword(req.Password, passwordHash) {
			middleware.WriteError(w, http.StatusUnauthorized, "Invalid credentials")
			return
		}

		user.Active = active == 1

		token, err := auth.GenerateToken(user.ID, user.Role)
		if err != nil {
			log.Printf("Login error: failed to generate token for user %s: %v", user.ID, err)
			middleware.WriteError(w, http.StatusInternalServerError, "Failed to generate token")
			return
		}

		log.Printf("Login successful: user %s (%s)", user.Email, user.Role)

		middleware.WriteJSON(w, http.StatusOK, models.LoginResponse{
			Token: token,
			User:  user,
		})
	}
}
