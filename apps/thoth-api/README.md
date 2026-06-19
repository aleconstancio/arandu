# thoth-api - Data & CRUD API

REST API for Thoth platform data management with JWT authentication and SSE streaming.

## Features

- JWT authentication with RBAC
- CORS configuration
- Rate limiting
- SSE broker for real-time events
- Database migrations
- Sentry error tracking
- OpenTelemetry tracing

## Endpoints

| Method | Path | Purpose |
|--------|------|---------|
| POST | /api/v1/auth/login | User authentication |
| GET | /api/v1/events | List events |
| POST | /api/v1/events | Create event |
| GET | /api/v1/dossiers | List dossiers |
| POST | /api/v1/dossiers | Create dossier |
| GET | /api/v1/sessions | List sessions |
| GET | /api/v1/sse | SSE stream |

## Configuration

Environment variables:
- `PORT` — Server port (default: 8080)
- `DATABASE_URL` — PostgreSQL connection string
- `JWT_SECRET` — JWT signing secret
- `SENTRY_DSN` — Sentry DSN
- `ENV` — Environment name

## Development

```bash
# Run locally
go run main.go

# Run tests
go test ./...

# Run migrations
go run main.go migrate
```

## Architecture

```
thoth-api/
├── config/       # Configuration loading
├── db/           # Database connection and migrations
├── handler/      # HTTP handlers
├── repository/   # Data access layer
├── seed/         # Database seeding
├── server/       # HTTP server setup
└── service/      # Business logic
```
