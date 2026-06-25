# Talos - Agentic Intelligence Handler

Talos is a modular Go platform for building LLM-powered agents. It provides shared libraries and components consumed by [Maze](https://github.com/aleconstancio/maze) (Discord cognitive bot) and [Vico](https://github.com/aleconstancio/vico) (legal automation).

## Architecture

```
               ┌────────────┼────────────┐
               ▼            ▼            ▼
        ┌──────────┐ ┌───────────┐ ┌──────────┐
        │talos-api │ │talos-     │ │  Maze    │
        │ (REST)   │ │agentd     │ │(Discord) │
        │          │ │(Agentic   │ └──────────┘
        │ CRUD on  │ │ Runtime)  │
        │events,   │ │           │
        │dossiers, │ │ Agent     │
        │audit     │ │ Pipeline  │
        └────┬─────┘ │+ Maat     │
             │       │+ Gateway  │
             │       │+ MCP      │
             │       └─────┬─────┘
             ▼             │
      ┌──────────┐         │
      │PostgreSQL│         │ LLM Providers
      └──────────┘    ┌────┴────┐
                      │OpenRouter│
                      │ Gemini  │
                      └─────────┘
```

talos-api serves as the data/CRUD layer. talos-agentd handles all AI workloads. Both share the engine/, behavior/, and extensions/ modules. External consumers (Maze, Vico) connect to talos-agentd for agentic capabilities.

## Prerequisites

- [Go](https://go.dev/dl/) 1.26+
- [Nix](https://nixos.org/) with [direnv](https://direnv.net/) (optional, for dev shell)
- [Docker](https://docs.docker.com/get-docker/) (optional, for containerized deployment)

## LLM Provider Setup

talos-agentd requires an LLM provider. Set API keys as environment variables:

```bash
# OpenRouter (OpenAI-compatible — recommended)
export OPENROUTER_API_KEY=sk-or-v1-your-key-here

# Google Gemini
export GEMINI_API_KEY=AIzaSyYourKeyHere
```

Provider configuration can include multiple models per provider. See the [configuration reference](#talos-agentd) for details.

## Quick Start

```bash
# Clone
git clone https://github.com/aleconstancio/talos.git
cd talos

# Sync Go workspaces
go work sync
```

If using Nix + direnv, the dev shell provides Go automatically.

For a step-by-step guide to building your first agent, see [docs/getting-started.md](docs/getting-started.md). Working examples are in the [`examples/`](examples/) directory.

## talos-agentd

talos-agentd is the agentic runtime daemon. It wires the agent pipeline, Maat context engine, LLM gateway, and MCP tool support into a long-running HTTP service.

### Running

```bash
# Using Docker Compose (includes PostgreSQL)
docker-compose up agentd

# Or directly (requires PostgreSQL)
task build
TALOS_JWT_SECRET=mysecret ./talos-agentd
```

### Configuration

talos-agentd reads from a JSON config file (`talos-agentd.json`) or environment variables:

```json
{
  "port": "8081",
  "default_model": "openai/gpt-4o",
  "default_provider": "openrouter",
  "providers": {
    "openrouter": {
      "type": "openai-compat",
      "base_url": "https://openrouter.ai/api/v1",
      "api_key": "$OPENROUTER_API_KEY",
      "models": [
        {"id": "openai/gpt-4o", "name": "GPT-4o", "context_window": 128000, "max_tokens": 4096}
      ]
    },
    "gemini": {
      "type": "gemini",
      "base_url": "https://generativelanguage.googleapis.com/v1beta",
      "api_key": "$GEMINI_API_KEY",
      "models": [
        {"id": "gemini-2.0-flash", "name": "Gemini 2.0 Flash", "context_window": 1048576, "max_tokens": 8192}
      ]
    }
  }
}
```

Environment variables:
- `TALOS_JWT_SECRET` (required) — JWT signing key (must match JWT_SECRET in talos-api)
- `TALOS_AGENT_PORT` (default 8081) — HTTP listen port
- `TALOS_DEFAULT_MODEL` (default openai/gpt-4o) — Default model
- `TALOS_DEFAULT_PROVIDER` (default openrouter) — Default provider
- `OPENROUTER_API_KEY` — OpenRouter API key
- `GEMINI_API_KEY` — Google Gemini API key
- `CORS_ORIGINS` — Comma-separated allowed CORS origins
- `SENTRY_DSN` — Sentry DSN for error tracking
- `MAX_TURNS` (default 100) — Max turns per session before FIFO eviction
- `MAX_SESSION_AGE` (default 24h) — Max session age before cleanup (e.g., 24h, 7d)

### Health Checks

```bash
# Shallow health check
curl http://localhost:8081/health

# Deep health check (checks DB + providers)
curl http://localhost:8081/health?deep=true
```

### API Endpoints

All endpoints (except /health) require a valid JWT token in the `Authorization: Bearer` header.

| Method | Path | Description |
|--------|------|-------------|
| GET | /health | Health check |
| POST | /api/v1/agent/chat | Start/continue agent conversation |
| GET | /api/v1/agent/chat/{id}/stream | SSE stream for agent response |
| GET | /api/v1/agent/sessions | List sessions for tenant |
| GET | /api/v1/agent/sessions/{id} | Get session details |
| POST | /api/v1/agent/tools/register | Register a custom tool |
| GET | /api/v1/agent/tools | List registered tools |
| DELETE | /api/v1/agent/tools/{name} | Unregister a tool |

### Schema Generation

```bash
task schema   # Generate JSON Schema for talos-agentd config
talos-agentd schema > schema.json   # Or run directly
```

## MCP (Model Context Protocol)

Talos's gateway supports the Model Context Protocol for extending agent capabilities with external tools. MCP servers communicate via:

- **stdio**: Local command-line MCP servers (spawned as subprocesses)
- **HTTP**: Remote MCP servers via HTTP POST
- **SSE**: Remote MCP servers via Server-Sent Events

Configure MCP servers in `talos-agentd.json`:

```json
{
  "mcp": {
    "filesystem": {
      "type": "stdio",
      "command": "node",
      "args": ["/path/to/mcp-server.js"],
      "timeout": 120
    },
    "github": {
      "type": "http",
      "url": "https://api.githubcopilot.com/mcp/",
      "headers": {
        "Authorization": "Bearer $GITHUB_TOKEN"
      }
    }
  }
}
```

Tools from MCP servers are automatically discovered and merged with built-in tools.

## Repository Structure

```
talos/
├── apps/
│   ├── talos-api/         # REST API server (chi router, JWT auth, RBAC, SSE)
│   └── talos-agentd/      # Agentic runtime daemon (agent pipeline + LLM gateway)
├── engine/
│   ├── core/
│   │   ├── agent/         # Agent orchestration pipeline (stages, routing, streaming)
│   │   ├── gateway/       # LLM gateway with tool-calling loop + MCP adapter
│   │   ├── maat/          # Context assembly engine (retrieve → dedup → allocate → render)
│   │   ├── compliance/    # Compliance interfaces
│   │   ├── persona/       # Persona interfaces
│   │   └── tool/          # Tool adapter and registry
│   ├── intelligence/      # Content classification + tone analysis
│   ├── memory/            # Episodic/semantic memory (compilers, providers, recall, vector)
│   └── providers/
│       ├── llmiface/      # Platform-agnostic LLM client interface + provider registry
│       ├── openrouter/    # OpenRouter client (OpenAI-compatible)
│       ├── gemini/        # Google Gemini client
│       ├── shared/        # Shared HTTP utilities
│       ├── socialiface/    # Social platform interface + registry
│       ├── bluesky/        # Bluesky client
│       ├── telegram/       # Telegram client
│       └── twitter/        # Twitter client
├── behavior/
│   ├── identity/          # Event-sourced participant identity
│   ├── learning/          # Learning pipeline (stance events, persona)
│   ├── minotaur/          # Persona resolver + style overlays + seeds
│   └── session/           # Session management (store, memory)
├── extensions/
│   ├── compliance/        # Compliance pipeline + anonymization + grounding
│   ├── packs/             # Domain Pack loader (persona + tool + blueprint + eval)
│   └── video/             # Video processing utilities
├── talos/                 # Core HTTP server package (config, handlers, middleware, streaming)
├── security/              # Supply chain security (dependency verification)
├── examples/              # Working examples (mcp-server, simple-agent, streaming-agent)
├── cmd/
│   ├── talos/             # Main CLI (new, run, pack)
│   └── talos-pack/        # Pack CLI (validate, dump, schema)
├── docs/                  # Design docs, architecture specs
└── templates/starter/     # Starter project template
```

## Go Libraries

| Library | Import Path | Description |
|---------|-------------|-------------|
| `agent` | `engine/core/agent` | Agent orchestration pipeline (stages, routing, streaming, learning) |
| `gateway` | `engine/core/gateway` | `GatewayRepository`, `LLMClient`, `Messenger` interfaces + MCP adapter |
| `maat` | `engine/core/maat` | Budgeted context assembly: retrieve → dedup → allocate → gate → render |
| `intelligence` | `engine/intelligence` | Content classification + tone analysis (`ClassifyDetailed()`, `AnalyzeTone()`) |
| `memory` | `engine/memory` | Episodic/semantic memory (compilers, providers, recall, vector) |
| `identity` | `behavior/identity` | Event-sourced `StanceEvent` projection → `ParticipantProjection` |
| `minotaur` | `behavior/minotaur` | Persona resolver, style overlays, adaptive memory |
| `session` | `behavior/session` | Session management (store, memory) |
| `pack` | `extensions/packs` | Domain Pack loader — packs bundle personas, tools, blueprints, prompts, and evals as data (YAML + Markdown) |
| `compliance` | `extensions/compliance` | Compliance pipeline + anonymization + grounding |
| `talos` | `talos` | Core HTTP server (config, handlers, middleware, streaming) |
| `security` | `security` | Supply chain security (dependency verification) |

### `talos/` — Core HTTP Server

The `talos` package is the core HTTP server that wires together the agent pipeline, context engine, LLM gateway, and tool support. It provides:

- **Config**: JSON config loading with environment variable overrides
- **Handlers**: REST endpoints for chat, streaming, sessions, and tool registration
- **Middleware**: Authentication, logging, Sentry error tracking
- **Streaming**: SSE (Server-Sent Events) broker for real-time agent responses

### `security/` — Supply Chain Security

The `security` package provides tools for verifying project dependencies and ensuring supply chain integrity. Use `VerifyDependencies()` to run `go mod verify` and detect tampered modules.

### `examples/` — Working Examples

The `examples/` directory contains runnable demonstrations:

- **mcp-server/**: Example MCP server for extending agent capabilities
- **simple-agent/**: Minimal agent with YAML config
- **streaming-agent/**: Agent with real-time SSE streaming

## Development

```bash
# Build all Go applications
task build

# Run all Go tests with race detection
task test

# Run golangci-lint on all modules
task lint

# Run go vet on all modules
task vet

# Run vet + lint + test
task check

# Format all Go code
task format

# Generate JSON schema for talos-agentd config
task schema
```

```bash
# Legacy Make targets (some targets may be stale)
make lint           # Run golangci-lint
make test           # Run Go tests
make dev            # Start PostgreSQL via Docker Compose
```

## Testing

```bash
# Run all Go tests with race detection
task test

# Run tests for a specific module
task test -- ./core/agent/...
```

## Docker

```bash
# Start all services
docker-compose up --build

# Start individual services
docker-compose up postgres api
docker-compose up agentd

# Reset database
docker-compose down -v postgres
docker-compose up -d postgres
```

Services: `postgres` (port 5432), `api` (port 8080), `agentd` (port 8081).

## Consumers

- **Maze** (`/home/ale/Projects/maze`) - Discord cognitive bot. Imports: engine/core/gateway, behavior/identity, engine/intelligence, behavior/minotaur
- **Vico** (`/home/ale/Projects/vico`) - Legal automation platform. Imports: engine/core/maat

## Railway Deployment

Talos consists of two services that can be deployed individually on Railway:

### Services

| Service | Port | Description | railway.json |
|---------|------|-------------|-------------|
| talos-api | 8080 | CRUD REST API + auth + database | `apps/talos-api/railway.json` |
| talos-agentd | 8081 | Agentic runtime (LLM, tools, MCP) | `apps/talos-agentd/railway.json` |

### Required Environment Variables

Set these in Railway's dashboard for each service:

#### talos-api

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `JWT_SECRET` | Yes | — | Random 64+ char string for signing tokens |
| `DATABASE_URL` | Yes | — | PostgreSQL connection string (Railway plugin auto-provides this) |
| `ADMIN_PASSWORD` | Yes | — | Initial admin account password |
| `ADMIN_EMAIL` | No | admin@talos.local | Initial admin account email |
| `CORS_ORIGINS` | No | — | Comma-separated allowed origins (e.g., https://your-domain.com) |
| `DB_MAX_OPEN_CONNS` | No | 10 | Max database connections (Railway PG free tier: 10 max) |
| `DB_MAX_IDLE_CONNS` | No | 5 | Max idle database connections |

#### talos-agentd

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `TALOS_JWT_SECRET` | Yes | — | Must match talos-api's JWT_SECRET for token validation |
| `OPENROUTER_API_KEY` | See note | — | Required if using OpenRouter as LLM provider |
| `GEMINI_API_KEY` | See note | — | Required if using Google Gemini as LLM provider |
| `TALOS_DEFAULT_MODEL` | No | openai/gpt-4o | Default model for agent calls |
| `TALOS_DEFAULT_PROVIDER` | No | openrouter | Default provider name |
| `CORS_ORIGINS` | No | — | Comma-separated allowed origins for agent API |
| `SENTRY_DSN` | No | — | Sentry DSN for error tracking |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | No | — | OpenTelemetry OTLP gRPC endpoint |
| `ENV` | No | — | Deployment environment (production, staging, etc.) |

### PostgreSQL

Railway provides a PostgreSQL plugin. It auto-injects the `DATABASE_URL` environment variable. The free tier supports up to 10 simultaneous connections — our default pool size is set to 10 (`DB_MAX_OPEN_CONNS=10`) to match.

### Logging

Both services output structured JSON logs to stdout. Railway captures and indexes these automatically. Use Railway's log viewer to filter by log level, service, or search terms.

### Error Tracking

Set `SENTRY_DSN` to enable automatic error reporting to Sentry. All `slog.Error` level messages are forwarded to Sentry. Panics are recovered and reported.

### Observability

If you have an OpenTelemetry-compatible backend (e.g., Grafana, Honeycomb, Datadog), set `OTEL_EXPORTER_OTLP_ENDPOINT` and `OTEL_SERVICE_NAME`. Traces sample at 10% by default (configurable via the code exporter).

### Multi-Region / Replicas

Current limitations when running multiple replicas:
- **Rate limiting**: Per-instance (in-memory). Not distributed.
- **SSE events**: Per-instance (in-memory broker). Events on one pod don't reach clients on another.
- **Agent sessions**: In-memory in talos-agentd. Lost on restart, not shared across replicas.

For single-replica deployments, these are non-issues. For multi-replica, these features degrade gracefully (the agent still works; sessions are re-created on restart).

### Deploying

```bash
# Install Railway CLI
npm i -g @railway/cli

# Login
railway login

# Link project
railway link

# Deploy individual services
railway up --service talos-api --dockerfile apps/talos-api/Dockerfile
railway up --service talos-agentd --dockerfile apps/talos-agentd/Dockerfile
```

Each service's `railway.json` file (in its respective `apps/*/` directory) configures the build and deploy settings. Railway auto-detects these when using the dashboard GitHub integration.

### Secrets

Never commit secrets to git. Use Railway's environment variable dashboard. A `.env.example` file at the project root documents all available variables with descriptions.

## License

MIT License - see [LICENSE](LICENSE) for details.
