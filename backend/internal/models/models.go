package models

import "time"

type User struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	ManagerID *string   `json:"manager_id,omitempty"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Client struct {
	ID             string    `json:"id"`
	FullName       string    `json:"full_name"`
	NationalID     *string   `json:"national_id,omitempty"`
	Phone          *string   `json:"phone,omitempty"`
	Employer       *string   `json:"employer,omitempty"`
	Notes          *string   `json:"notes,omitempty"`
	AssignedAgentID string   `json:"assigned_agent_id"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type Loan struct {
	ID                 string    `json:"id"`
	ClientID           string    `json:"client_id"`
	PrincipalAmount    float64   `json:"principal_amount"`
	InterestType       string    `json:"interest_type"`
	InterestValue      float64   `json:"interest_value"`
	StartDate          time.Time `json:"start_date"`
	TermCount          int       `json:"term_count"`
	TermUnit           string    `json:"term_unit"`
	RepaymentFrequency string    `json:"repayment_frequency"`
	Status             string    `json:"status"`
	Notes              *string   `json:"notes,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
	// Derived fields
	DueDate   *time.Time `json:"due_date,omitempty"`
	TotalDue  float64    `json:"total_due"`
	Balance   float64    `json:"balance"`
}

type Payment struct {
	ID        string    `json:"id"`
	LoanID    string    `json:"loan_id"`
	PaidAt    time.Time `json:"paid_at"`
	Amount    float64   `json:"amount"`
	Method    string    `json:"method"`
	Reference *string   `json:"reference,omitempty"`
	Notes     *string   `json:"notes,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type DashboardStats struct {
	ActiveLoansCount    int     `json:"active_loans_count"`
	TotalOutstanding    float64 `json:"total_outstanding"`
	OverdueLoansCount   int     `json:"overdue_loans_count"`
	OverdueAmount       float64 `json:"overdue_amount"`
	PaymentsToday       float64 `json:"payments_today"`
	PaymentsThisPeriod  float64 `json:"payments_this_period"`
}
