package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/smtp"
	"os"

	"loanledger/internal/middleware"
)

func SendReminder(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			LoanID  string `json:"loan_id"`
			Email   string `json:"email"`
			Subject string `json:"subject,omitempty"`
			Message string `json:"message,omitempty"`
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			middleware.WriteError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		// Check loan exists and visibility
		userID, role, err := middleware.GetUserIDFromDB(r, db)
		if err != nil {
			middleware.WriteError(w, http.StatusUnauthorized, "Invalid user")
			return
		}

		var assignedAgentID string
		err = db.QueryRow(`
			SELECT c.assigned_agent_id FROM loans l
			JOIN clients c ON l.client_id = c.id
			WHERE l.id = ?
		`, req.LoanID).Scan(&assignedAgentID)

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
		var principalAmount, interestValue float64
		var interestType string
		var clientName string
		err = db.QueryRow(`
			SELECT l.principal_amount, l.interest_type, l.interest_value, c.full_name
			FROM loans l
			JOIN clients c ON l.client_id = c.id
			WHERE l.id = ?
		`, req.LoanID).Scan(&principalAmount, &interestType, &interestValue, &clientName)

		var totalDue float64
		if interestType == "flat" {
			totalDue = principalAmount + interestValue
		} else {
			totalDue = principalAmount * (1 + interestValue/100)
		}

		var totalPaid sql.NullFloat64
		db.QueryRow("SELECT COALESCE(SUM(amount), 0) FROM payments WHERE loan_id = ?", req.LoanID).Scan(&totalPaid)
		var balance float64
		if totalPaid.Valid {
			balance = totalDue - totalPaid.Float64
		} else {
			balance = totalDue
		}

		// Prepare email
		subject := req.Subject
		if subject == "" {
			subject = fmt.Sprintf("Loan Reminder - Outstanding Balance: %.2f", balance)
		}

		message := req.Message
		if message == "" {
			message = fmt.Sprintf(`
Dear %s,

This is a reminder regarding your loan.

Outstanding Balance: %.2f
Total Due: %.2f
Amount Paid: %.2f

Please contact us to arrange payment.

Thank you.
			`, clientName, balance, totalDue, totalPaid.Float64)
		}

		// Get SMTP config from environment or use defaults
		smtpHost := os.Getenv("SMTP_HOST")
		smtpPort := os.Getenv("SMTP_PORT")
		smtpUser := os.Getenv("SMTP_USER")
		smtpPassword := os.Getenv("SMTP_PASSWORD")
		smtpFrom := os.Getenv("SMTP_FROM")

		if smtpHost == "" {
			smtpHost = "localhost"
		}
		if smtpPort == "" {
			smtpPort = "587"
		}
		if smtpFrom == "" {
			smtpFrom = "noreply@loanledger.local"
		}

		// Send email
		if smtpUser != "" && smtpPassword != "" {
			auth := smtp.PlainAuth("", smtpUser, smtpPassword, smtpHost)
			to := []string{req.Email}
			msg := []byte(fmt.Sprintf("To: %s\r\nSubject: %s\r\n\r\n%s\r\n", req.Email, subject, message))
			err = smtp.SendMail(smtpHost+":"+smtpPort, auth, smtpFrom, to, msg)
			if err != nil {
				middleware.WriteError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to send email: %v", err))
				return
			}
		} else {
			// No SMTP configured, just log (for offline/local use)
			fmt.Printf("Email would be sent to %s:\nSubject: %s\n%s\n", req.Email, subject, message)
		}

		middleware.WriteJSON(w, http.StatusOK, map[string]string{
			"status":  "sent",
			"message": "Reminder sent successfully",
		})
	}
}
