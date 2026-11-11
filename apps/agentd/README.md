# agentd - Agent Daemon

AI workload service for Arandu platform with LLM provider integration and session management.

## Features

- Multi-provider LLM support (Gemini, OpenRouter)
- Session management with memory
- Learning system with memory compilation
- MCP tool integration
- Durable runs with goals, checkpoints and SSE replay
- Usage aggregation in integer micro-cents
- Provider inventory and explicit auth lifecycle
- SSE streaming for responses
- Rate limiting and JWT auth
- Sentry error tracking
- OpenTelemetry tracing

## Endpoints

| Method | Path | Purpose |
|--------|------|---------|
| GET | /health | Health check |
| POST | /v1/runs | Create a durable run (idempotent) |
| GET | /v1/runs/{id} | Get a run |
| GET | /v1/runs/{id}/events | Replay/follow events (SSE or cursor) |
| POST | /v1/runs/{id}/cancel | Cancel a run |
| POST | /v1/runs/{id}/resume | Resume a paused run |
| POST | /v1/runs/{id}/steer | Declared steering contract (501) |
| GET | /v1/runs/{id}/checkpoints | List run checkpoints |
| GET | /v1/goals/{run_id} | Get the goal attached to a run |
| POST | /v1/goals/{run_id}/pause | Pause a goal (idempotent) |
| POST | /v1/goals/{run_id}/resume | Resume a goal (idempotent) |
| GET | /v1/usage | Tenant usage, grouped by run/model/period |
| GET | /v1/providers | List provider instances and auth status |
| POST | /v1/providers/{instance}/auth/start | Begin explicit provider setup |
| POST | /v1/providers/{instance}/auth/complete | Finish provider setup |
| POST | /v1/providers/{instance}/auth/cancel | Cancel provider setup |
| POST | /v1/providers/{instance}/logout | Clear provider credentials |
| POST | /v1/agents/{agent_id}/chat | Start agent conversation |
| GET | /v1/agents/{agent_id}/chat/{id}/stream | SSE response stream |
| GET | /v1/agents/{agent_id}/sessions | List sessions |
| POST | /v1/agents/{agent_id}/tools/register | Dynamic tool registration |
| POST | /api/v1/agent/chat | Legacy chat (deprecated) |
| GET | /api/v1/agent/chat/{id}/stream | Legacy SSE stream (deprecated) |
| GET | /api/v1/agent/sessions | Legacy session list (deprecated) |
| POST | /api/v1/agent/tools/register | Legacy tool registration (deprecated) |

Run, goal and usage endpoints are tenant-scoped from the JWT organization
claim. `POST /v1/runs` accepts `Idempotency-Key` (or `idempotency_key` in the
body) and returns 201 on create or 200 when replaying an existing run. See
`docs/specs/runtime-api.md` for the SSE replay, goal, usage and provider
contracts.

Provider instances are process-wide configuration, but every provider route
still requires authentication. Reading `GET /v1/providers` is observation-only
and never starts a login flow; only `auth/start` does. Control tools
(`engine/core/agent/control`) are agent-callable only and have no HTTP route.

Each optional runtime surface answers `503` when it is not wired:
`GOALS_DISABLED`, `USAGE_DISABLED` or `PROVIDERS_DISABLED`.

## Configuration

Environment variables:
- `PORT` — Server port (default: 8060)
- `ARANDU_JWT_SECRET` — JWT signing secret
- `GEMINI_API_KEY` — Google Gemini API key
- `OPENROUTER_API_KEY` — OpenRouter API key
- `DATABASE_URL` — PostgreSQL connection (optional; persists sessions, runs and memory)
- `SENTRY_DSN` — Sentry DSN
- `ENV` — Environment name

Or use `ARANDU_AGENT_CONFIG` to point to a JSON config file.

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
agentd/
├── api/          # REST request/response types
├── config/       # Configuration loading
├── handler/      # HTTP handlers (chat, sessions, tools, health)
├── runs/         # Runtime API: runs, goals, usage, provider setup
├── server/       # HTTP server setup and runtime dependency injection
├── service/      # Agent service wiring
└── session/      # Session store
```

Runtime surfaces are enabled by the dependencies passed to `server.Config`:
`GoalStore`, `Usage`, `Providers` and optional `Control`. A dependency left
`nil` disables its routes with an explicit `503` instead of returning a
misleading empty result.
