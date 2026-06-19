# thoth-agentd - Agent Daemon

AI workload service for Thoth platform with LLM provider integration and session management.

## Features

- Multi-provider LLM support (Gemini, OpenRouter)
- Session management with memory
- Learning system with memory compilation
- MCP tool integration
- SSE streaming for responses
- Rate limiting and JWT auth
- Sentry error tracking
- OpenTelemetry tracing

## Endpoints

| Method | Path | Purpose |
|--------|------|---------|
| GET | /health | Health check |
| POST | /api/v1/agent/chat | Start agent conversation |
| GET | /api/v1/agent/chat/{id}/stream | SSE response stream |
| GET | /api/v1/agent/sessions | List sessions |
| POST | /api/v1/agent/tools/register | Dynamic tool registration |

## Configuration

Environment variables:
- `PORT` — Server port (default: 8081)
- `THOTH_JWT_SECRET` — JWT signing secret
- `GEMINI_API_KEY` — Google Gemini API key
- `OPENROUTER_API_KEY` — OpenRouter API key
- `DATABASE_URL` — PostgreSQL connection (optional, for persistent memory)
- `SENTRY_DSN` — Sentry DSN
- `ENV` — Environment name

Or use `THOTH_AGENT_CONFIG` to point to a JSON config file.

## Development

```bash
# Run locally
go run main.go

# Run tests
go test ./...

# Generate config schema
go run main.go schema > config.json
```

## Architecture

```
thoth-agentd/
├── config/       # Configuration loading
├── handler/      # HTTP handlers
├── server/       # HTTP server setup
├── service/      # Agent service wiring
└── session/      # Session store
```
