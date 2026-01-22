package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"loanledger/internal/auth"
	"loanledger/internal/middleware"
	"loanledger/internal/models"
)

func GetUsers(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, role, err := middleware.GetUserIDFromDB(r, db)
		if err != nil {
			log.Printf("GetUsers error: failed to get user from context: %v", err)
			middleware.WriteError(w, http.StatusUnauthorized, "Invalid user")
			return
		}

		// Build query with role-based visibility
		query := `
			SELECT id, name, email, role, manager_id, active, created_at, updated_at
			FROM users
		`
		args := []interface{}{}
		whereClause := ""

		// Role-based visibility rules
		if role == "agent" {
			// Agents can only see themselves
			whereClause = " WHERE id = ?"
			args = append(args, userID)
		} else if role == "manager" {
			// Managers see themselves + their agents
			whereClause = ` WHERE id = ? OR manager_id = ?`
			args = append(args, userID, userID)
		}
		// Owner sees everything (no WHERE clause)

		// Apply search filter
		search := r.URL.Query().Get("q")
		if search != "" {
			if whereClause == "" {
				whereClause = " WHERE (name LIKE ? OR email LIKE ?)"
			} else {
				whereClause += " AND (name LIKE ? OR email LIKE ?)"
			}
			searchPattern := "%" + search + "%"
			args = append(args, searchPattern, searchPattern)
		}

		// Apply role filter
		roleFilter := r.URL.Query().Get("role")
		if roleFilter != "" {
			if whereClause == "" {
				whereClause = " WHERE role = ?"
			} else {
				whereClause += " AND role = ?"
			}
			args = append(args, roleFilter)
		}

		// Apply manager_id filter (only for Owner/Manager)
		managerIDFilter := r.URL.Query().Get("manager_id")
		if managerIDFilter != "" && (role == "owner" || role == "manager") {
			if whereClause == "" {
				whereClause = " WHERE manager_id = ?"
			} else {
				whereClause += " AND manager_id = ?"
			}
			args = append(args, managerIDFilter)
		}

		query += whereClause + " ORDER BY created_at DESC"

		rows, err := db.Query(query, args...)
		if err != nil {
			log.Printf("GetUsers error: database query failed: %v", err)
			middleware.WriteError(w, http.StatusInternalServerError, "Database error")
			return
		}
		defer rows.Close()

		var users []models.User
		for rows.Next() {
			var u models.User
			var active int
			var managerID sql.NullString
			var createdAtStr, updatedAtStr string
			if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Role, &managerID, &active, &createdAtStr, &updatedAtStr); err != nil {
				log.Printf("GetUsers error: failed to scan row: %v", err)
				middleware.WriteError(w, http.StatusInternalServerError, "Database error")
				return
			}
			u.Active = active == 1
			if managerID.Valid {
				u.ManagerID = &managerID.String
			}
			u.CreatedAt, _ = time.Parse(time.RFC3339, createdAtStr)
			u.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAtStr)
			users = append(users, u)
		}

		middleware.WriteJSON(w, http.StatusOK, users)
	}
}

func GetUser(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		id := vars["id"]

		userID, role, err := middleware.GetUserIDFromDB(r, db)
		if err != nil {
			log.Printf("GetUser error: failed to get user from context: %v", err)
			middleware.WriteError(w, http.StatusUnauthorized, "Invalid user")
			return
		}

		// Role-based visibility
		if role == "agent" && id != userID {
			middleware.WriteError(w, http.StatusForbidden, "Agents can only view themselves")
			return
		}

		var u models.User
		var active int
		var managerID sql.NullString
		var createdAtStr, updatedAtStr string

		err = db.QueryRow(`
			SELECT id, name, email, role, manager_id, active, created_at, updated_at
			FROM users WHERE id = ?
		`, id).Scan(&u.ID, &u.Name, &u.Email, &u.Role, &managerID, &active, &createdAtStr, &updatedAtStr)

		if err == sql.ErrNoRows {
			middleware.WriteError(w, http.StatusNotFound, "User not found")
			return
		}
		if err != nil {
			log.Printf("GetUser error: database query failed: %v", err)
			middleware.WriteError(w, http.StatusInternalServerError, "Database error")
			return
		}

		// Additional check for managers: can only view agents under them
		if role == "manager" && u.Role == "agent" {
			if !managerID.Valid || managerID.String != userID {
				middleware.WriteError(w, http.StatusForbidden, "Can only view agents assigned to you")
				return
			}
		}

		u.Active = active == 1
		if managerID.Valid {
			u.ManagerID = &managerID.String
		}
		u.CreatedAt, _ = time.Parse(time.RFC3339, createdAtStr)
		u.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAtStr)

		middleware.WriteJSON(w, http.StatusOK, u)
	}
}

func CreateUser(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, role, err := middleware.GetUserIDFromDB(r, db)
		if err != nil {
			log.Printf("CreateUser error: failed to get user from context: %v", err)
			middleware.WriteError(w, http.StatusUnauthorized, "Invalid user")
			return
		}

		var req struct {
			Name      string  `json:"name"`
			Email     string  `json:"email"`
			Password  string  `json:"password"`
			Role      string  `json:"role"`
			ManagerID *string `json:"manager_id,omitempty"`
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			middleware.WriteError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		// Validate role
		if req.Role != "owner" && req.Role != "manager" && req.Role != "agent" {
			middleware.WriteError(w, http.StatusBadRequest, "Invalid role")
			return
		}

		// Role-based creation permissions
		if role == "agent" {
			middleware.WriteError(w, http.StatusForbidden, "Agents cannot create users")
			return
		}

		if role == "manager" {
			// Managers can only create agents
			if req.Role != "agent" {
				middleware.WriteError(w, http.StatusForbidden, "Managers can only create agents")
				return
			}
			// Manager must assign agent to themselves
			if req.ManagerID == nil || *req.ManagerID != userID {
				middleware.WriteError(w, http.StatusForbidden, "Managers can only assign agents to themselves")
				return
			}
		}

		// Owner can create anyone, but validate manager_id rules
		if req.Role == "agent" && req.ManagerID == nil {
			middleware.WriteError(w, http.StatusBadRequest, "Agent must have a manager")
			return
		}

		// Validate manager_id: cannot assign manager_id to Owner
		if req.Role == "owner" && req.ManagerID != nil {
			middleware.WriteError(w, http.StatusBadRequest, "Owner cannot have a manager")
			return
		}

		// Validate that manager_id points to a Manager or Owner
		if req.ManagerID != nil {
			var managerRole string
			err = db.QueryRow("SELECT role FROM users WHERE id = ? AND active = 1", *req.ManagerID).Scan(&managerRole)
			if err == sql.ErrNoRows {
				middleware.WriteError(w, http.StatusBadRequest, "Invalid manager ID")
				return
			}
			if managerRole == "agent" {
				middleware.WriteError(w, http.StatusBadRequest, "Cannot assign an Agent to an Agent")
				return
			}
		}

		// Check if email exists
		var exists int
		if err := db.QueryRow("SELECT COUNT(*) FROM users WHERE email = ?", req.Email).Scan(&exists); err != nil {
			middleware.WriteError(w, http.StatusInternalServerError, "Database error")
			return
		}
		if exists > 0 {
			middleware.WriteError(w, http.StatusConflict, "Email already exists")
			return
		}

		passwordHash, err := auth.HashPassword(req.Password)
		if err != nil {
			middleware.WriteError(w, http.StatusInternalServerError, "Failed to hash password")
			return
		}

		id := uuid.New().String()
		now := time.Now().Format(time.RFC3339)

		_, err = db.Exec(`
			INSERT INTO users (id, name, email, password_hash, role, manager_id, active, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, 1, ?, ?)
		`, id, req.Name, req.Email, passwordHash, req.Role, req.ManagerID, now, now)

		if err != nil {
			middleware.WriteError(w, http.StatusInternalServerError, "Failed to create user")
			return
		}

		var u models.User
		var active int
		var managerID sql.NullString
		var createdAtStr, updatedAtStr string
		err = db.QueryRow(`
			SELECT id, name, email, role, manager_id, active, created_at, updated_at
			FROM users WHERE id = ?
		`, id).Scan(&u.ID, &u.Name, &u.Email, &u.Role, &managerID, &active, &createdAtStr, &updatedAtStr)

		if err != nil {
			log.Printf("CreateUser error: failed to fetch created user: %v", err)
			middleware.WriteError(w, http.StatusInternalServerError, "Failed to fetch created user")
			return
		}

		u.Active = active == 1
		if managerID.Valid {
			u.ManagerID = &managerID.String
		}
		u.CreatedAt, _ = time.Parse(time.RFC3339, createdAtStr)
		u.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAtStr)

		middleware.WriteJSON(w, http.StatusCreated, u)
	}
}

func UpdateUser(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		id := vars["id"]

		userID, role, err := middleware.GetUserIDFromDB(r, db)
		if err != nil {
			log.Printf("UpdateUser error: failed to get user from context: %v", err)
			middleware.WriteError(w, http.StatusUnauthorized, "Invalid user")
			return
		}

		// Check if target user exists and get their current role
		var targetRole string
		var targetManagerID sql.NullString
		err = db.QueryRow("SELECT role, manager_id FROM users WHERE id = ?", id).Scan(&targetRole, &targetManagerID)
		if err == sql.ErrNoRows {
			middleware.WriteError(w, http.StatusNotFound, "User not found")
			return
		}
		if err != nil {
			log.Printf("UpdateUser error: failed to fetch target user: %v", err)
			middleware.WriteError(w, http.StatusInternalServerError, "Database error")
			return
		}

		// Role-based update permissions
		if role == "agent" {
			// Agents can only update themselves (and not role/manager_id)
			if id != userID {
				middleware.WriteError(w, http.StatusForbidden, "Agents can only update themselves")
				return
			}
		} else if role == "manager" {
			// Managers can only update agents under them
			if targetRole != "agent" {
				middleware.WriteError(w, http.StatusForbidden, "Managers can only update agents")
				return
			}
			if !targetManagerID.Valid || targetManagerID.String != userID {
				middleware.WriteError(w, http.StatusForbidden, "Can only update agents assigned to you")
				return
			}
		}

		var req struct {
			Name      *string `json:"name,omitempty"`
			Email     *string `json:"email,omitempty"`
			Password  *string `json:"password,omitempty"`
			Role      *string `json:"role,omitempty"`
			ManagerID *string `json:"manager_id,omitempty"`
			Active    *bool   `json:"active,omitempty"`
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			middleware.WriteError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		// Prevent role changes by non-owners
		if req.Role != nil && role != "owner" {
			middleware.WriteError(w, http.StatusForbidden, "Only owner can change roles")
			return
		}

		// Prevent promoting to owner/manager by managers
		if role == "manager" && req.Role != nil && (*req.Role == "owner" || *req.Role == "manager") {
			middleware.WriteError(w, http.StatusForbidden, "Managers cannot promote users to manager/owner")
			return
		}

		// Validate manager_id rules
		if req.ManagerID != nil {
			if req.Role != nil && *req.Role == "owner" {
				middleware.WriteError(w, http.StatusBadRequest, "Owner cannot have a manager")
				return
			}
			// Validate manager exists and is not an agent
			var managerRole string
			err = db.QueryRow("SELECT role FROM users WHERE id = ? AND active = 1", *req.ManagerID).Scan(&managerRole)
			if err == sql.ErrNoRows {
				middleware.WriteError(w, http.StatusBadRequest, "Invalid manager ID")
				return
			}
			if managerRole == "agent" {
				middleware.WriteError(w, http.StatusBadRequest, "Cannot assign an Agent to an Agent")
				return
			}
		}

		// Build update query dynamically
		updates := []string{"updated_at = ?"}
		args := []interface{}{time.Now().Format(time.RFC3339)}

		if req.Name != nil {
			updates = append(updates, "name = ?")
			args = append(args, *req.Name)
		}
		if req.Email != nil {
			updates = append(updates, "email = ?")
			args = append(args, *req.Email)
		}
		if req.Password != nil && *req.Password != "" {
			hash, err := auth.HashPassword(*req.Password)
			if err != nil {
				middleware.WriteError(w, http.StatusInternalServerError, "Failed to hash password")
				return
			}
			updates = append(updates, "password_hash = ?")
			args = append(args, hash)
		}
		if req.Role != nil {
			updates = append(updates, "role = ?")
			args = append(args, *req.Role)
		}
		if req.ManagerID != nil {
			updates = append(updates, "manager_id = ?")
			args = append(args, *req.ManagerID)
		}
		if req.Active != nil {
			activeInt := 0
			if *req.Active {
				activeInt = 1
			}
			updates = append(updates, "active = ?")
			args = append(args, activeInt)
		}

		args = append(args, id)

		query := "UPDATE users SET " + joinStrings(updates, ", ") + " WHERE id = ?"
		_, err = db.Exec(query, args...)
		if err != nil {
			middleware.WriteError(w, http.StatusInternalServerError, "Failed to update user")
			return
		}

		var u models.User
		var active int
		var managerID sql.NullString
		var createdAtStr, updatedAtStr string
		err = db.QueryRow(`
			SELECT id, name, email, role, manager_id, active, created_at, updated_at
			FROM users WHERE id = ?
		`, id).Scan(&u.ID, &u.Name, &u.Email, &u.Role, &managerID, &active, &createdAtStr, &updatedAtStr)

		if err != nil {
			log.Printf("UpdateUser error: failed to fetch updated user: %v", err)
			middleware.WriteError(w, http.StatusInternalServerError, "Failed to fetch updated user")
			return
		}

		u.Active = active == 1
		if managerID.Valid {
			u.ManagerID = &managerID.String
		}
		u.CreatedAt, _ = time.Parse(time.RFC3339, createdAtStr)
		u.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAtStr)

		middleware.WriteJSON(w, http.StatusOK, u)
	}
}

func ActivateUser(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		id := vars["id"]

		userID, role, err := middleware.GetUserIDFromDB(r, db)
		if err != nil {
			middleware.WriteError(w, http.StatusUnauthorized, "Invalid user")
			return
		}

		// Check target user
		var targetRole string
		var targetManagerID sql.NullString
		err = db.QueryRow("SELECT role, manager_id FROM users WHERE id = ?", id).Scan(&targetRole, &targetManagerID)
		if err == sql.ErrNoRows {
			middleware.WriteError(w, http.StatusNotFound, "User not found")
			return
		}

		// Role-based permissions
		if role == "agent" {
			middleware.WriteError(w, http.StatusForbidden, "Agents cannot activate users")
			return
		}
		if role == "manager" && (targetRole != "agent" || !targetManagerID.Valid || targetManagerID.String != userID) {
			middleware.WriteError(w, http.StatusForbidden, "Can only activate agents assigned to you")
			return
		}

		_, err = db.Exec("UPDATE users SET active = 1, updated_at = ? WHERE id = ?", time.Now().Format(time.RFC3339), id)
		if err != nil {
			log.Printf("ActivateUser error: failed to update: %v", err)
			middleware.WriteError(w, http.StatusInternalServerError, "Failed to activate user")
			return
		}

		middleware.WriteJSON(w, http.StatusOK, map[string]string{"status": "activated"})
	}
}

func DeactivateUser(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		id := vars["id"]

		userID, role, err := middleware.GetUserIDFromDB(r, db)
		if err != nil {
			middleware.WriteError(w, http.StatusUnauthorized, "Invalid user")
			return
		}

		// Check target user
		var targetRole string
		var targetManagerID sql.NullString
		err = db.QueryRow("SELECT role, manager_id FROM users WHERE id = ?", id).Scan(&targetRole, &targetManagerID)
		if err == sql.ErrNoRows {
			middleware.WriteError(w, http.StatusNotFound, "User not found")
			return
		}

		// Prevent deactivating self
		if id == userID {
			middleware.WriteError(w, http.StatusBadRequest, "Cannot deactivate yourself")
			return
		}

		// Role-based permissions
		if role == "agent" {
			middleware.WriteError(w, http.StatusForbidden, "Agents cannot deactivate users")
			return
		}
		if role == "manager" && (targetRole != "agent" || !targetManagerID.Valid || targetManagerID.String != userID) {
			middleware.WriteError(w, http.StatusForbidden, "Can only deactivate agents assigned to you")
			return
		}

		// Prevent deactivating last owner
		if targetRole == "owner" {
			var ownerCount int
			db.QueryRow("SELECT COUNT(*) FROM users WHERE role = 'owner' AND active = 1").Scan(&ownerCount)
			if ownerCount <= 1 {
				middleware.WriteError(w, http.StatusBadRequest, "Cannot deactivate the last owner")
				return
			}
		}

		_, err = db.Exec("UPDATE users SET active = 0, updated_at = ? WHERE id = ?", time.Now().Format(time.RFC3339), id)
		if err != nil {
			log.Printf("DeactivateUser error: failed to update: %v", err)
			middleware.WriteError(w, http.StatusInternalServerError, "Failed to deactivate user")
			return
		}

		middleware.WriteJSON(w, http.StatusOK, map[string]string{"status": "deactivated"})
	}
}

func joinStrings(strs []string, sep string) string {
	if len(strs) == 0 {
		return ""
	}
	result := strs[0]
	for i := 1; i < len(strs); i++ {
		result += sep + strs[i]
	}
	return result
}
