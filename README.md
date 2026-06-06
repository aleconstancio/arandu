# Thoth - Agentic Intelligence Handler

Thoth is a modular Go + Svelte platform for building LLM-powered agents. It provides shared libraries and components consumed by [Maze](https://github.com/aleconstancio/maze) (Discord cognitive bot) and [Vico](https://github.com/aleconstancio/vico) (legal automation).

## Architecture

```
                    ┌─────────────┐
                    │  thoth-web  │ (Svelte 5 dashboard)
                    └──────┬──────┘
                           │ HTTP/SSE
              ┌────────────┼────────────┐
              ▼            ▼            ▼
       ┌──────────┐ ┌───────────┐ ┌──────────┐
       │thoth-api │ │thoth-     │ │  Maze    │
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

thoth-api serves as the data/CRUD layer. thoth-agentd handles all AI workloads. Both share go-libs/. External consumers (Maze, Vico) connect to thoth-agentd for agentic capabilities.

## Prerequisites

- [Go](https://go.dev/dl/) 1.26+
- [Bun](https://bun.sh/) (JavaScript runtime & package manager)
- [Nix](https://nixos.org/) with [direnv](https://direnv.net/) (optional, for dev shell)
- [Docker](https://docs.docker.com/get-docker/) (optional, for containerized deployment)

## LLM Provider Setup

thoth-agentd requires an LLM provider. Set API keys as environment variables:

```bash
# OpenRouter (OpenAI-compatible — recommended)
export OPENROUTER_API_KEY=sk-or-v1-your-key-here

# Google Gemini
export GEMINI_API_KEY=AIzaSyYourKeyHere
```

Provider configuration can include multiple models per provider. See the [configuration reference](#thoth-agentd) for details.

## Quick Start

```bash
# Clone
git clone https://github.com/aleconstancio/thoth.git
cd thoth

# Install JS dependencies
bun install

# Run the dashboard
bun run dev:web

# Run the component docs
bun run dev:docs
```

If using Nix + direnv, the dev shell provides Go, Bun, and Node.js automatically.

## thoth-agentd

thoth-agentd is the agentic runtime daemon. It wires the agent pipeline, Maat context engine, LLM gateway, and MCP tool support into a long-running HTTP service.

### Running

```bash
# Using Docker Compose (includes PostgreSQL)
docker-compose up agentd

# Or directly (requires PostgreSQL)
task build
THOTH_JWT_SECRET=mysecret ./thoth-agentd
```

### Configuration

thoth-agentd reads from a JSON config file (`thoth-agentd.json`) or environment variables:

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
- `THOTH_JWT_SECRET` (required) — JWT signing key (must match JWT_SECRET in thoth-api)
- `THOTH_AGENT_PORT` (default 8081) — HTTP listen port
- `THOTH_DEFAULT_MODEL` (default openai/gpt-4o) — Default model
- `THOTH_DEFAULT_PROVIDER` (default openrouter) — Default provider
- `OPENROUTER_API_KEY` — OpenRouter API key
- `GEMINI_API_KEY` — Google Gemini API key
- `CORS_ORIGINS` — Comma-separated allowed CORS origins
- `SENTRY_DSN` — Sentry DSN for error tracking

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
task schema   # Generate JSON Schema for thoth-agentd config
thoth-agentd schema > schema.json   # Or run directly
```

## MCP (Model Context Protocol)

Thoth's gateway supports the Model Context Protocol for extending agent capabilities with external tools. MCP servers communicate via:

- **stdio**: Local command-line MCP servers (spawned as subprocesses)
- **HTTP**: Remote MCP servers via HTTP POST
- **SSE**: Remote MCP servers via Server-Sent Events

Configure MCP servers in `thoth-agentd.json`:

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
thoth/
├── apps/
│   ├── thoth-api/         # REST API server (chi router, JWT auth, RBAC, SSE)
│   └── thoth-agentd/      # Agentic runtime daemon (agent pipeline + LLM gateway)
├── go-libs/
│   ├── agent/             # 7-stage agent orchestration pipeline + LearningDispatcher
│   ├── auth/              # JWT + bcrypt password hashing
│   ├── db/                # Database connectivity and test helpers
│   ├── gateway/           # LLM gateway with tool-calling loop + FuncTool[T]
│   │   └── mcp/           # Model Context Protocol (MCP) adapter
│   ├── identity/          # Event-sourced participant identity
│   ├── intelligence/      # Keyword-based content classifier (27 categories)
│   ├── llm/               # LLM provider implementations
│   │   ├── openrouter/    # OpenRouter client (OpenAI-compatible)
│   │   ├── gemini/        # Google Gemini client
│   │   └── shared/        # Shared HTTP utilities + VCR test framework
│   ├── llmiface/          # Platform-agnostic LLM client interface + provider registry
│   ├── maat/              # Context engineering engine (MMU - 6-phase assembly)
│   ├── memory/            # Episodic/semantic memory management
│   ├── pack/              # Domain Pack loader (persona + tool + blueprint + eval)
│   ├── persona/           # Identity profiles + style overlays + resolver
│   ├── worker/            # Event-driven worker pattern
│   └── util/              # Shared utilities (SSE broker, tracing, middleware, etc.)
├── cmd/
│   └── thoth-pack/        # Domain Pack CLI (validate, dump, schema)
├── domains/               # Reference Domain Packs — discord-cognitive, customer-support, sales-assist, marketing-research
├── libs/ui/               # (extracted) bindrunes — Svelte 5 component library (see github.com/aleconstancio/bindrunes)
├── docs/                  # Design docs, architecture specs
└── templates/starter/     # Starter project template
```

## Go Libraries

| Library | Import Path | Description |
|---------|-------------|-------------|
| `agent` | `thoth/go-libs/agent` | Agentic pipeline orchestrator (ingest -> classify -> retrieve -> gate -> generate -> validate; learning is out-of-band via `LearningDispatcher` + `LearningExecutor`) |
| `gateway` | `thoth/go-libs/gateway` | `GatewayRepository`, `LLMClient`, `Messenger` interfaces + types |
| `identity` | `thoth/go-libs/identity` | Event-sourced `StanceEvent` projection -> `ParticipantProjection` |
| `intelligence` | `thoth/go-libs/intelligence` | `ClassifyDetailed()` + `AnalyzeTone()` - zero-dependency classification |
| `maat` | `thoth/go-libs/maat` | Budgeted context assembly: retrieve -> dedup -> allocate -> gate -> render |
| `pack` | `thoth/go-libs/pack` | Domain Pack loader — packs bundle personas, tools, blueprints, prompts, and evals as data (YAML + Markdown) so a new vertical ships without Go code |
| `persona` | `thoth/go-libs/persona` | Identity profiles, style overlays, adaptive memory, `Resolver` |
| `util/*` | `thoth/go-libs/util/*` | Shared utilities (timezone, env, ID gen, HTTP errors, middleware) |

## Frontend

`bindrunes` is a full-scaffold design system — 65 components + 22 utilities — organized into layers:

### Components
| Category | Components |
|----------|------------|
| Foundation | Button, Card, Input, Spinner, Skeleton, Badge, Progress, Kbd |
| Forms | Form, Select, Switch, Checkbox, Label |
| Feedback | Alert, StatusChip, MetricCard, EmptyState, ErrorBoundary, PageLoading, Suspense |
| Overlays | Dialog, DropdownMenu, Tooltip, Omnibar, Sheet, Popover, Popconfirm |
| Navigation | Tabs, DataTable, Pagination, SectionHeader, Accordion |
| Data | DataChart (Chart.js wrapper) |
| Input | FileUpload (drag-and-drop), RichTextEditor (ProseMirror markdown) |
| Dashboard | DashboardShell, DashboardShellRight, DashboardShellTopnav, DashboardShellSplit, NavMenu, Sidebar (13 components), ThemeToggle, ThemeBuilder |
| Auth | AppProvider, AuthGuard |

### Composables (Data Layer)
| Composable | Purpose |
|------------|---------|
| `createQuery` | Reactive data fetching with cache dedup, SWR, retry, polling, window focus refetch |
| `createMutation` | Mutation lifecycle (idle → loading → success/error) with callbacks |
| `createTable` | Reactive DataTable state: sorting, filtering, pagination, row selection |
| `invalidateQuery` | Mark cache stale, trigger background refetch |
| `setQueryData` | Direct cache injection for optimistic updates |

### Composables (Application)
| Composable | Purpose |
|------------|---------|
| `createForm` | Typesafe valibot form validation with touched/dirty tracking |
| `createWizard` | Multi-step form wizard with per-step validation |
| `createToast` | Typed svelte-sonner wrapper with action support |
| `createAuth` | Reactive token management with user/roles/permissions/tenantId |
| `createAccess` | RBAC access control with role/permission checking |
| `createI18n` | Reactive locale switching with interpolation |
| `createTheme` | Runtime theme switching with 7 built-in presets |
| `createThemeBuilder` | Generate full OKLCH theme from partial palette |
| `extendTheme` | Inherit from preset and override specific tokens |
| `createApiClient` | Typed fetch wrapper with Bearer auth |
| `createStorage` | Typed localStorage with prefix scoping |
| `createEnv` | Typed env var accessor |
| `useChartTheme` | Read CSS tokens for Chart.js theming |
| `RealtimeClient` | SSE client with reconnection + gap detection |

Full API reference: [bindrunes README](https://github.com/aleconstancio/bindrunes/blob/main/README.md)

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

# Format all Go + JS code
task format

# Generate JSON schema for thoth-agentd config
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
task test -- ./go-libs/agent/...

# JS tests (in bindrunes repo)
cd libs/ui && npx vitest run
```

## Docker

```bash
# Start all services
docker-compose up --build

# Start individual services
docker-compose up postgres api
docker-compose up agentd
docker-compose up web

# Reset database
docker-compose down -v postgres
docker-compose up -d postgres
```

Services: `postgres` (port 5432), `api` (port 8080), `agentd` (port 8081), `web` (port 80).

## Consumers

- **Maze** (`/home/ale/Projects/maze`) - Discord cognitive bot. Imports: gateway, identity, intelligence, persona, util/timeutil
- **Vico** (`/home/ale/Projects/vico`) - Legal automation platform. Imports: maat, util/middleware

## Railway Deployment

Thoth consists of three services that can be deployed individually on Railway:

### Services

| Service | Port | Description | railway.json |
|---------|------|-------------|-------------|
| thoth-api | 8080 | CRUD REST API + auth + database | `apps/thoth-api/railway.json` |
| thoth-agentd | 8081 | Agentic runtime (LLM, tools, MCP) | `apps/thoth-agentd/railway.json` |
| thoth-web | 3000 | Svelte 5 dashboard | `apps/thoth-web/railway.json` |

### Required Environment Variables

Set these in Railway's dashboard for each service:

#### thoth-api

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `JWT_SECRET` | Yes | — | Random 64+ char string for signing tokens |
| `DATABASE_URL` | Yes | — | PostgreSQL connection string (Railway plugin auto-provides this) |
| `ADMIN_PASSWORD` | Yes | — | Initial admin account password |
| `ADMIN_EMAIL` | No | admin@thoth.local | Initial admin account email |
| `CORS_ORIGINS` | No | — | Comma-separated allowed origins (e.g., https://your-domain.com) |
| `DB_MAX_OPEN_CONNS` | No | 10 | Max database connections (Railway PG free tier: 10 max) |
| `DB_MAX_IDLE_CONNS` | No | 5 | Max idle database connections |

#### thoth-agentd

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `THOTH_JWT_SECRET` | Yes | — | Must match thoth-api's JWT_SECRET for token validation |
| `OPENROUTER_API_KEY` | See note | — | Required if using OpenRouter as LLM provider |
| `GEMINI_API_KEY` | See note | — | Required if using Google Gemini as LLM provider |
| `THOTH_DEFAULT_MODEL` | No | openai/gpt-4o | Default model for agent calls |
| `THOTH_DEFAULT_PROVIDER` | No | openrouter | Default provider name |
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
- **Agent sessions**: In-memory in thoth-agentd. Lost on restart, not shared across replicas.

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
railway up --service thoth-api --dockerfile apps/thoth-api/Dockerfile
railway up --service thoth-agentd --dockerfile apps/thoth-agentd/Dockerfile
railway up --service thoth-web
```

Each service's `railway.json` file (in its respective `apps/*/` directory) configures the build and deploy settings. Railway auto-detects these when using the dashboard GitHub integration.

### Secrets

Never commit secrets to git. Use Railway's environment variable dashboard. A `.env.example` file at the project root documents all available variables with descriptions.

## License

MIT License - see [LICENSE](LICENSE) for details.
