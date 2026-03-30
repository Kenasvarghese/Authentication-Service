# Authentication & Profile Management API

This repository contains a full-stack Go application providing comprehensive user authentication, Google OAuth integration, and profile management capabilities. It utilizes a clean layered architecture (Handler → Service → Repository) to serve both a secure REST API and server-rendered HTML templates.

## Features

- **User Authentication:** Sign up, log in, and log out with email & password.
- **Google OAuth:** Seamless sign-up and log in via Google SSO.
- **Session Security:** Short-lived JWT access tokens and secure, hashed, rotating refresh tokens.
- **Profile Management:** View and edit profile information (Full Name, Phone, Email).
- **Responsive UI:** Minimal, vanilla HTML/JS frontend utilizing Go templates. Auto-refresh features for expired access sessions.

## Tech Stack

- **Backend / Routing:** Go Standard Library + [Chi](https://github.com/go-chi/chi) router
- **Database:** MySQL (using `go-sql-driver/mysql`)
- **Validation:** `go-playground/validator`
- **Frontend:** Server-Side Rendered Go Templates + Vanilla JS
- **Containerization:** Docker & Docker Compose
- **Testing:** Ginkgo & Gomega

## Getting Started

### Prerequisites

- Go 1.25.4+
- Docker & Docker Compose (for easy MySQL setup)
- A Google Cloud Console project with OAuth credentials configured

### 1. Environment Configuration

Copy the sample environment file and fill in your details:

```bash
cp .env.sample .env
```
Ensure you have the following correctly configured in your `.env` file:
- Database connection details (e.g. `DB_HOST`, `DB_USER`, `DB_PASSWORD`)
- `SECURITY_JWT_SECRET` for signing the JWT tokens.
- Google Auth values (`SECURITY_GOOGLE_CLIENT_ID`, `SECURITY_GOOGLE_CLIENT_SECRET`, `SECURITY_GOOGLE_REDIRECT_URL`).

### 2. Running Locally with Docker Compose

The easiest way to get the application up and running is to use docker-compose, which spins up both the MySQL database and the Go application automatically.

```bash
docker-compose up -d --build
```

The application will be accessible at `http://localhost:8080` (or whatever `PORT` you configured).

### 3. Running Locally (Native)

If you'd like to run the Go application natively while still relying on docker-compose just for the database:

1. Start the MySQL database: `docker-compose up -d db`
2. Export your `.env` variables into your shell session.
3. Start the server: `make run` (or `go run src/loginapp/main.go`)

### Running Tests

This project utilizes [Ginkgo](https://onsi.github.io/ginkgo/) and [Gomega](https://onsi.github.io/gomega/) to execute structured tests. To run unit tests across the application:

```bash
go test ./...  # or ginkgo ./...
```