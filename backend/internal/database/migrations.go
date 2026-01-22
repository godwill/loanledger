package database

import (
	"database/sql"
	"fmt"
)

func RunMigrations(db *sql.DB) error {
	migrations := []string{
		createUsersTable,
		createClientsTable,
		createLoansTable,
		createPaymentsTable,
	}

	for i, migration := range migrations {
		if _, err := db.Exec(migration); err != nil {
			return fmt.Errorf("migration %d failed: %w", i+1, err)
		}
	}

	return nil
}

const createUsersTable = `
CREATE TABLE IF NOT EXISTS users (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	email TEXT UNIQUE NOT NULL,
	password_hash TEXT NOT NULL,
	role TEXT NOT NULL CHECK(role IN ('owner', 'manager', 'agent')),
	manager_id TEXT,
	active INTEGER NOT NULL DEFAULT 1,
	created_at TEXT NOT NULL DEFAULT (datetime('now')),
	updated_at TEXT NOT NULL DEFAULT (datetime('now')),
	FOREIGN KEY (manager_id) REFERENCES users(id)
);

CREATE INDEX IF NOT EXISTS idx_users_role ON users(role);
CREATE INDEX IF NOT EXISTS idx_users_manager_id ON users(manager_id);
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
`

const createClientsTable = `
CREATE TABLE IF NOT EXISTS clients (
	id TEXT PRIMARY KEY,
	full_name TEXT NOT NULL,
	national_id TEXT,
	phone TEXT,
	employer TEXT,
	notes TEXT,
	assigned_agent_id TEXT NOT NULL,
	created_at TEXT NOT NULL DEFAULT (datetime('now')),
	updated_at TEXT NOT NULL DEFAULT (datetime('now')),
	FOREIGN KEY (assigned_agent_id) REFERENCES users(id)
);

CREATE INDEX IF NOT EXISTS idx_clients_assigned_agent_id ON clients(assigned_agent_id);
CREATE INDEX IF NOT EXISTS idx_clients_full_name ON clients(full_name);
`

const createLoansTable = `
CREATE TABLE IF NOT EXISTS loans (
	id TEXT PRIMARY KEY,
	client_id TEXT NOT NULL,
	principal_amount REAL NOT NULL,
	interest_type TEXT NOT NULL CHECK(interest_type IN ('flat', 'percent')),
	interest_value REAL NOT NULL,
	start_date TEXT NOT NULL,
	term_count INTEGER NOT NULL,
	term_unit TEXT NOT NULL CHECK(term_unit IN ('weeks', 'months')),
	repayment_frequency TEXT NOT NULL CHECK(repayment_frequency IN ('weekly', 'monthly', 'manual')),
	status TEXT NOT NULL CHECK(status IN ('active', 'settled', 'overdue', 'written_off')),
	notes TEXT,
	created_at TEXT NOT NULL DEFAULT (datetime('now')),
	updated_at TEXT NOT NULL DEFAULT (datetime('now')),
	FOREIGN KEY (client_id) REFERENCES clients(id)
);
`

const createPaymentsTable = `
CREATE TABLE IF NOT EXISTS payments (
	id TEXT PRIMARY KEY,
	loan_id TEXT NOT NULL,
	paid_at TEXT NOT NULL,
	amount REAL NOT NULL,
	method TEXT NOT NULL CHECK(method IN ('cash', 'eft', 'mobile', 'other')),
	reference TEXT,
	notes TEXT,
	created_at TEXT NOT NULL DEFAULT (datetime('now')),
	FOREIGN KEY (loan_id) REFERENCES loans(id)
);
`
