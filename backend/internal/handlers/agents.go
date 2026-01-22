package handlers

import (
	"database/sql"
	"log"
	"net/http"

	"loanledger/internal/middleware"
)

type AssignableAgent struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func GetAssignableAgents(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, role, err := middleware.GetUserIDFromDB(r, db)
		if err != nil {
			log.Printf("GetAssignableAgents error: failed to get user from context: %v", err)
			middleware.WriteError(w, http.StatusUnauthorized, "Invalid user")
			return
		}

		var query string
		var args []interface{}

		// Role-based visibility for assignable agents
		if role == "agent" {
			// Agent can only assign to themselves
			query = `SELECT id, name FROM users WHERE id = ? AND role = 'agent' AND active = 1`
			args = []interface{}{userID}
		} else if role == "manager" {
			// Manager can assign to agents under them
			query = `SELECT id, name FROM users WHERE manager_id = ? AND role = 'agent' AND active = 1 ORDER BY name`
			args = []interface{}{userID}
		} else {
			// Owner can assign to any agent
			query = `SELECT id, name FROM users WHERE role = 'agent' AND active = 1 ORDER BY name`
			args = []interface{}{}
		}

		rows, err := db.Query(query, args...)
		if err != nil {
			log.Printf("GetAssignableAgents error: database query failed: %v", err)
			middleware.WriteError(w, http.StatusInternalServerError, "Database error")
			return
		}
		defer rows.Close()

		var agents []AssignableAgent
		for rows.Next() {
			var agent AssignableAgent
			if err := rows.Scan(&agent.ID, &agent.Name); err != nil {
				log.Printf("GetAssignableAgents error: failed to scan row: %v", err)
				middleware.WriteError(w, http.StatusInternalServerError, "Database error")
				return
			}
			agents = append(agents, agent)
		}

		middleware.WriteJSON(w, http.StatusOK, agents)
	}
}
