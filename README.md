## Pizza Tracker

Pizza Tracker is a full-stack pizza order management application built with Go. Customers can place orders and track their status, while authenticated administrators manage orders from a dedicated dashboard.

## Features

- Customer order form with validation
- Pizza type, size, and special-instruction selection
- Automatic order ID generation
- Customer order status page
- Administrator authentication and protected dashboard
- View, update, and delete orders
- Real-time new-order notifications using Server-Sent Events
- SQLite database with automatic schema migrations

## Tech Stack

### Backend

- Go
- Gin
- GORM
- SQLite
- golang.org/x/crypto for password hashing
- Gin sessions
- Server-Sent Events

### Frontend

- Go HTML templates
- HTML
- CSS
- JavaScript

## Requirements

- Go 1.26 or newer
- GCC with CGO support for the SQLite driver
- Git

On Windows, install GCC through MSYS2 and add C:\msys64\ucrt64\bin to PATH.

## Getting Started

Clone the repository:

git clone https://github.com/stfprod17/Pizza-tracker.git
cd Pizza-tracker

Start the application:

go run .

Open the application in your browser:

http://localhost:8080

The SQLite database is created at ./data/orders.db. The database schema is migrated automatically when the application starts.

## Configuration

The application supports the following environment variables:

PORT=8080
DATABASE_URL=./data/orders.db
SESSION_SECRET_KEY=replace_with_a_long_random_secret

Use a long random SESSION_SECRET_KEY outside local development. Never commit .env files or production database files to the repository.

## Application Routes

Customer routes:

GET / - Display the new-order form
POST /new-order - Create a new order
GET /customer/:id - Display customer order status

Authentication routes:

GET /login - Display the admin login form
POST /login - Authenticate an administrator
POST /logout - End the admin session

Administrator routes:

GET /admin - Display the admin dashboard
GET /admin/notifications - Open the admin notification stream
POST /admin/order/:id/update - Update an order status
POST /admin/order/:id/delete - Delete an order

Administrator routes require an authenticated session.

## Project Structure

Pizza-tracker/
├── cmd/ - HTTP handlers, routes, middleware, and server setup
├── internal/models/ - Database models and persistence logic
├── templates/ - HTML templates and static assets
├── data/ - Local SQLite database directory
├── go.mod
├── go.sum
├── .gitignore
└── README.md

## Testing and Verification

Run the test suite:

go test ./...

Build the application:

go build ./...

Run static analysis:

go vet ./...

The project currently does not contain automated test files, so go test ./... verifies that all packages compile successfully.

## Development Commands

Format Go files:

gofmt -w ./cmd ./internal ./main.go

Run the application with a custom port in PowerShell:

$env:PORT = "8081"
go run .

Run the application with a custom database path:

$env:DATABASE_URL = "./data/development.db"
go run .

## Future Improvements

- Add automated unit and integration tests
- Add customer-facing real-time status updates
- Add CSRF protection for state-changing requests
- Add role-based administrator management
- Add pagination and filtering to the admin dashboard
- Add Docker-based development and deployment
- Add production deployment documentation

## License

This project is intended for educational and personal use. Add a formal open-source license before publishing if you want to define reuse and redistribution permissions explicitly.
