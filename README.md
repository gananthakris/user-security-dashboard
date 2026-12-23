# User Security Dashboard

A full-stack application for monitoring user account security,
password age, inactivity, and multi-factor authentication (MFA).

## Features

- REST API built with Go
- React dashboard displaying user account information
- Dynamic password age and inactivity calculations
- MFA status filtering
- Security risk highlighting
- Account security summary cards
- Refresh functionality
- Loading and error handling
- Responsive design
- Backend unit tests

## Technology Stack

- Backend: Go, net/http
- Frontend: React.js, Vite
- Styling: CSS
- Testing: Go testing and httptest

## Prerequisites

- Go 1.26.2 or later
- Node.js 24
- npm

## Run the Backend

From the project root:

```bash
cd backend
go run .
```

The API will be available at:

http://localhost:8080/api/users

## Run the Frontend

Open a separate terminal from the project root:

```bash
cd frontend
npm ci
npm run dev
```

Open http://localhost:5173 in your browser.

Both the frontend and backend must be running.

## API Endpoint

`GET /api/users`

Returns all user records with dynamically calculated days
since password change and last access.

## Security Monitoring Rules

- Password age of 30 days or more is highlighted.
- Account inactivity of 30 days or more is highlighted.
- MFA status is displayed with color-coded indicators.

The original assessment specified thresholds of over 365 days
for password age and 90 or more days for inactivity.
The revised demonstration uses 30-day thresholds for both.

## Architecture

Browser / React Frontend
        |
    Vite Proxy
        |
    Go REST API
        |
    In-Memory User Records

The React frontend requests user records from the Go REST API.

The backend stores sample records in memory and computes
elapsed days using the current UTC date.

The frontend handles presentation, filtering, summary
statistics, and security risk highlighting.

A Vite development proxy forwards API requests to the Go
server, avoiding cross-origin issues during local development.

## Testing

Run backend unit tests:

```bash
cd backend
go test -v
```

Check test coverage and static analysis:

```bash
go test -cover
go vet ./...
```

Run frontend validation:

```bash
cd frontend
npm run lint
npm run build
```

## Design Decisions and Tradeoffs

- Go's standard library minimizes external backend dependencies.
- In-memory storage is sufficient for the sample dataset.
- Backend date calculations maintain consistent business logic.
- UTC calendar dates ensure consistent elapsed-day calculations.
- Client-side filtering avoids unnecessary API requests.
- Plain CSS minimizes unnecessary UI dependencies.
- The Vite proxy supports local development. Production deployment
  would require appropriate API routing.

## Sample Data Notes

The original sample dates have been updated to demonstrate
a mixture of recent and older account activity.

Elapsed-day values are calculated dynamically using the
current UTC date rather than hardcoded.

The dashboard retrieves updated values when the page loads
or the Refresh button is clicked.

## Future Improvements

- Persistent database storage
- Authentication and role-based access control
- Pagination and server-side filtering
- Configurable security thresholds
- Additional automated tests
- Production deployment configuration

## Author

Gokul Krishna A