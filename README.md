# Arandu

> The Go framework for building production-ready AI agents.

[![Go 1.26+](https://img.shields.io/badge/Go-1.26+-00ADD8?style=flat&logo=go)](https://go.dev)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Arandu is a batteries-included Go framework for building, deploying, and scaling AI agents. It provides a pipeline architecture, context engineering, memory systems, tool integration, and MCP support — everything you need to ship agentic applications.

## Quick Start

```bash
go get github.com/urupedev/arandu/v2/arandu
```

```go
package main

import (
	"context"
	"log"
	"os"

	"github.com/urupedev/arandu/v2/arandu"
)

func main() {
	srv := arandu.NewServer(
		arandu.WithOpenRouter(os.Getenv("OPENROUTER_API_KEY")),
	)
	if err := srv.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
```

## Features

- **Agent Pipeline** — Multi-stage pipeline with ingest, retrieval, persona, gate, and generate phases
- **Context Engineering** — Budgeted assembly with deduplication, compliance gates, and prompt rendering
- **Memory System** — Episodic and semantic memory with consolidation, decay, and vector recall
- **Multi-Provider LLM** — OpenRouter, Gemini, and extensible provider registry
- **MCP Support** — stdio, HTTP, and SSE transports for external tool integration
- **Built-in Tools** — Bash, file read/write/edit, glob, grep, diagnostics, and todo
- **Learning Pipeline** — Background learning with stance events and persona adaptation
- **Domain Packs** — YAML-based agent configuration for verticals (support, sales, marketing)
- **Multi-Agent Orchestration** — Swarm-based orchestration with voting merge strategies
- **Production Ready** — JWT auth, RBAC, SSE streaming, health checks, OpenTelemetry

## Usage

### As a Go Library

```go
srv := arandu.NewServer(
	arandu.WithOpenRouter(os.Getenv("OPENROUTER_API_KEY")),
)

resp, err := srv.Chat(ctx, arandu.ChatRequest{
	Message: "Analyze this contract for risks",
})
// resp.SessionID, resp.Reply
```

### Streaming

```go
events, err := srv.Stream(ctx, "", "What is the capital of France?")
if err != nil {
	log.Fatal(err)
}

for event := range events {
	switch event.Type {
	case "chunk":
		fmt.Print(event.Content)
	case "done":
		fmt.Println("\n--- Stream complete ---")
	case "error":
		log.Fatalf("stream error: %s", event.Content)
	}
}
```

### HTTP Server

```go
srv := arandu.NewServer(
	arandu.WithPort(8080),
	arandu.WithOpenRouter(os.Getenv("OPENROUTER_API_KEY")),
	arandu.WithAuth(os.Getenv("JWT_SECRET")),
	arandu.WithDatabase(os.Getenv("DATABASE_URL")),
)
srv.Run(ctx)
```

### MCP Server

```go
registry := gateway.NewToolRegistry(slog.Default())

registry.Register(gateway.NewFuncTool[WeatherInput](
	"get_weather",
	"Get current weather for a city",
	func(ctx context.Context, input WeatherInput) (any, error) {
		return map[string]any{"city": input.City, "temperature": 22}, nil
	},
))

server := gateway.NewMCPServer(registry)
server.ServeStdio(ctx)
```

## Configuration

### Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `ARANDU_PORT` | `8081` | HTTP listen port |
| `ARANDU_MODEL` | `openai/gpt-4o` | Default LLM model |
| `ARANDU_DEFAULT_PROVIDER` | `openrouter` | Default provider name |
| `ARANDU_DATABASE_URL` | — | PostgreSQL connection string |
| `ARANDU_JWT_SECRET` | — | JWT signing key |
| `ARANDU_DEBUG` | `false` | Enable debug logging |
| `OPENROUTER_API_KEY` | — | OpenRouter API key |
| `GEMINI_API_KEY` | — | Google Gemini API key |

### YAML Config

```yaml
port: 8080
default_model: openai/gpt-4o
default_provider: openrouter
database_url: postgres://localhost:5432/arandu
jwt_secret: your-secret
debug: true

providers:
  openrouter:
    type: openai-compat
    base_url: https://openrouter.ai/api/v1
    api_key: ${OPENROUTER_API_KEY}

mcp:
  filesystem:
    type: stdio
    command: node
    args: ["/path/to/server.js"]
```

### Functional Options

| Option | Description |
|--------|-------------|
| `WithPort(int)` | HTTP listen port |
| `WithModel(string)` | Default LLM model |
| `WithOpenRouter(string)` | Configure OpenRouter provider |
| `WithGemini(string)` | Configure Gemini provider |
| `WithProvider(string, ProviderConfig)` | Add a custom LLM provider |
| `WithAuth(string)` | Enable JWT authentication |
| `WithDatabase(string)` | PostgreSQL connection URL |
| `WithPack(string)` | Domain Pack path |
| `WithMCP(string, MCPConfig)` | Add an MCP server |
| `WithBuiltinTools(...)` | Enable built-in agent tools |
| `WithOrchestrator(...)` | Multi-agent orchestrator |
| `WithCostTracker(...)` | Cost tracking system |
| `WithBudgetLimit(float64, time.Duration)` | Spending limit |
| `WithCompliance(string)` | PII anonymization profile |
| `WithLearning()` | Background learning system |
| `WithAutoCompact(...)` | Automatic session compaction |
| `WithApprovalGate(...)` | Human-in-the-loop approval |
| `WithPermissionMode(...)` | Tool execution permission mode |
| `WithDebug()` | Debug logging |

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                        Arandu SDK                            │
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
│  OpenRouter  │  Gemini  │  Bluesky  │  Telegram             │
└─────────────────────────────────────────────────────────────┘
```

See [docs/architecture.md](docs/architecture.md) for the full system design.

## Built-in Tools

| Tool | Description |
|------|-------------|
| `bash` | Execute shell commands |
| `read_file` | Read file contents |
| `write_file` | Write file contents |
| `edit_file` | Edit file with string replacement |
| `glob` | Find files by pattern |
| `grep` | Search file contents |
| `diagnostics` | LSP-based code diagnostics |
| `todo` | Task list management |

## Multi-Agent Orchestration

Arandu supports multi-agent orchestration via swarm-based coordination with voting merge strategies:

```go
swarm := orchestrate.NewSwarmOrchestrator(orchestrate.VotingMerge(), slog.Default())
swarm.AddAgent("researcher", researcherAgent)
swarm.AddAgent("writer", writerAgent)

srv := arandu.NewServer(
	arandu.WithOpenRouter(os.Getenv("OPENROUTER_API_KEY")),
	arandu.WithOrchestrator(swarm),
)
```

## Domain Packs

Domain Packs are YAML-based configurations that define agent personas, tools, and behavior for specific verticals:

```go
srv := arandu.NewServer(
	arandu.WithOpenRouter(os.Getenv("OPENROUTER_API_KEY")),
	arandu.WithPack("./pack"),
)
```

See [extensions/packs/](extensions/packs/) for the pack loader implementation.

## Examples

- [simple-agent](examples/simple-agent/) — Minimal agent with OpenRouter
- [streaming-agent](examples/streaming-agent/) — Streaming responses with `Stream()`
- [mcp-server](examples/mcp-server/) — Custom MCP tool server

## CLI

The `arandu` CLI provides commands for managing agents and packs:

```bash
# Build
go build -o arandu ./cmd/arandu

# Pack management
go build -o arandu-pack ./cmd/arandu-pack
```

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/health` | Health check (`?deep=true` for deps) |
| `POST` | `/api/v1/agent/chat` | Send message, get response |
| `GET` | `/api/v1/agent/chat/{id}/stream` | SSE streaming |
| `GET` | `/api/v1/agent/sessions` | List sessions |
| `GET` | `/api/v1/agent/sessions/{id}` | Get session |

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for development setup, code style, and pull request guidelines.

## Consumers

- **[Núcleo (old)](https://github.com/aleconstancio/maze)** — Discord cognitive bot
- **[Vico](https://github.com/aleconstancio/vico)** — Legal automation platform

## License

MIT License — see [LICENSE](LICENSE) for details.
