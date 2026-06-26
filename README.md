# Talos

> The Go framework for building production-ready AI agents.

[![Go 1.26+](https://img.shields.io/badge/Go-1.26+-00ADD8?style=flat&logo=go)](https://go.dev)
[![Version](https://img.shields.io/badge/version-1.0.0-green.svg)](CHANGELOG.md)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Talos is a batteries-included Go framework for building, deploying, and scaling AI agents. It provides a 7-stage pipeline architecture, context engineering, memory systems, tool integration, and MCP support — everything you need to ship agentic applications.

```go
import "github.com/aleconstancio/talos"

srv := talos.NewServer(
    talos.WithOpenRouter(os.Getenv("OPENROUTER_API_KEY")),
    talos.WithDefaults(),
)
srv.Run(ctx)
```

## Features

- **7-Stage Agent Pipeline** — Ingest → Classify → Retrieve → Persona → Gate → Generate → Validate
- **Context Engineering** — Budgeted assembly with deduplication, compliance gates, and Blueprint DSL
- **Memory System** — Episodic and semantic memory with consolidation, decay, and vector recall
- **Multi-Provider LLM** — OpenRouter, Gemini, and extensible provider registry
- **MCP Support** — stdio, HTTP, and SSE transports for external tool integration
- **Learning Pipeline** — Background learning with stance events and persona adaptation
- **Domain Packs** — YAML-based agent configuration for verticals (support, sales, marketing)
- **Multi-Agent Orchestration** — Swarm-based orchestration with voting merge strategies
- **Production Ready** — JWT auth, RBAC, SSE streaming, health checks, OpenTelemetry

## Quick Start

```bash
# Clone
git clone https://github.com/aleconstancio/talos.git
cd talos

# Run the example
export OPENROUTER_API_KEY=sk-or-v1-your-key
go run examples/simple-agent/main.go
```

### Minimal Agent

```go
package main

import (
    "context"
    "log"
    "os"

    "github.com/aleconstancio/talos"
)

func main() {
    srv := talos.NewServer(
        talos.WithOpenRouter(os.Getenv("OPENROUTER_API_KEY")),
        talos.WithModel("openai/gpt-4o"),
        talos.WithDefaults(),
    )
    if err := srv.Run(context.Background()); err != nil {
        log.Fatal(err)
    }
}
```

### HTTP Server

```go
srv := talos.NewServer(
    talos.WithPort("8080"),
    talos.WithOpenRouter(os.Getenv("OPENROUTER_API_KEY")),
    talos.WithAuth(os.Getenv("JWT_SECRET")),
    talos.WithDatabase(os.Getenv("DATABASE_URL")),
    talos.WithDefaults(),
)
srv.Run(ctx)
```

### Library Mode

```go
srv := talos.NewServer(
    talos.WithOpenRouter(os.Getenv("OPENROUTER_API_KEY")),
    talos.WithDefaults(),
)

// Use directly in your code
resp, err := srv.Chat(ctx, talos.ChatRequest{
    Message: "Analyze this contract for risks",
})
```

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                        Talos SDK                            │
├─────────────────────────────────────────────────────────────┤
│  Agent Pipeline  │  Context Engine  │  Memory System        │
│  ─────────────── │  ──────────────  │  ────────────         │
│  Ingest          │  Retrieve        │  Episodic             │
│  Classify        │  Dedup           │  Semantic             │
│  Retrieve        │  Allocate        │  Consolidation        │
│  Persona         │  Gate            │  Vector Recall        │
│  Gate            │  Render          │                       │
│  Generate        │                  │                       │
│  Validate        │                  │                       │
├─────────────────────────────────────────────────────────────┤
│  LLM Gateway  │  Tool System  │  MCP Adapter  │  Learning  │
├─────────────────────────────────────────────────────────────┤
│                    Provider Layer                            │
│  OpenRouter  │  Gemini  │  Bluesky  │  Telegram  │  Twitter  │
└─────────────────────────────────────────────────────────────┘
```

## Configuration

### Functional Options

```go
srv := talos.NewServer(
    // LLM Providers
    talos.WithOpenRouter(apiKey),
    talos.WithGemini(apiKey),
    talos.WithModel("openai/gpt-4o"),

    // Authentication
    talos.WithAuth(jwtSecret),
    talos.WithDatabase(postgresURL),

    // Context & Memory
    talos.WithLearning(),
    talos.WithCompliance("lgpd"),

    // Tools & MCP
    talos.WithMCP("filesystem", talos.MCPConfig{
        Type:    "stdio",
        Command: "node",
        Args:    []string{"/path/to/server.js"},
    }),
    talos.WithBuiltinTools(tools...),

    // Multi-Agent
    talos.WithOrchestrator(orchestrator),

    // Cost Control
    talos.WithCostTracker(tracker),
    talos.WithBudgetLimit(100.0, "daily"),
)
```

### Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `OPENROUTER_API_KEY` | — | OpenRouter API key |
| `GEMINI_API_KEY` | — | Google Gemini API key |
| `TALOS_DEFAULT_MODEL` | `openai/gpt-4o` | Default LLM model |
| `TALOS_JWT_SECRET` | — | JWT signing key |
| `DATABASE_URL` | — | PostgreSQL connection string |
| `TALOS_AGENT_PORT` | `8081` | HTTP listen port |

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/health` | Health check (`?deep=true` for deps) |
| `POST` | `/api/v1/agent/chat` | Send message, get response |
| `GET` | `/api/v1/agent/chat/{id}/stream` | SSE streaming |
| `GET` | `/api/v1/agent/sessions` | List sessions |
| `GET` | `/api/v1/agent/sessions/{id}` | Get session |
| `POST` | `/api/v1/agent/tools/register` | Register tool |
| `GET` | `/api/v1/agent/tools` | List tools |
| `DELETE` | `/api/v1/agent/tools/{name}` | Unregister tool |

> **Note:** New `/v1/agents/{agent_id}/` routes are available for multi-agent deployments. See [OpenAPI spec](docs/openapi.yaml) for details.

## Repository Structure

```
talos/
├── engine/
│   ├── core/
│   │   ├── agent/          # 7-stage pipeline orchestrator
│   │   ├── gateway/        # LLM gateway + tool system + MCP
│   │   ├── maat/           # Context engineering engine
│   │   ├── compliance/     # Compliance interfaces
│   │   ├── persona/        # Persona interfaces
│   │   └── tool/           # Tool adapter and registry
│   ├── intelligence/       # Content classifier (27 categories)
│   ├── memory/             # Episodic/semantic memory
│   └── providers/          # LLM + social providers
├── behavior/
│   ├── identity/           # Event-sourced identity
│   ├── learning/           # Learning pipeline
│   ├── minotaur/           # Persona resolver
│   └── session/            # Session management
├── extensions/
│   ├── compliance/         # PII anonymization
│   ├── packs/              # Domain Pack loader
│   └── video/              # Video processing
├── talos/                  # SDK package (server + library)
├── apps/
│   ├── talos-api/          # REST API server
│   └── talos-agentd/       # Agentic runtime daemon
├── cmd/
│   ├── talos/              # Main CLI
│   └── talos-pack/         # Pack CLI
├── examples/               # Working examples
└── docs/                   # Documentation
```

## Development

```bash
# Build
go build ./...

# Test
go test ./...

# Lint
golangci-lint run

# Run with Docker Compose
docker-compose up
```

## Deployment

### Docker Compose

```bash
docker-compose up --build
```

Services: `postgres` (5432), `api` (8080), `agentd` (8081)

### Railway

```bash
railway up --service talos-api --dockerfile apps/talos-api/Dockerfile
railway up --service talos-agentd --dockerfile apps/talos-agentd/Dockerfile
```

## Consumers

- **[Maze](https://github.com/aleconstancio/maze)** — Discord cognitive bot
- **[Vico](https://github.com/aleconstancio/vico)** — Legal automation platform

## Documentation

- [Architecture](docs/architecture.md) — System design and package structure
- [Backend](docs/backend.md) — Go packages and patterns
- [OpenAPI](docs/openapi.yaml) — API specification
- [Changelog](CHANGELOG.md) — Version history and changes

## License

MIT License — see [LICENSE](LICENSE) for details.
