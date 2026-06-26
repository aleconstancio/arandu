# Talos Architecture

> The Go framework for building production-ready AI agents.

## Overview

Talos is a modular Go framework for building AI agents. It provides a 7-stage pipeline architecture, context engineering, memory systems, tool integration, and MCP support.

## System Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              Talos Framework                                │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐             │
│  │  Agent Pipeline  │  │ Context Engine  │  │  Memory System  │             │
│  │  ─────────────── │  │  ────────────── │  │  ────────────  │             │
│  │  7-stage         │  │  Budgeted       │  │  Episodic      │             │
│  │  orchestration   │  │  assembly       │  │  Semantic      │             │
│  └────────┬────────┘  └────────┬────────┘  └────────┬────────┘             │
│           │                    │                     │                      │
│           └────────────────────┼─────────────────────┘                      │
│                                │                                            │
│  ┌─────────────────────────────┼─────────────────────────────┐              │
│  │                        LLM Gateway                        │              │
│  │  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐  │              │
│  │  │ OpenRouter│  │  Gemini  │  │   MCP    │  │  Tools   │  │              │
│  │  └──────────┘  └──────────┘  └──────────┘  └──────────┘  │              │
│  └───────────────────────────────────────────────────────────┘              │
│                                                                             │
│  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐             │
│  │    Learning     │  │   Compliance    │  │   Orchestration │             │
│  │  ─────────────  │  │  ─────────────  │  │  ────────────── │             │
│  │  Background     │  │  PII            │  │  Multi-agent    │             │
│  │  adaptation     │  │  anonymization  │  │  swarm          │             │
│  └─────────────────┘  └─────────────────┘  └─────────────────┘             │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

## Package Structure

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
├── security/               # Supply chain verification
├── examples/               # Working examples
└── docs/                   # Documentation
```

## Core Components

### Agent Pipeline

The agent pipeline is a 7-stage orchestrator that processes messages through a series of stages:

```
Input → Ingest → Classify → Retrieve → Persona → Gate → Generate → Validate → Output
```

Each stage is optional (nil = skip) and can be customized via functional options.

### Context Engine (Maat)

The context engine assembles the prompt by:
1. **Retrieving** relevant items from memory and context
2. **Deduplicating** similar content
3. **Allocating** token budgets across layers
4. **Gating** content through compliance checks
5. **Rendering** the final prompt

### Memory System

The memory system provides:
- **Episodic Memory** — Conversation history and observations
- **Semantic Memory** — Facts and knowledge extracted from conversations
- **Consolidation** — Merging related memories by topic
- **Decay** — Time-based relevance reduction
- **Vector Recall** — Semantic similarity search

### LLM Gateway

The gateway provides a unified interface to LLM providers:
- **Provider Registry** — Runtime provider selection
- **Tool Calling** — Automatic tool execution during generation
- **MCP Integration** — External tool servers via stdio, HTTP, or SSE
- **Cost Tracking** — Token usage and budget management

### Learning Pipeline

The learning pipeline processes conversation outcomes into stored memories, stance events, and persona adjustments that feed back into future context assembly.

## Dependency Chain

```
talos (SDK — wires everything together)
  │
  ├── engine/core/tool (canonical Tool interface)
  │     ↑
  ├── engine/core/agent/tools (tool implementations)
  │     ↑
  ├── engine/core/gateway (uses tool, adds LLM integration)
  │     ↑
  ├── engine/core/agent (orchestrates pipeline)
  │     ↑
  ├── engine/core/maat (context engineering)
  │
  ├── engine/intelligence (independent classifier)
  ├── engine/memory (independent memory)
  ├── engine/providers/* (LLM + social providers)
  ├── behavior/identity (independent event sourcing)
  ├── behavior/minotaur (persona resolver)
  ├── behavior/session (session management)
  ├── behavior/learning (learning pipeline)
  └── extensions/* (extensions)
```

## API Reference

### HTTP Endpoints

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

### Go Library

```go
// Create server
srv := talos.NewServer(
    talos.WithOpenRouter(apiKey),
    talos.WithDefaults(),
)

// Chat
resp, err := srv.Chat(ctx, talos.ChatRequest{
    Message: "hello",
})

// Stream
stream, err := srv.Stream(ctx, talos.ChatRequest{
    Message: "hello",
})
for event := range stream {
    fmt.Print(event.Data)
}
```

## Configuration

### Functional Options

```go
srv := talos.NewServer(
    // LLM
    talos.WithOpenRouter(apiKey),
    talos.WithModel("openai/gpt-4o"),

    // Auth
    talos.WithAuth(jwtSecret),
    talos.WithDatabase(postgresURL),

    // Features
    talos.WithLearning(),
    talos.WithCompliance("lgpd"),
    talos.WithMCP("filesystem", talos.MCPConfig{...}),

    // Multi-agent
    talos.WithOrchestrator(orchestrator),

    // Cost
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

## Error Handling

Sentinel errors are used for programmatic error handling:

```go
if errors.Is(err, session.ErrSessionNotFound) {
    // handle missing session
}

if errors.Is(err, gateway.ErrToolNotFound) {
    // handle missing tool
}

if errors.Is(err, agent.ErrStageTimeout) {
    // handle stage timeout
}
```

## Testing

```bash
# Run all tests
go test ./...

# Run specific package
go test ./engine/core/agent/...

# Run with race detection
go test -race ./...
```

## License

MIT License — see [LICENSE](../LICENSE) for details.
