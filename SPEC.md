# LoanLedger — V1 Specification (IMMUTABLE)

This document is the **single source of truth** for LoanLedger V1.  
Any change requires explicit owner approval.  
If something is unclear, **ASK. Do not invent features.**

---

## 1. Product Definition

**LoanLedger** is a **local-first Client & Loan CRM** for small lending businesses.

It is designed to help businesses:
- track clients (borrowers or counterparties)
- manage client relationships
- record loan or advance requests
- approve, reject, or request documents
- record disbursements and repayments
- calculate balances deterministically
- identify overdue debts
- produce clear statements, reports, and audit trails

LoanLedger is **not** a fintech platform.  
It does **not** process payments, perform credit scoring, or make lending decisions.

---

## 2. Business Constraints

- Price target: **P20,000 BWP per business**
- Install time: **1 day**
- Buyer: **single owner / decision-maker**
- Environment: **office-based**
- Internet: **optional**
- Data ownership: **100% local**

---

## 3. Non-Negotiable Principles

- **Local-first**: Must function fully without internet
- **Deterministic**: All balances must always reconcile
- **Audit-safe**: All critical actions must be traceable
- **Simple**: V1 is record-keeping and control, not automation
- **Minimal dependencies**: Prefer Go stdlib + minimal libs
- **Boring UI**: Office software, not consumer app
- **No scope creep**: If it’s not here, it’s out

---

## 4. Technology Stack (Locked)

- Frontend: **Nuxt 3**
- Backend: **Go (REST API)**
- Database: **SQLite (WAL mode enabled)**
- Deployment: **Single local server (PC or mini-PC)**
- Network: **Local LAN**

No cloud dependency is allowed in V1.

---

## 5. User Roles & Visibility

### Roles
- **Owner**
- **Manager**
- **Agent**

### Hierarchy Rules
- Agent → reports to one Manager
- Manager → oversees many Agents
- Owner → global visibility

### Visibility Rules (Critical)
- Client has `assigned_agent_id`
- Agent sees:
  - only clients assigned to them
  - related loan requests, loans, payments, notes, documents, comments
- Manager sees:
  - all data for agents under them
- Owner sees:
  - everything

No user may see or modify data outside their scope.

---

## 6. Core Entities (V1)

### 6.1 Users
- id
- name
- email
- role (owner | manager | agent)
- manager_id (nullable)
- active (boolean)
- approval_limit_amount (optional)

---

### 6.2 Clients
Clients represent borrowers or counterparties.

- id
- full_name
- national_id / passport
- phone
- employer / company (optional)
- assigned_agent_id (required)
- status:
  - active
  - do_not_lend
  - banned
- created_at
- updated_at

Clients marked `do_not_lend` or `banned` must be clearly flagged.

---

### 6.3 Client Notes
Client Notes represent **relationship history**.

- id
- client_id
- author_user_id
- note_type (optional)
- body
- created_at

Notes are immutable and chronological.  
They are not financial records.

---

### 6.4 Client Documents
Client Documents represent stored files (IDs, contracts, invoices, proofs).

- id
- client_id
- uploaded_by_user_id
- original_filename
- stored_path
- mime_type
- file_size
- created_at

Documents are stored locally outside the web root.  
No document processing is performed in V1.

---

### 6.5 Loan Requests
Loan Requests represent applications or advance requests **before disbursement**.

- id
- client_id
- requested_amount
- term_count
- term_unit (weeks | months)
- interest_type (flat | percent)
- interest_value
- status:
  - submitted
  - needs_docs
  - needs_approval
  - approved
  - rejected
  - cancelled
  - disbursed
- created_by_user_id
- reviewed_by_user_id (nullable)
- review_feedback (optional)
- approved_at (nullable)
- disbursed_at (nullable)
- created_at
- updated_at

Loan Requests do **not** affect balances until disbursed.

---

### 6.6 Loan Request Comments
Loan Request Comments represent **internal discussion and decision context**.

- id
- loan_request_id
- author_user_id
- body
- created_at

Comments are immutable, chronological, and visible only to authorized users.

---

### 6.7 Loans
Loans represent **active debt** created only after disbursement.

- id
- loan_request_id
- client_id
- principal_amount
- interest_type
- interest_value
- start_date
- term_count
- term_unit
- repayment_frequency (weekly | monthly | manual)
- status:
  - active
  - settled
  - overdue
  - written_off
- notes (optional)

Derived (must not be stored):
- due_date
- total_due
- balance

---

### 6.8 Payments
- id
- loan_id
- paid_at (datetime)
- amount
- method (cash | eft | mobile | other)
- reference (optional)
- notes (optional)

Partial payments are allowed.  
Financial records must not be hard-deleted.

---

### 6.9 Audit Log
All critical actions must be traceable.

- id
- created_at
- actor_user_id
- entity_type
- entity_id
- action
- summary
- before_json (nullable)
- after_json (nullable)

Audit records are append-only and immutable.

---

## 7. Required Screens (V1)

### 7.1 Dashboard
- Active loans count
- Total outstanding balance
- Overdue loans count
- Overdue amount
- Payments collected (today / period)

---

### 7.2 Clients
- List + search
- Filters (agent, status)
- Client profile:
  - details & status banner
  - documents
  - notes timeline
  - loan requests
  - loans
  - audit timeline

---

### 7.3 Loan Requests
- Create request
- Comment and discuss
- Approve / reject / request documents
- Disburse (authorized roles only)

---

### 7.4 Loans
- Active / overdue / settled lists
- Loan detail:
  - terms
  - payment history
  - balance
  - audit trail

---

### 7.5 Payments
- Record payment
- View history
- Reversals or edits must be audited

---

### 7.6 Reports
- Client statement
- Loan statement
- Overdue loans report
- Collections report

Printable HTML is sufficient.

---

### 7.7 User Management (Owner only)
- Create / edit users
- Assign managers → agents
- Activate / deactivate users
- Set approval limits

---

## 8. Notifications (V1)

- **Email only**
- Manual trigger
- SMTP-based
- Editable templates

No automation.  
No WhatsApp in core V1.

---

## 9. Data & Storage

- SQLite single file
- WAL mode enabled
- Foreign keys enforced
- Text primary keys (UUID / ULID)
- Local filesystem for uploads
- No hard deletes of financial records

---

## 10. Explicit Exclusions (V1)

Must NOT be implemented:

- Payment gateways
- SMS / WhatsApp automation
- Credit scoring
- Automated lending decisions
- Mobile apps
- Cloud sync
- Multi-branch replication
- AI features
- Accounting integrations
- Document OCR or validation

---

## 11. Acceptance Criteria

A fresh install must allow:

1. Create owner, manager, and agent users
2. Assign agents to managers
3. Create clients with status, notes, and documents
4. Create loan requests
5. Comment on and review loan requests
6. Approve or reject requests
7. Disburse approved loans
8. Record payments
9. Calculate balances correctly
10. Identify overdue loans
11. Enforce role visibility
12. Produce printable statements
13. View audit history
14. Operate fully offline

If all are met, **V1 is complete**.

---

**End of SPEC.md**
