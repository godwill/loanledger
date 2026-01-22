package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"loanledger/internal/middleware"
	"loanledger/internal/models"
)

func GetPayments(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, role, err := middleware.GetUserIDFromDB(r, db)
		if err != nil {
			middleware.WriteError(w, http.StatusUnauthorized, "Invalid user")
			return
		}

		loanID := r.URL.Query().Get("loan_id")

		query := `
			SELECT p.id, p.loan_id, p.paid_at, p.amount, p.method, p.reference, p.notes, p.created_at
			FROM payments p
			JOIN loans l ON p.loan_id = l.id
			JOIN clients c ON l.client_id = c.id
		`
		args := []interface{}{}

		// Apply visibility rules
		if role == "agent" {
			query += " WHERE c.assigned_agent_id = ?"
			args = append(args, userID)
		} else if role == "manager" {
			query += ` WHERE c.assigned_agent_id IN (
				SELECT id FROM users WHERE manager_id = ?
			)`
			args = append(args, userID)
		}

		if loanID != "" {
			if role == "owner" {
				query += " WHERE p.loan_id = ?"
			} else {
				query += " AND p.loan_id = ?"
			}
			args = append(args, loanID)
		}

		query += " ORDER BY p.paid_at DESC"

		rows, err := db.Query(query, args...)
		if err != nil {
			middleware.WriteError(w, http.StatusInternalServerError, "Database error")
			return
		}
		defer rows.Close()

		var payments []models.Payment
		for rows.Next() {
			var p models.Payment
			var reference, notes sql.NullString
			var paidAtStr string
			if err := rows.Scan(&p.ID, &p.LoanID, &paidAtStr, &p.Amount, &p.Method,
				&reference, &notes, &p.CreatedAt); err != nil {
				middleware.WriteError(w, http.StatusInternalServerError, "Database error")
				return
			}

			paidAt, _ := time.Parse(time.RFC3339, paidAtStr)
			p.PaidAt = paidAt

			if reference.Valid {
				p.Reference = &reference.String
			}
			if notes.Valid {
				p.Notes = &notes.String
			}

			payments = append(payments, p)
		}

		middleware.WriteJSON(w, http.StatusOK, payments)
	}
}

func GetPayment(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		paymentID := vars["id"]

		userID, role, err := middleware.GetUserIDFromDB(r, db)
		if err != nil {
			middleware.WriteError(w, http.StatusUnauthorized, "Invalid user")
			return
		}

		var p models.Payment
		var reference, notes sql.NullString
		var paidAtStr string
		var assignedAgentID string

		err = db.QueryRow(`
			SELECT p.id, p.loan_id, p.paid_at, p.amount, p.method, p.reference, p.notes, p.created_at, c.assigned_agent_id
			FROM payments p
			JOIN loans l ON p.loan_id = l.id
			JOIN clients c ON l.client_id = c.id
			WHERE p.id = ?
		`, paymentID).Scan(&p.ID, &p.LoanID, &paidAtStr, &p.Amount, &p.Method,
			&reference, &notes, &p.CreatedAt, &assignedAgentID)

		if err == sql.ErrNoRows {
			middleware.WriteError(w, http.StatusNotFound, "Payment not found")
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

		paidAt, _ := time.Parse(time.RFC3339, paidAtStr)
		p.PaidAt = paidAt

		if reference.Valid {
			p.Reference = &reference.String
		}
		if notes.Valid {
			p.Notes = &notes.String
		}

		middleware.WriteJSON(w, http.StatusOK, p)
	}
}

func CreatePayment(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, role, err := middleware.GetUserIDFromDB(r, db)
		if err != nil {
			middleware.WriteError(w, http.StatusUnauthorized, "Invalid user")
			return
		}

		var req struct {
			LoanID    string  `json:"loan_id"`
			PaidAt    string  `json:"paid_at"`
			Amount    float64 `json:"amount"`
			Method    string  `json:"method"`
			Reference *string `json:"reference,omitempty"`
			Notes     *string `json:"notes,omitempty"`
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			middleware.WriteError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		// Validate method
		if req.Method != "cash" && req.Method != "eft" && req.Method != "mobile" && req.Method != "other" {
			middleware.WriteError(w, http.StatusBadRequest, "Invalid payment method")
			return
		}

		// Check loan exists and visibility
		var assignedAgentID string
		err = db.QueryRow(`
			SELECT c.assigned_agent_id FROM loans l
			JOIN clients c ON l.client_id = c.id
			WHERE l.id = ?
		`, req.LoanID).Scan(&assignedAgentID)

		if err == sql.ErrNoRows {
			middleware.WriteError(w, http.StatusBadRequest, "Loan not found")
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

		paidAt, err := time.Parse(time.RFC3339, req.PaidAt)
		if err != nil {
			middleware.WriteError(w, http.StatusBadRequest, "Invalid paid_at format")
			return
		}

		id := uuid.New().String()
		now := time.Now().Format(time.RFC3339)

		_, err = db.Exec(`
			INSERT INTO payments (id, loan_id, paid_at, amount, method, reference, notes, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		`, id, req.LoanID, req.PaidAt, req.Amount, req.Method, req.Reference, req.Notes, now)

		if err != nil {
			middleware.WriteError(w, http.StatusInternalServerError, "Failed to create payment")
			return
		}

		// Update loan status if balance is now zero
		var totalPaid sql.NullFloat64
		var interestType string
		var principalAmount, interestValue float64
		err = db.QueryRow(`
			SELECT principal_amount, interest_type, interest_value FROM loans WHERE id = ?
		`, req.LoanID).Scan(&principalAmount, &interestType, &interestValue)

		var calculatedTotalDue float64
		if interestType == "flat" {
			calculatedTotalDue = principalAmount + interestValue
		} else {
			calculatedTotalDue = principalAmount * (1 + interestValue/100)
		}

		err = db.QueryRow("SELECT COALESCE(SUM(amount), 0) FROM payments WHERE loan_id = ?", req.LoanID).Scan(&totalPaid)
		if err == nil && totalPaid.Valid {
			if calculatedTotalDue-totalPaid.Float64 <= 0.01 {
				db.Exec("UPDATE loans SET status = 'settled', updated_at = ? WHERE id = ?",
					time.Now().Format(time.RFC3339), req.LoanID)
			}
		}

		var p models.Payment
		var reference, notes sql.NullString
		var paidAtStr string
		db.QueryRow(`
			SELECT id, loan_id, paid_at, amount, method, reference, notes, created_at
			FROM payments WHERE id = ?
		`, id).Scan(&p.ID, &p.LoanID, &paidAtStr, &p.Amount, &p.Method,
			&reference, &notes, &p.CreatedAt)

		paidAt, _ = time.Parse(time.RFC3339, paidAtStr)
		p.PaidAt = paidAt

		if reference.Valid {
			p.Reference = &reference.String
		}
		if notes.Valid {
			p.Notes = &notes.String
		}

		middleware.WriteJSON(w, http.StatusCreated, p)
	}
}
