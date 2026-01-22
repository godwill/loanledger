package handlers

import (
	"database/sql"
	"net/http"
	"time"

	"loanledger/internal/models"
	"loanledger/internal/middleware"
)

func GetDashboard(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, role, err := middleware.GetUserIDFromDB(r, db)
		if err != nil {
			middleware.WriteError(w, http.StatusUnauthorized, "Invalid user")
			return
		}

		var stats models.DashboardStats

		// Build visibility filter
		var visibilityFilter string
		var args []interface{}

		if role == "agent" {
			visibilityFilter = `WHERE c.assigned_agent_id = ?`
			args = append(args, userID)
		} else if role == "manager" {
			visibilityFilter = `WHERE c.assigned_agent_id IN (
				SELECT id FROM users WHERE manager_id = ?
			)`
			args = append(args, userID)
		}

		// Active loans count
		query := `
			SELECT COUNT(*) FROM loans l
			JOIN clients c ON l.client_id = c.id
			` + visibilityFilter + `
			AND l.status = 'active'
		`
		if role == "owner" {
			query = `SELECT COUNT(*) FROM loans WHERE status = 'active'`
		}
		db.QueryRow(query, args...).Scan(&stats.ActiveLoansCount)

		// Total outstanding balance
		query = `
			SELECT COALESCE(SUM(
				CASE 
					WHEN l.interest_type = 'flat' THEN l.principal_amount + l.interest_value
					ELSE l.principal_amount * (1 + l.interest_value / 100)
				END - COALESCE((
					SELECT SUM(amount) FROM payments WHERE loan_id = l.id
				), 0)
			), 0) FROM loans l
			JOIN clients c ON l.client_id = c.id
			` + visibilityFilter + `
			AND l.status IN ('active', 'overdue')
		`
		if role == "owner" {
			query = `
				SELECT COALESCE(SUM(
					CASE 
						WHEN interest_type = 'flat' THEN principal_amount + interest_value
						ELSE principal_amount * (1 + interest_value / 100)
					END - COALESCE((
						SELECT SUM(amount) FROM payments WHERE loan_id = loans.id
					), 0)
				), 0) FROM loans WHERE status IN ('active', 'overdue')
			`
		}
		db.QueryRow(query, args...).Scan(&stats.TotalOutstanding)

		// Overdue loans count
		query = `
			SELECT COUNT(*) FROM loans l
			JOIN clients c ON l.client_id = c.id
			` + visibilityFilter + `
			AND l.status = 'overdue'
		`
		if role == "owner" {
			query = `SELECT COUNT(*) FROM loans WHERE status = 'overdue'`
		}
		db.QueryRow(query, args...).Scan(&stats.OverdueLoansCount)

		// Overdue amount
		query = `
			SELECT COALESCE(SUM(
				CASE 
					WHEN l.interest_type = 'flat' THEN l.principal_amount + l.interest_value
					ELSE l.principal_amount * (1 + l.interest_value / 100)
				END - COALESCE((
					SELECT SUM(amount) FROM payments WHERE loan_id = l.id
				), 0)
			), 0) FROM loans l
			JOIN clients c ON l.client_id = c.id
			` + visibilityFilter + `
			AND l.status = 'overdue'
		`
		if role == "owner" {
			query = `
				SELECT COALESCE(SUM(
					CASE 
						WHEN interest_type = 'flat' THEN principal_amount + interest_value
						ELSE principal_amount * (1 + interest_value / 100)
					END - COALESCE((
						SELECT SUM(amount) FROM payments WHERE loan_id = loans.id
					), 0)
				), 0) FROM loans WHERE status = 'overdue'
			`
		}
		db.QueryRow(query, args...).Scan(&stats.OverdueAmount)

		// Payments today
		today := time.Now().Format("2006-01-02")
		query = `
			SELECT COALESCE(SUM(p.amount), 0) FROM payments p
			JOIN loans l ON p.loan_id = l.id
			JOIN clients c ON l.client_id = c.id
			` + visibilityFilter + `
			AND DATE(p.paid_at) = ?
		`
		if role == "owner" {
			query = `SELECT COALESCE(SUM(amount), 0) FROM payments WHERE DATE(paid_at) = ?`
		}
		db.QueryRow(query, append(args, today)...).Scan(&stats.PaymentsToday)

		// Payments this period (last 30 days)
		thirtyDaysAgo := time.Now().AddDate(0, 0, -30).Format(time.RFC3339)
		query = `
			SELECT COALESCE(SUM(p.amount), 0) FROM payments p
			JOIN loans l ON p.loan_id = l.id
			JOIN clients c ON l.client_id = c.id
			` + visibilityFilter + `
			AND p.paid_at >= ?
		`
		if role == "owner" {
			query = `SELECT COALESCE(SUM(amount), 0) FROM payments WHERE paid_at >= ?`
		}
		db.QueryRow(query, append(args, thirtyDaysAgo)...).Scan(&stats.PaymentsThisPeriod)

		middleware.WriteJSON(w, http.StatusOK, stats)
	}
}
