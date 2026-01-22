# LoanLedger V1

A local-first Client & Loan CRM for small lending businesses.

## Overview

LoanLedger helps lenders track borrowers, record loans, record repayments, calculate balances, identify overdue loans, and produce clear statements and reports with strict role-based visibility.

## Technology Stack

- **Frontend**: Nuxt 3
- **Backend**: Go (REST API)
- **Database**: SQLite with WAL mode enabled

## Prerequisites

- Go 1.21 or later
- Node.js 18 or later
- npm or yarn

## Installation

### 1. Backend Setup

```bash
cd backend
go mod download
```

### 2. Frontend Setup

```bash
cd frontend
npm install
```

## Running the Application

### 1. Start the Backend

```bash
cd backend
go run main.go
```

The backend will start on `http://localhost:8000` by default. You can change the port by setting the `PORT` environment variable.

### 2. Start the Frontend

In a new terminal:

```bash
cd frontend
npm run dev
```

The frontend will start on `http://localhost:3000` by default.

## Demo Users

The system comes with three demo users:

- **Owner**: `owner@loanledger.local` / `owner123`
- **Manager**: `manager@loanledger.local` / `manager123`
- **Agent**: `agent@loanledger.local` / `agent123`

## Database

The SQLite database file (`loanledger.db`) will be created automatically in the `backend` directory on first run. The database uses WAL mode for better concurrency.

## Features

### Admin Interface

- **Admin Shell**: Consistent sidebar navigation and top bar layout
- **Agents Management**: Full CRUD for users/agents with role-based permissions
  - Owner: Can create/manage all users (owners, managers, agents)
  - Manager: Can create/manage agents assigned to them
  - Agent: Cannot access agents page (redirected)

### Role-Based Access Control

- **Owner**: Full access to all data and user management
- **Manager**: Access to data for their assigned agents, can create agents
- **Agent**: Access only to their assigned clients

### Core Functionality

- Client management with search
- Loan creation and tracking
- Payment recording
- Automatic balance calculations
- Overdue loan detection
- Printable statements and reports
- Email reminders (manual trigger, SMTP configuration required)

## API Endpoints

### Authentication
- `POST /api/login` - Login

### Users (Role-based access)
- `GET /api/users` - List users (with role-based filtering)
  - Query params: `q` (search), `role` (filter), `manager_id` (filter)
  - Owner: sees all users
  - Manager: sees self + agents under them
  - Agent: sees only self
- `POST /api/users` - Create user
  - Owner: can create anyone
  - Manager: can only create agents (assigned to themselves)
  - Agent: cannot create users
- `GET /api/users/{id}` - Get user (with role-based access)
- `PUT /api/users/{id}` - Update user (with role-based permissions)
- `POST /api/users/{id}/activate` - Activate user
- `POST /api/users/{id}/deactivate` - Deactivate user

### Clients
- `GET /api/clients` - List clients (with search)
- `POST /api/clients` - Create client
- `GET /api/clients/{id}` - Get client
- `PUT /api/clients/{id}` - Update client

### Loans
- `GET /api/loans` - List loans (with status filter)
- `POST /api/loans` - Create loan
- `GET /api/loans/{id}` - Get loan
- `PUT /api/loans/{id}` - Update loan
- `PUT /api/loans/{id}/status` - Update loan status (Owner/Manager only)

### Payments
- `GET /api/payments` - List payments
- `POST /api/payments` - Record payment
- `GET /api/payments/{id}` - Get payment

### Dashboard
- `GET /api/dashboard` - Get dashboard statistics

### Reports
- `GET /api/reports/client-statement/{clientId}` - Client statement
- `GET /api/reports/loan-statement/{loanId}` - Loan statement
- `GET /api/reports/overdue` - Overdue loans
- `GET /api/reports/collections` - Collections report (with date range)

### Email
- `POST /api/email/send-reminder` - Send reminder email

## Email Configuration

To enable email functionality, set the following environment variables:

```bash
export SMTP_HOST=smtp.example.com
export SMTP_PORT=587
export SMTP_USER=your-email@example.com
export SMTP_PASSWORD=your-password
export SMTP_FROM=noreply@loanledger.local
```

If SMTP is not configured, email reminders will be logged to the console instead.

## Offline Operation

LoanLedger is designed to work fully offline on a local LAN. No internet connectivity is required for core functionality. Email reminders will queue if SMTP is unavailable.

## Development

### Backend Development

```bash
cd backend
go run main.go
```

### Frontend Development

```bash
cd frontend
npm run dev
```

## Building for Production

### Backend

```bash
cd backend
go build -o loanledger main.go
./loanledger
```

### Frontend

```bash
cd frontend
npm run build
```

The built files will be in the `.output` directory.

## License

This software is proprietary and confidential.

## Support

For issues or questions, refer to SPEC.md for requirements and PROMPT_RULES.md for development guidelines.
