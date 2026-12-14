# Messaging API

![CI](https://github.com/GunarsK-portfolio/messaging-api/workflows/CI/badge.svg)
[![Go Report Card](https://goreportcard.com/badge/github.com/GunarsK-portfolio/messaging-api)](https://goreportcard.com/report/github.com/GunarsK-portfolio/messaging-api)
[![codecov](https://codecov.io/gh/GunarsK-portfolio/messaging-api/graph/badge.svg)](https://codecov.io/gh/GunarsK-portfolio/messaging-api)
[![CodeRabbit](https://img.shields.io/coderabbit/prs/github/GunarsK-portfolio/messaging-api?label=CodeRabbit&color=2ea44f)](https://coderabbit.ai)

RESTful API for contact form submissions and recipient management.

## Features

- Public contact form submission endpoint with honeypot spam detection
- Admin-only contact message viewing
- Recipient management (CRUD) for email notifications
- JWT authentication for protected endpoints
- RESTful API with Swagger documentation
- Rate limiting via Traefik

## Tech Stack

- **Language**: Go 1.27.5
- **Framework**: Gin
- **Database**: PostgreSQL (GORM)
- **Message Queue**: AWS SQS (async email notification processing)
- **Common**: portfolio-common library (database, auth, queue)
- **Auth**: JWT validation via auth-service
- **Documentation**: Swagger/OpenAPI

## Prerequisites

- Go 1.27.5+
- Node.js 22+ and npm 11.10+
- PostgreSQL (or use Docker Compose)
- LocalStack for SQS (or use Docker Compose)
- auth-service running (for protected endpoints)

## Project Structure

```text
messaging-api/
├── cmd/
│   └── api/              # Application entrypoint
├── internal/
│   ├── config/           # Configuration
│   ├── handlers/         # HTTP handlers
│   ├── repository/       # Data access layer
│   └── routes/           # Route definitions
└── docs/                 # Swagger documentation
```

## Quick Start

### Using Docker Compose

```bash
docker compose up -d
```

### Local Development

1. Create `.env` from `.env.example` with the shared credentials:

```bash
# From infrastructure directory
task env:sync
```

1. Start infrastructure (if not running):

```bash
# From infrastructure directory
docker compose up -d postgres flyway localstack
```

1. Run the service:

```bash
go run cmd/api/main.go
```

## Available Commands

Using Task:

```bash
# Development
task dev:swagger         # Generate Swagger documentation
task dev:install-tools   # Install dev tools (golangci-lint, govulncheck, etc.)

# Build and run
task build               # Build binary
task test                # Run tests
task test:coverage       # Run tests with coverage report
task clean               # Clean build artifacts

# Code quality
task format              # Format code with golangci-lint fmt
task tidy                # Tidy go.mod
task verify              # Verify downloaded dependencies
task lint                # Run golangci-lint
task vet                 # Run go vet

# Security
task security:scan       # Run gosec security scanner
task security:vuln       # Check for vulnerabilities with govulncheck

# Docker
task docker:build        # Build Docker image
task docker:run          # Run service with Docker Compose
task docker:stop         # Stop the Docker Compose stack
task docker:logs         # View Docker container logs

# CI/CD
task ci:all              # Install tools, format, tidy, vet, then ci:checks
task ci:checks           # Run the CI checks in parallel
task ci:fix              # Auto-fix formatting, go.mod and Markdown
```

Using Go directly:

```bash
go run cmd/api/main.go                          # Run
go build -o bin/messaging-api cmd/api/main.go   # Build
go test ./...                                   # Test
```

## API Endpoints

Base URL: `http://localhost:8086/api/v1`

### Health Check

- `GET /health` - Service health status
- `GET /livez` - Liveness, answers without checking dependencies

### Public Endpoints

No authentication required.

#### Contact

- `POST /contact` - Submit a contact message

### Protected Endpoints

All endpoints below require JWT authentication via
`Authorization: Bearer <token>` header.

#### Messages

- `GET /messages` - List the 100 most recent emails
- `GET /messages/:id` - Get an email by ID

#### Recipients

- `GET /recipients` - List all recipients
- `GET /recipients/:id` - Get recipient by ID
- `POST /recipients` - Create recipient
- `PUT /recipients/:id` - Update recipient
- `DELETE /recipients/:id` - Delete recipient

## Swagger Documentation

When running, Swagger UI is available at:

- `http://localhost:8086/swagger/index.html`

(Requires `SWAGGER_HOST` environment variable to be set)

## Environment Variables

See [.env.example](.env.example) for all available configuration options.

## Authentication

This API validates JWT tokens issued by auth-service using the
portfolio-common auth middleware. The middleware:

1. Extracts token from `Authorization: Bearer <token>` header
2. Validates token signature and expiry
3. Injects user information into request context

The `/contact` endpoint is public (no auth required) to allow anonymous
contact form submissions. All other endpoints require authentication.

## Spam Protection

The contact form includes honeypot field detection. Messages with non-empty
honeypot fields are silently accepted but not saved, preventing bots from
knowing they've been detected.

## Message Queue Architecture

When a contact message is submitted:

1. Message is validated and saved to the database
2. An `EmailEvent` carrying the email row ID is published to SQS
3. A separate service (messaging-service) consumes messages and sends email notifications

The queue setup includes:

- **Main queue**: `emails` - receives new email events
- **Retry ladder**: 1m, 5m, 30m, 2h, 11h as message visibility (SQS caps 12h)
- **Dead letter queue**: `emails_dlq` - permanent failures after all retries

If publishing fails, the message is still saved (logged error, doesn't fail request).

## Integration

- **Public website**: Submits contact forms via `/contact` endpoint
- **Admin panel**: Views messages and manages recipients via protected endpoints
- **messaging-service**: Consumes queue messages and sends email notifications

## License

[MIT](LICENSE)
