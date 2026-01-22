package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"loanledger/internal/models"
	"loanledger/internal/middleware"
)

func GetClients(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, role, err := middleware.GetUserIDFromDB(r, db)
		if err != nil {
			middleware.WriteError(w, http.StatusUnauthorized, "Invalid user")
			return
		}

		search := r.URL.Query().Get("q")
		agentIDFilter := r.URL.Query().Get("agent_id")

		query := `
			SELECT c.id, c.full_name, c.national_id, c.phone, c.employer, c.notes, 
			       c.assigned_agent_id, c.created_at, c.updated_at,
			       u.name as agent_name
			FROM clients c
			LEFT JOIN users u ON c.assigned_agent_id = u.id
		`
		args := []interface{}{}
		whereClause := ""

		// Apply role-based visibility rules
		if role == "agent" {
			whereClause = " WHERE c.assigned_agent_id = ?"
			args = append(args, userID)
		} else if role == "manager" {
			whereClause = ` WHERE c.assigned_agent_id IN (
				SELECT id FROM users WHERE manager_id = ?
			)`
			args = append(args, userID)
		}
		// Owner sees everything, no WHERE clause needed

		// Apply agent_id filter (must be within scope)
		if agentIDFilter != "" {
			// Validate agent is within scope
			if role == "agent" && agentIDFilter != userID {
				middleware.WriteError(w, http.StatusForbidden, "Cannot filter by agent outside your scope")
				return
			}
			if role == "manager" {
				var managerID sql.NullString
				err = db.QueryRow("SELECT manager_id FROM users WHERE id = ?", agentIDFilter).Scan(&managerID)
				if err != nil || !managerID.Valid || managerID.String != userID {
					middleware.WriteError(w, http.StatusForbidden, "Cannot filter by agent outside your scope")
					return
				}
			}

			if whereClause == "" {
				whereClause = " WHERE c.assigned_agent_id = ?"
			} else {
				whereClause += " AND c.assigned_agent_id = ?"
			}
			args = append(args, agentIDFilter)
		}

		// Apply search filter
		if search != "" {
			if whereClause == "" {
				whereClause = " WHERE "
			} else {
				whereClause += " AND "
			}
			whereClause += "(c.full_name LIKE ? OR c.phone LIKE ? OR c.national_id LIKE ?)"
			searchPattern := "%" + search + "%"
			args = append(args, searchPattern, searchPattern, searchPattern)
		}

		query += whereClause + " ORDER BY c.created_at DESC"

		rows, err := db.Query(query, args...)
		if err != nil {
			log.Printf("GetClients error: database query failed: %v", err)
			middleware.WriteError(w, http.StatusInternalServerError, "Database error")
			return
		}
		defer rows.Close()

		type ClientResponse struct {
			ID             string    `json:"id"`
			FullName       string    `json:"full_name"`
			NationalID     *string   `json:"national_id,omitempty"`
			Phone          *string   `json:"phone,omitempty"`
			Employer       *string   `json:"employer,omitempty"`
			Notes          *string   `json:"notes,omitempty"`
			AssignedAgentID string   `json:"assigned_agent_id"`
			AssignedAgentName *string `json:"assigned_agent_name,omitempty"`
			CreatedAt      time.Time `json:"created_at"`
			UpdatedAt      time.Time `json:"updated_at"`
		}

		var clients []ClientResponse
		for rows.Next() {
			var c ClientResponse
			var nationalID, phone, employer, notes, agentName sql.NullString
			var createdAtStr, updatedAtStr string
			if err := rows.Scan(&c.ID, &c.FullName, &nationalID, &phone, &employer, &notes,
				&c.AssignedAgentID, &createdAtStr, &updatedAtStr, &agentName); err != nil {
				log.Printf("GetClients error: failed to scan row: %v", err)
				middleware.WriteError(w, http.StatusInternalServerError, "Database error")
				return
			}
			if nationalID.Valid {
				c.NationalID = &nationalID.String
			}
			if phone.Valid {
				c.Phone = &phone.String
			}
			if employer.Valid {
				c.Employer = &employer.String
			}
			if notes.Valid {
				c.Notes = &notes.String
			}
			if agentName.Valid {
				c.AssignedAgentName = &agentName.String
			}
			c.CreatedAt, _ = time.Parse(time.RFC3339, createdAtStr)
			c.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAtStr)
			clients = append(clients, c)
		}

		middleware.WriteJSON(w, http.StatusOK, map[string]interface{}{
			"items": clients,
		})
	}
}

func GetClient(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		clientID := vars["id"]

		userID, role, err := middleware.GetUserIDFromDB(r, db)
		if err != nil {
			middleware.WriteError(w, http.StatusUnauthorized, "Invalid user")
			return
		}

		// Check visibility
		var assignedAgentID string
		err = db.QueryRow("SELECT assigned_agent_id FROM clients WHERE id = ?", clientID).Scan(&assignedAgentID)
		if err == sql.ErrNoRows {
			middleware.WriteError(w, http.StatusNotFound, "Client not found")
			return
		}
		if err != nil {
			middleware.WriteError(w, http.StatusInternalServerError, "Database error")
			return
		}

		// Enforce visibility
		if role == "agent" && assignedAgentID != userID {
			middleware.WriteError(w, http.StatusForbidden, "Access denied")
			return
		}
		if role == "manager" {
			var managerID sql.NullString
			err = db.QueryRow("SELECT manager_id FROM users WHERE id = ?", assignedAgentID).Scan(&managerID)
			if err != nil || !managerID.Valid || managerID.String != userID {
				middleware.WriteError(w, http.StatusForbidden, "Access denied")
				return
			}
		}

		var c models.Client
		var nationalID, phone, employer, notes sql.NullString
		var createdAtStr, updatedAtStr string
		err = db.QueryRow(`
			SELECT id, full_name, national_id, phone, employer, notes, assigned_agent_id, created_at, updated_at
			FROM clients WHERE id = ?
		`, clientID).Scan(&c.ID, &c.FullName, &nationalID, &phone, &employer, &notes,
			&c.AssignedAgentID, &createdAtStr, &updatedAtStr)

		if err == sql.ErrNoRows {
			middleware.WriteError(w, http.StatusNotFound, "Client not found")
			return
		}
		if err != nil {
			log.Printf("GetClient error: database query failed: %v", err)
			middleware.WriteError(w, http.StatusInternalServerError, "Database error")
			return
		}

		// Additional scope check for managers
		if role == "manager" {
			var managerID sql.NullString
			err = db.QueryRow("SELECT manager_id FROM users WHERE id = ?", c.AssignedAgentID).Scan(&managerID)
			if err != nil || !managerID.Valid || managerID.String != userID {
				middleware.WriteError(w, http.StatusForbidden, "Access denied")
				return
			}
		}

		if nationalID.Valid {
			c.NationalID = &nationalID.String
		}
		if phone.Valid {
			c.Phone = &phone.String
		}
		if employer.Valid {
			c.Employer = &employer.String
		}
		if notes.Valid {
			c.Notes = &notes.String
		}
		c.CreatedAt, _ = time.Parse(time.RFC3339, createdAtStr)
		c.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAtStr)

		middleware.WriteJSON(w, http.StatusOK, c)
	}
}

func CreateClient(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, role, err := middleware.GetUserIDFromDB(r, db)
		if err != nil {
			middleware.WriteError(w, http.StatusUnauthorized, "Invalid user")
			return
		}

		var req struct {
			FullName       string  `json:"full_name"`
			NationalID     *string `json:"national_id,omitempty"`
			Phone          *string `json:"phone,omitempty"`
			Employer       *string `json:"employer,omitempty"`
			Notes          *string `json:"notes,omitempty"`
			AssignedAgentID string `json:"assigned_agent_id"`
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			middleware.WriteError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		// Validate assigned_agent_id exists and is an agent
		var agentRole string
		var agentActive int
		err = db.QueryRow("SELECT role, active FROM users WHERE id = ?", req.AssignedAgentID).Scan(&agentRole, &agentActive)
		if err == sql.ErrNoRows {
			middleware.WriteError(w, http.StatusBadRequest, "Invalid agent ID")
			return
		}
		if err != nil {
			log.Printf("CreateClient error: failed to validate agent: %v", err)
			middleware.WriteError(w, http.StatusInternalServerError, "Database error")
			return
		}
		if agentRole != "agent" {
			middleware.WriteError(w, http.StatusBadRequest, "Assigned user must be an agent")
			return
		}
		if agentActive == 0 {
			middleware.WriteError(w, http.StatusBadRequest, "Cannot assign to inactive agent")
			return
		}

		// Enforce role-based assignment permissions
		if role == "agent" {
			// Agent can only assign to themselves
			if req.AssignedAgentID != userID {
				middleware.WriteError(w, http.StatusForbidden, "Agents can only assign clients to themselves")
				return
			}
		} else if role == "manager" {
			// Manager can only assign to agents under them
			var managerID sql.NullString
			err = db.QueryRow("SELECT manager_id FROM users WHERE id = ?", req.AssignedAgentID).Scan(&managerID)
			if err != nil {
				log.Printf("CreateClient error: failed to check agent manager: %v", err)
				middleware.WriteError(w, http.StatusInternalServerError, "Database error")
				return
			}
			if !managerID.Valid || managerID.String != userID {
				middleware.WriteError(w, http.StatusForbidden, "You can only assign clients to agents under you")
				return
			}
		}
		// Owner can assign to any agent (no additional check needed)

		id := uuid.New().String()
		now := time.Now().Format(time.RFC3339)

		_, err = db.Exec(`
			INSERT INTO clients (id, full_name, national_id, phone, employer, notes, assigned_agent_id, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, id, req.FullName, req.NationalID, req.Phone, req.Employer, req.Notes, req.AssignedAgentID, now, now)

		if err != nil {
			log.Printf("CreateClient error: failed to insert client: %v", err)
			middleware.WriteError(w, http.StatusInternalServerError, "Failed to create client")
			return
		}

		var c models.Client
		var nationalID, phone, employer, notes sql.NullString
		var createdAtStr, updatedAtStr string
		err = db.QueryRow(`
			SELECT id, full_name, national_id, phone, employer, notes, assigned_agent_id, created_at, updated_at
			FROM clients WHERE id = ?
		`, id).Scan(&c.ID, &c.FullName, &nationalID, &phone, &employer, &notes,
			&c.AssignedAgentID, &createdAtStr, &updatedAtStr)

		if err != nil {
			log.Printf("CreateClient error: failed to fetch created client: %v", err)
			middleware.WriteError(w, http.StatusInternalServerError, "Failed to fetch created client")
			return
		}

		if nationalID.Valid {
			c.NationalID = &nationalID.String
		}
		if phone.Valid {
			c.Phone = &phone.String
		}
		if employer.Valid {
			c.Employer = &employer.String
		}
		if notes.Valid {
			c.Notes = &notes.String
		}
		c.CreatedAt, _ = time.Parse(time.RFC3339, createdAtStr)
		c.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAtStr)

		middleware.WriteJSON(w, http.StatusCreated, c)
	}
}

func UpdateClient(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		clientID := vars["id"]

		userID, role, err := middleware.GetUserIDFromDB(r, db)
		if err != nil {
			middleware.WriteError(w, http.StatusUnauthorized, "Invalid user")
			return
		}

		// Check visibility
		var assignedAgentID string
		err = db.QueryRow("SELECT assigned_agent_id FROM clients WHERE id = ?", clientID).Scan(&assignedAgentID)
		if err == sql.ErrNoRows {
			middleware.WriteError(w, http.StatusNotFound, "Client not found")
			return
		}

		if role == "agent" && assignedAgentID != userID {
			middleware.WriteError(w, http.StatusForbidden, "Access denied")
			return
		}
		if role == "manager" {
			var managerID sql.NullString
			err = db.QueryRow("SELECT manager_id FROM users WHERE id = ?", assignedAgentID).Scan(&managerID)
			if err != nil || !managerID.Valid || managerID.String != userID {
				middleware.WriteError(w, http.StatusForbidden, "Access denied")
				return
			}
		}

		var req struct {
			FullName       *string `json:"full_name,omitempty"`
			NationalID     *string `json:"national_id,omitempty"`
			Phone          *string `json:"phone,omitempty"`
			Employer       *string `json:"employer,omitempty"`
			Notes          *string `json:"notes,omitempty"`
			AssignedAgentID *string `json:"assigned_agent_id,omitempty"`
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			middleware.WriteError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		updates := []string{"updated_at = ?"}
		args := []interface{}{time.Now().Format(time.RFC3339)}

		if req.FullName != nil {
			updates = append(updates, "full_name = ?")
			args = append(args, *req.FullName)
		}
		if req.NationalID != nil {
			updates = append(updates, "national_id = ?")
			args = append(args, *req.NationalID)
		}
		if req.Phone != nil {
			updates = append(updates, "phone = ?")
			args = append(args, *req.Phone)
		}
		if req.Employer != nil {
			updates = append(updates, "employer = ?")
			args = append(args, *req.Employer)
		}
		if req.Notes != nil {
			updates = append(updates, "notes = ?")
			args = append(args, *req.Notes)
		}
		if req.AssignedAgentID != nil {
			// Validate new agent exists and is active
			var agentRole string
			var agentActive int
			err = db.QueryRow("SELECT role, active FROM users WHERE id = ?", *req.AssignedAgentID).Scan(&agentRole, &agentActive)
			if err == sql.ErrNoRows {
				middleware.WriteError(w, http.StatusBadRequest, "Invalid agent ID")
				return
			}
			if err != nil {
				log.Printf("UpdateClient error: failed to validate agent: %v", err)
				middleware.WriteError(w, http.StatusInternalServerError, "Database error")
				return
			}
			if agentRole != "agent" {
				middleware.WriteError(w, http.StatusBadRequest, "Assigned user must be an agent")
				return
			}
			if agentActive == 0 {
				middleware.WriteError(w, http.StatusBadRequest, "Cannot assign to inactive agent")
				return
			}

			// Enforce role-based assignment permissions
			if role == "agent" {
				// Agent cannot reassign clients (they can only have clients assigned to them)
				if *req.AssignedAgentID != assignedAgentID {
					middleware.WriteError(w, http.StatusForbidden, "Agents cannot reassign clients")
					return
				}
			} else if role == "manager" {
				// Manager can only reassign to agents under them
				var managerID sql.NullString
				err = db.QueryRow("SELECT manager_id FROM users WHERE id = ?", *req.AssignedAgentID).Scan(&managerID)
				if err != nil {
					log.Printf("UpdateClient error: failed to check agent manager: %v", err)
					middleware.WriteError(w, http.StatusInternalServerError, "Database error")
					return
				}
				if !managerID.Valid || managerID.String != userID {
					middleware.WriteError(w, http.StatusForbidden, "You can only assign clients to agents under you")
					return
				}
			}
			// Owner can assign to any agent (no additional check needed)

			updates = append(updates, "assigned_agent_id = ?")
			args = append(args, *req.AssignedAgentID)
		}

		args = append(args, clientID)
		query := "UPDATE clients SET " + strings.Join(updates, ", ") + " WHERE id = ?"
		_, err = db.Exec(query, args...)
		if err != nil {
			middleware.WriteError(w, http.StatusInternalServerError, "Failed to update client")
			return
		}

		var c models.Client
		var nationalID, phone, employer, notes sql.NullString
		var createdAtStr, updatedAtStr string
		err = db.QueryRow(`
			SELECT id, full_name, national_id, phone, employer, notes, assigned_agent_id, created_at, updated_at
			FROM clients WHERE id = ?
		`, clientID).Scan(&c.ID, &c.FullName, &nationalID, &phone, &employer, &notes,
			&c.AssignedAgentID, &createdAtStr, &updatedAtStr)

		if err != nil {
			log.Printf("UpdateClient error: failed to fetch updated client: %v", err)
			middleware.WriteError(w, http.StatusInternalServerError, "Failed to fetch updated client")
			return
		}

		if nationalID.Valid {
			c.NationalID = &nationalID.String
		}
		if phone.Valid {
			c.Phone = &phone.String
		}
		if employer.Valid {
			c.Employer = &employer.String
		}
		if notes.Valid {
			c.Notes = &notes.String
		}
		c.CreatedAt, _ = time.Parse(time.RFC3339, createdAtStr)
		c.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAtStr)

		middleware.WriteJSON(w, http.StatusOK, c)
	}
}
