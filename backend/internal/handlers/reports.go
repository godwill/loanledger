package handlers

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"loanledger/internal/middleware"
)

func GetClientStatement(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		clientID := vars["clientId"]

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

		// Get client info
		var clientName string
		db.QueryRow("SELECT full_name FROM clients WHERE id = ?", clientID).Scan(&clientName)

		// Get all loans for client
		rows, err := db.Query(`
			SELECT id, principal_amount, interest_type, interest_value, start_date,
			       term_count, term_unit, status
			FROM loans WHERE client_id = ? ORDER BY start_date DESC
		`, clientID)
		if err != nil {
			middleware.WriteError(w, http.StatusInternalServerError, "Database error")
			return
		}
		defer rows.Close()

		type LoanSummary struct {
			ID            string    `json:"id"`
			Principal     float64   `json:"principal"`
			TotalDue      float64   `json:"total_due"`
			Balance       float64   `json:"balance"`
			StartDate     time.Time `json:"start_date"`
			Status        string    `json:"status"`
		}

		var loans []LoanSummary
		for rows.Next() {
			var l LoanSummary
			var interestType string
			var interestValue, principalAmount float64
			var startDateStr string

			rows.Scan(&l.ID, &principalAmount, &interestType, &interestValue, &startDateStr, nil, nil, &l.Status)

			startDate, _ := time.Parse(time.RFC3339, startDateStr)
			l.StartDate = startDate
			l.Principal = principalAmount

			if interestType == "flat" {
				l.TotalDue = principalAmount + interestValue
			} else {
				l.TotalDue = principalAmount * (1 + interestValue/100)
			}

			var totalPaid sql.NullFloat64
			db.QueryRow("SELECT COALESCE(SUM(amount), 0) FROM payments WHERE loan_id = ?", l.ID).Scan(&totalPaid)
			if totalPaid.Valid {
				l.Balance = l.TotalDue - totalPaid.Float64
			} else {
				l.Balance = l.TotalDue
			}

			loans = append(loans, l)
		}

		statement := map[string]interface{}{
			"client_id":   clientID,
			"client_name": clientName,
			"generated_at": time.Now().Format(time.RFC3339),
			"loans":       loans,
		}

		middleware.WriteJSON(w, http.StatusOK, statement)
	}
}

func GetLoanStatement(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		loanID := vars["loanId"]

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

		// Get loan details
		var loan struct {
			ID              string    `json:"id"`
			ClientID        string    `json:"client_id"`
			ClientName      string    `json:"client_name"`
			PrincipalAmount float64   `json:"principal_amount"`
			InterestType    string    `json:"interest_type"`
			InterestValue   float64   `json:"interest_value"`
			TotalDue        float64   `json:"total_due"`
			Balance         float64   `json:"balance"`
			StartDate       time.Time `json:"start_date"`
			Status          string    `json:"status"`
		}

		var startDateStr string
		err = db.QueryRow(`
			SELECT l.id, l.client_id, l.principal_amount, l.interest_type, l.interest_value,
			       l.start_date, l.status, c.full_name
			FROM loans l
			JOIN clients c ON l.client_id = c.id
			WHERE l.id = ?
		`, loanID).Scan(&loan.ID, &loan.ClientID, &loan.PrincipalAmount, &loan.InterestType,
			&loan.InterestValue, &startDateStr, &loan.Status, &loan.ClientName)

		startDate, _ := time.Parse(time.RFC3339, startDateStr)
		loan.StartDate = startDate

		if loan.InterestType == "flat" {
			loan.TotalDue = loan.PrincipalAmount + loan.InterestValue
		} else {
			loan.TotalDue = loan.PrincipalAmount * (1 + loan.InterestValue/100)
		}

		var totalPaid sql.NullFloat64
		db.QueryRow("SELECT COALESCE(SUM(amount), 0) FROM payments WHERE loan_id = ?", loanID).Scan(&totalPaid)
		if totalPaid.Valid {
			loan.Balance = loan.TotalDue - totalPaid.Float64
		} else {
			loan.Balance = loan.TotalDue
		}

		// Get payment history
		rows, err := db.Query(`
			SELECT id, paid_at, amount, method, reference, notes
			FROM payments WHERE loan_id = ? ORDER BY paid_at DESC
		`, loanID)
		if err != nil {
			middleware.WriteError(w, http.StatusInternalServerError, "Database error")
			return
		}
		defer rows.Close()

		type Payment struct {
			ID        string    `json:"id"`
			PaidAt    time.Time `json:"paid_at"`
			Amount    float64   `json:"amount"`
			Method    string    `json:"method"`
			Reference *string   `json:"reference,omitempty"`
			Notes     *string   `json:"notes,omitempty"`
		}

		var payments []Payment
		for rows.Next() {
			var p Payment
			var paidAtStr string
			var reference, notes sql.NullString

			rows.Scan(&p.ID, &paidAtStr, &p.Amount, &p.Method, &reference, &notes)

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

		statement := map[string]interface{}{
			"loan":     loan,
			"payments": payments,
			"generated_at": time.Now().Format(time.RFC3339),
		}

		middleware.WriteJSON(w, http.StatusOK, statement)
	}
}

func GetOverdueLoans(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, role, err := middleware.GetUserIDFromDB(r, db)
		if err != nil {
			middleware.WriteError(w, http.StatusUnauthorized, "Invalid user")
			return
		}

		query := `
			SELECT l.id, l.client_id, c.full_name, l.principal_amount, l.interest_type,
			       l.interest_value, l.start_date, l.status,
			       CASE 
			           WHEN l.interest_type = 'flat' THEN l.principal_amount + l.interest_value
			           ELSE l.principal_amount * (1 + l.interest_value / 100)
			       END - COALESCE((
			           SELECT SUM(amount) FROM payments WHERE loan_id = l.id
			       ), 0) as balance
			FROM loans l
			JOIN clients c ON l.client_id = c.id
		`
		args := []interface{}{}

		// Apply visibility rules
		if role == "agent" {
			query += " WHERE c.assigned_agent_id = ? AND l.status = 'overdue'"
			args = append(args, userID)
		} else if role == "manager" {
			query += ` WHERE c.assigned_agent_id IN (
				SELECT id FROM users WHERE manager_id = ?
			) AND l.status = 'overdue'`
			args = append(args, userID)
		} else {
			query += " WHERE l.status = 'overdue'"
		}

		query += " ORDER BY balance DESC"

		rows, err := db.Query(query, args...)
		if err != nil {
			middleware.WriteError(w, http.StatusInternalServerError, "Database error")
			return
		}
		defer rows.Close()

		type OverdueLoan struct {
			ID            string    `json:"id"`
			ClientID      string    `json:"client_id"`
			ClientName    string    `json:"client_name"`
			Balance       float64   `json:"balance"`
			StartDate     time.Time `json:"start_date"`
		}

		var loans []OverdueLoan
		for rows.Next() {
			var l OverdueLoan
			var startDateStr string
			rows.Scan(&l.ID, &l.ClientID, &l.ClientName, nil, nil, nil, &startDateStr, nil, &l.Balance)
			startDate, _ := time.Parse(time.RFC3339, startDateStr)
			l.StartDate = startDate
			loans = append(loans, l)
		}

		middleware.WriteJSON(w, http.StatusOK, loans)
	}
}

func GetCollectionsReport(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, role, err := middleware.GetUserIDFromDB(r, db)
		if err != nil {
			middleware.WriteError(w, http.StatusUnauthorized, "Invalid user")
			return
		}

		startDate := r.URL.Query().Get("start_date")
		endDate := r.URL.Query().Get("end_date")

		if startDate == "" {
			startDate = time.Now().AddDate(0, 0, -30).Format(time.RFC3339)
		}
		if endDate == "" {
			endDate = time.Now().Format(time.RFC3339)
		}

		query := `
			SELECT p.id, p.paid_at, p.amount, p.method, l.id as loan_id, c.full_name as client_name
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

		if role == "owner" {
			query += " WHERE p.paid_at >= ? AND p.paid_at <= ?"
		} else {
			query += " AND p.paid_at >= ? AND p.paid_at <= ?"
		}
		args = append(args, startDate, endDate)

		query += " ORDER BY p.paid_at DESC"

		rows, err := db.Query(query, args...)
		if err != nil {
			middleware.WriteError(w, http.StatusInternalServerError, "Database error")
			return
		}
		defer rows.Close()

		type Collection struct {
			ID        string    `json:"id"`
			PaidAt    time.Time `json:"paid_at"`
			Amount    float64   `json:"amount"`
			Method    string    `json:"method"`
			LoanID    string    `json:"loan_id"`
			ClientName string   `json:"client_name"`
		}

		var collections []Collection
		var totalAmount float64

		for rows.Next() {
			var c Collection
			var paidAtStr string
			rows.Scan(&c.ID, &paidAtStr, &c.Amount, &c.Method, &c.LoanID, &c.ClientName)
			paidAt, _ := time.Parse(time.RFC3339, paidAtStr)
			c.PaidAt = paidAt
			collections = append(collections, c)
			totalAmount += c.Amount
		}

		report := map[string]interface{}{
			"start_date": startDate,
			"end_date":   endDate,
			"total_amount": totalAmount,
			"collections": collections,
		}

		middleware.WriteJSON(w, http.StatusOK, report)
	}
}
