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

func GetLoans(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, role, err := middleware.GetUserIDFromDB(r, db)
		if err != nil {
			middleware.WriteError(w, http.StatusUnauthorized, "Invalid user")
			return
		}

		status := r.URL.Query().Get("status")
		clientID := r.URL.Query().Get("client_id")

		query := `
			SELECT l.id, l.client_id, l.principal_amount, l.interest_type, l.interest_value,
			       l.start_date, l.term_count, l.term_unit, l.repayment_frequency, l.status,
			       l.notes, l.created_at, l.updated_at, c.assigned_agent_id
			FROM loans l
			JOIN clients c ON l.client_id = c.id
		`
		args := []interface{}{}

		// Apply visibility rules
		whereClause := ""
		if role == "agent" {
			whereClause = " WHERE c.assigned_agent_id = ?"
			args = append(args, userID)
		} else if role == "manager" {
			whereClause = ` WHERE c.assigned_agent_id IN (
				SELECT id FROM users WHERE manager_id = ?
			)`
			args = append(args, userID)
		}

		if status != "" {
			if whereClause == "" {
				whereClause = " WHERE l.status = ?"
			} else {
				whereClause += " AND l.status = ?"
			}
			args = append(args, status)
		}

		if clientID != "" {
			if whereClause == "" {
				whereClause = " WHERE l.client_id = ?"
			} else {
				whereClause += " AND l.client_id = ?"
			}
			args = append(args, clientID)
		}

		query += whereClause + " ORDER BY l.created_at DESC"

		rows, err := db.Query(query, args...)
		if err != nil {
			log.Printf("GetLoans error: database query failed: %v", err)
			middleware.WriteError(w, http.StatusInternalServerError, "Database error")
			return
		}
		defer rows.Close()

		var loans []models.Loan
		for rows.Next() {
			var l models.Loan
			var notes sql.NullString
			var startDateStr string
			if err := rows.Scan(&l.ID, &l.ClientID, &l.PrincipalAmount, &l.InterestType,
				&l.InterestValue, &startDateStr, &l.TermCount, &l.TermUnit,
				&l.RepaymentFrequency, &l.Status, &notes, &l.CreatedAt, &l.UpdatedAt, nil); err != nil {
				middleware.WriteError(w, http.StatusInternalServerError, "Database error")
				return
			}

			startDate, _ := time.Parse(time.RFC3339, startDateStr)
			l.StartDate = startDate

			if notes.Valid {
				l.Notes = &notes.String
			}

			// Calculate derived fields
			calculateLoanFields(db, &l)

			loans = append(loans, l)
		}

		middleware.WriteJSON(w, http.StatusOK, loans)
	}
}

func GetLoan(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		loanID := vars["id"]

		userID, role, err := middleware.GetUserIDFromDB(r, db)
		if err != nil {
			middleware.WriteError(w, http.StatusUnauthorized, "Invalid user")
			return
		}

		var l models.Loan
		var notes sql.NullString
		var startDateStr string
		var assignedAgentID string

		err = db.QueryRow(`
			SELECT l.id, l.client_id, l.principal_amount, l.interest_type, l.interest_value,
			       l.start_date, l.term_count, l.term_unit, l.repayment_frequency, l.status,
			       l.notes, l.created_at, l.updated_at, c.assigned_agent_id
			FROM loans l
			JOIN clients c ON l.client_id = c.id
			WHERE l.id = ?
		`, loanID).Scan(&l.ID, &l.ClientID, &l.PrincipalAmount, &l.InterestType,
			&l.InterestValue, &startDateStr, &l.TermCount, &l.TermUnit,
			&l.RepaymentFrequency, &l.Status, &notes, &l.CreatedAt, &l.UpdatedAt, &assignedAgentID)

		if err == sql.ErrNoRows {
			middleware.WriteError(w, http.StatusNotFound, "Loan not found")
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

		startDate, _ := time.Parse(time.RFC3339, startDateStr)
		l.StartDate = startDate

		if notes.Valid {
			l.Notes = &notes.String
		}

		// Calculate derived fields
		calculateLoanFields(db, &l)

		middleware.WriteJSON(w, http.StatusOK, l)
	}
}

func CreateLoan(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, role, err := middleware.GetUserIDFromDB(r, db)
		if err != nil {
			middleware.WriteError(w, http.StatusUnauthorized, "Invalid user")
			return
		}

		var req struct {
			ClientID           string  `json:"client_id"`
			PrincipalAmount    float64 `json:"principal_amount"`
			InterestType       string  `json:"interest_type"`
			InterestValue      float64 `json:"interest_value"`
			StartDate          string  `json:"start_date"`
			TermCount          int     `json:"term_count"`
			TermUnit           string  `json:"term_unit"`
			RepaymentFrequency string  `json:"repayment_frequency"`
			Notes              *string `json:"notes,omitempty"`
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			middleware.WriteError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		// Validate client exists and check visibility
		var assignedAgentID string
		err = db.QueryRow("SELECT assigned_agent_id FROM clients WHERE id = ?", req.ClientID).Scan(&assignedAgentID)
		if err == sql.ErrNoRows {
			middleware.WriteError(w, http.StatusBadRequest, "Client not found")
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

		// Validate fields
		if req.InterestType != "flat" && req.InterestType != "percent" {
			middleware.WriteError(w, http.StatusBadRequest, "Invalid interest_type")
			return
		}
		if req.TermUnit != "weeks" && req.TermUnit != "months" {
			middleware.WriteError(w, http.StatusBadRequest, "Invalid term_unit")
			return
		}
		if req.RepaymentFrequency != "weekly" && req.RepaymentFrequency != "monthly" && req.RepaymentFrequency != "manual" {
			middleware.WriteError(w, http.StatusBadRequest, "Invalid repayment_frequency")
			return
		}

		startDate, err := time.Parse(time.RFC3339, req.StartDate)
		if err != nil {
			middleware.WriteError(w, http.StatusBadRequest, "Invalid start_date format")
			return
		}

		id := uuid.New().String()
		now := time.Now().Format(time.RFC3339)

		_, err = db.Exec(`
			INSERT INTO loans (id, client_id, principal_amount, interest_type, interest_value,
			                  start_date, term_count, term_unit, repayment_frequency, status, notes, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 'active', ?, ?, ?)
		`, id, req.ClientID, req.PrincipalAmount, req.InterestType, req.InterestValue,
			req.StartDate, req.TermCount, req.TermUnit, req.RepaymentFrequency, req.Notes, now, now)

		if err != nil {
			middleware.WriteError(w, http.StatusInternalServerError, "Failed to create loan")
			return
		}

		var l models.Loan
		var notes sql.NullString
		var startDateStr string
		db.QueryRow(`
			SELECT id, client_id, principal_amount, interest_type, interest_value,
			       start_date, term_count, term_unit, repayment_frequency, status,
			       notes, created_at, updated_at
			FROM loans WHERE id = ?
		`, id).Scan(&l.ID, &l.ClientID, &l.PrincipalAmount, &l.InterestType,
			&l.InterestValue, &startDateStr, &l.TermCount, &l.TermUnit,
			&l.RepaymentFrequency, &l.Status, &notes, &l.CreatedAt, &l.UpdatedAt)

		startDate, _ = time.Parse(time.RFC3339, startDateStr)
		l.StartDate = startDate

		if notes.Valid {
			l.Notes = &notes.String
		}

		calculateLoanFields(db, &l)

		middleware.WriteJSON(w, http.StatusCreated, l)
	}
}

func UpdateLoan(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		loanID := vars["id"]

		userID, role, err := middleware.GetUserIDFromDB(r, db)
		if err != nil {
			middleware.WriteError(w, http.StatusUnauthorized, "Invalid user")
			return
		}

		// Check visibility
		var assignedAgentID string
		err = db.QueryRow(`
			SELECT c.assigned_agent_id FROM loans l
			JOIN clients c ON l.client_id = c.id
			WHERE l.id = ?
		`, loanID).Scan(&assignedAgentID)

		if err == sql.ErrNoRows {
			middleware.WriteError(w, http.StatusNotFound, "Loan not found")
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
			Notes *string `json:"notes,omitempty"`
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			middleware.WriteError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		updates := []string{"updated_at = ?"}
		args := []interface{}{time.Now().Format(time.RFC3339)}

		if req.Notes != nil {
			updates = append(updates, "notes = ?")
			args = append(args, *req.Notes)
		}

		args = append(args, loanID)
		query := "UPDATE loans SET " + strings.Join(updates, ", ") + " WHERE id = ?"
		_, err = db.Exec(query, args...)
		if err != nil {
			middleware.WriteError(w, http.StatusInternalServerError, "Failed to update loan")
			return
		}

		var l models.Loan
		var notes sql.NullString
		var startDateStr string
		err = db.QueryRow(`
			SELECT id, client_id, principal_amount, interest_type, interest_value,
			       start_date, term_count, term_unit, repayment_frequency, status,
			       notes, created_at, updated_at
			FROM loans WHERE id = ?
		`, loanID).Scan(&l.ID, &l.ClientID, &l.PrincipalAmount, &l.InterestType,
			&l.InterestValue, &startDateStr, &l.TermCount, &l.TermUnit,
			&l.RepaymentFrequency, &l.Status, &notes, &l.CreatedAt, &l.UpdatedAt)

		startDate, _ := time.Parse(time.RFC3339, startDateStr)
		l.StartDate = startDate

		if notes.Valid {
			l.Notes = &notes.String
		}

		calculateLoanFields(db, &l)

		middleware.WriteJSON(w, http.StatusOK, l)
	}
}

func UpdateLoanStatus(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		loanID := vars["id"]

		role := middleware.GetUserRole(r)
		if role != "owner" && role != "manager" {
			middleware.WriteError(w, http.StatusForbidden, "Only owner and manager can update loan status")
			return
		}

		var req struct {
			Status string `json:"status"`
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			middleware.WriteError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		if req.Status != "active" && req.Status != "settled" && req.Status != "overdue" && req.Status != "written_off" {
			middleware.WriteError(w, http.StatusBadRequest, "Invalid status")
			return
		}

		_, err := db.Exec("UPDATE loans SET status = ?, updated_at = ? WHERE id = ?",
			req.Status, time.Now().Format(time.RFC3339), loanID)
		if err != nil {
			middleware.WriteError(w, http.StatusInternalServerError, "Failed to update loan status")
			return
		}

		var l models.Loan
		var notes sql.NullString
		var startDateStr string
		err = db.QueryRow(`
			SELECT id, client_id, principal_amount, interest_type, interest_value,
			       start_date, term_count, term_unit, repayment_frequency, status,
			       notes, created_at, updated_at
			FROM loans WHERE id = ?
		`, loanID).Scan(&l.ID, &l.ClientID, &l.PrincipalAmount, &l.InterestType,
			&l.InterestValue, &startDateStr, &l.TermCount, &l.TermUnit,
			&l.RepaymentFrequency, &l.Status, &notes, &l.CreatedAt, &l.UpdatedAt)

		startDate, _ := time.Parse(time.RFC3339, startDateStr)
		l.StartDate = startDate

		if notes.Valid {
			l.Notes = &notes.String
		}

		calculateLoanFields(db, &l)

		middleware.WriteJSON(w, http.StatusOK, l)
	}
}

func calculateLoanFields(db *sql.DB, loan *models.Loan) {
	// Calculate total_due based on interest_type
	if loan.InterestType == "flat" {
		loan.TotalDue = loan.PrincipalAmount + loan.InterestValue
	} else if loan.InterestType == "percent" {
		loan.TotalDue = loan.PrincipalAmount * (1 + loan.InterestValue/100)
	}

	// Calculate due_date
	var dueDate time.Time
	if loan.TermUnit == "weeks" {
		dueDate = loan.StartDate.AddDate(0, 0, loan.TermCount*7)
	} else if loan.TermUnit == "months" {
		dueDate = loan.StartDate.AddDate(0, loan.TermCount, 0)
	} else {
		dueDate = loan.StartDate
	}
	loan.DueDate = &dueDate

	// Calculate balance (total_due - sum of payments)
	var totalPaid sql.NullFloat64
	err := db.QueryRow("SELECT COALESCE(SUM(amount), 0) FROM payments WHERE loan_id = ?", loan.ID).Scan(&totalPaid)
	if err != nil {
		loan.Balance = loan.TotalDue
	} else {
		if totalPaid.Valid {
			loan.Balance = loan.TotalDue - totalPaid.Float64
		} else {
			loan.Balance = loan.TotalDue
		}
	}

	// Auto-update status to overdue if past due date and balance > 0
	if loan.Status == "active" && loan.DueDate != nil && time.Now().After(*loan.DueDate) && loan.Balance > 0.01 {
		loan.Status = "overdue"
		// Update in database
		db.Exec("UPDATE loans SET status = 'overdue', updated_at = ? WHERE id = ?",
			time.Now().Format(time.RFC3339), loan.ID)
	}
}
