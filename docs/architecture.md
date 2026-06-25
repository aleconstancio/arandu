# Talos Architecture

> Single-module Go project structure, shared packages, applications.

## Top-Level

```
talos/
├── talos/                    # SDK package — Go library + HTTP server framework
├── engine/
│   ├── core/
│   │   ├── agent/            # 7-stage pipeline orchestrator + LearningDispatcher
│   │   ├── compliance/       # PII anonymization + grounding validation
│   │   ├── gateway/          # LLM gateway + tool system + MCP
│   │   ├── maat/             # MMU / context engineering engine (Blueprint DSL)
│   │   ├── persona/          # Persona resolution and style overlays
│   │   └── tool/             # Canonical Tool interface and adapters
│   ├── intelligence/         # Content classifier (27 categories)
│   ├── memory/               # Episodic/semantic memory (providers, compilers, recall)
│   └── providers/
│       ├── llmiface/         # Platform-agnostic LLM interface + provider registry
│       ├── openrouter/       # OpenRouter (OpenAI-compat) client
│       ├── gemini/           # Google Gemini client
│       ├── bluesky/          # Bluesky client
│       ├── telegram/         # Telegram client
│       ├── twitter/          # Twitter client
│       ├── socialiface/      # Social media interface abstraction
│       └── shared/           # Shared HTTP utils + retry + error sentinels
├── behavior/
│   ├── identity/             # Event-sourced participant identity
│   ├── learning/             # Learning pipeline (DefaultLearningExecutor)
│   ├── minotaur/             # Identity persona resolver
│   └── session/              # Session management (memory + Postgres stores)
├── extensions/
│   ├── compliance/           # PII anonymization + grounding validation
│   ├── packs/                # Domain Pack loader + validation + eval harness
│   │   ├── eval/             # Pack evaluation harness
│   │   └── reference/        # Reference domain packs (customer-support, discord-cognitive, marketing-research, sales-assist)
│   └── video/                # Video processing utilities
├── apps/
│   ├── talos-api/            # REST API server (chi router, JWT auth, RBAC, SSE)
│   └── talos-agentd/         # Agentic runtime daemon (agent pipeline + LLM gateway)
├── cmd/
│   ├── talos/                # Main binary
│   └── talos-pack/           # Domain Pack CLI (validate, dump, schema)
├── examples/                 # Example projects (mcp-server, simple-agent, streaming-agent)
├── security/                 # Security verification utilities
├── templates/starter/        # Starter project template
├── docs/                     # Architecture docs, specs, plans
├── Taskfile.yaml             # Canonical build system
├── Makefile                  # Build commands
├── docker-compose.yml        # 3 services (postgres, api, agentd)
├── biome.json                # JS/TS linting
└── flake.nix                 # Nix dev shell
```

## talos/ SDK Package

The `talos/` package is the primary SDK for building AI agent applications. It provides a complete server framework with HTTP endpoints, Go library interfaces, and extensible middleware.

### Server

The `Server` struct is the main entry point. It can run as:

- **HTTP server** — Exposes REST API endpoints for chat, streaming, sessions, and more
- **Go library** — Use `Chat()` and `Stream()` methods directly for in-process integration

```go
import "github.com/aleconstancio/talos"

srv := talos.NewServer(
    talos.WithOpenRouter(apiKey),
    talos.WithModel("openai/gpt-4o"),
    talos.WithDefaults(),
)

// HTTP server mode
err := srv.Run(ctx)

// Or library mode
resp, err := srv.Chat(ctx, talos.ChatRequest{Message: "hello"})
```

### Configuration

Configuration is handled via functional options:

| Option | Purpose |
|--------|---------|
| `WithPort(port)` | HTTP listen port (default 8081) |
| `WithModel(model)` | Default LLM model |
| `WithProvider(name, cfg)` | Add LLM provider |
| `WithOpenRouter(apiKey)` | Configure OpenRouter |
| `WithGemini(apiKey)` | Configure Google Gemini |
| `WithPack(path)` | Load Domain Pack at startup |
| `WithDatabase(url)` | PostgreSQL connection URL |
| `WithAuth(secret)` | Enable JWT authentication |
| `WithSessionMaxAge(d)` | Session expiration duration |
| `WithSessionMaxTurns(n)` | Max turns before FIFO eviction |
| `WithMCP(name, cfg)` | Add MCP server |
| `WithBuiltinTools(tools...)` | Enable built-in agent tools |
| `WithLearning()` | Enable background learning system |
| `WithCompliance(profile)` | PII anonymization (lgpd, vico) |
| `WithOrchestrator(orch)` | Multi-agent orchestrator |
| `WithCostTracker(tracker)` | Cost tracking system |
| `WithBudgetLimit(cost, period)` | Spending limit |
| `WithPermissionMode(mode)` | Tool execution permissions |
| `WithDomainRoutes(routers...)` | Domain-specific route registrars |

### Configuration Loading

```go
// From YAML file
cfg, err := talos.Load("config.yaml")

// From environment variables
cfg := talos.LoadFromEnv()

srv := talos.NewServer(talos.WithConfig(cfg))
```

### HTTP Endpoints

When running as an HTTP server, the following endpoints are exposed:

| Endpoint | Method | Description |
|----------|--------|-------------|
| `GET /health` | GET | Health check (`?deep=true` for dependency checks) |
| `POST /api/v1/agent/chat` | POST | Send message and get response |
| `GET /api/v1/agent/chat/{id}/stream` | GET | SSE streaming for chat |
| `GET /api/v1/agent/sessions` | GET | List sessions |
| `GET /api/v1/agent/sessions/{id}` | GET | Get session details |
| `GET /api/v1/agent/costs` | GET | Cost information (if cost tracker enabled) |
| `GET /api/v1/agent/costs/budget` | GET | Budget status (if budget limit set) |
| `POST /api/v1/agent/orchestrate` | POST | Multi-agent orchestration (if orchestrator enabled) |
| `POST /api/v1/agent/orchestrate/stream` | POST | SSE streaming for multi-agent orchestration |
| `POST /api/v1/agent/policy/evaluate` | POST | Policy evaluation (if policy service enabled) |
| `GET /api/v1/agent/mode` | GET | Get agent mode (if mode service enabled) |
| `POST /api/v1/agent/mode` | POST | Set agent mode |
| `GET /api/v1/agent/skills` | GET | List skills (if skill service enabled) |
| `GET /api/v1/agent/skills/{name}` | GET | Get skill details |
| `GET /api/v1/agent/references` | GET | List references (if reference service enabled) |
| `POST /api/v1/agent/references` | POST | Add reference |
| `POST /api/v1/agent/share` | POST | Share conversation (if share service enabled) |
| `GET /api/v1/shared/{id}` | GET | Get shared conversation |
| `GET /api/v1/agent/questions` | GET | List questions (if question service enabled) |
| `POST /api/v1/agent/questions/{id}/reply` | POST | Reply to question |
| `POST /api/v1/acp` | POST | Agent Communication Protocol (if ACP service enabled) |

### DomainRouter Interface

Products implement `DomainRouter` to register their routes with the framework:

```go
type DomainRouter interface {
    RegisterRoutes(mux *http.ServeMux, db *sql.DB)
}

// Usage
srv := talos.NewServer(
    talos.WithDomainRoutes(&MyProductRouter{}),
)
```

## Package Dependency Chain

```
talos (SDK package — wires everything together)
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
  ├── extensions/* (extensions)
  └── util/* (foundation utilities)
```

## Cross-Project Consumers

| Consumer | Imports |
|----------|---------|
| vico | engine/core/tool, engine/core/agent, engine/core/gateway, engine/core/maat |
| maze | engine/core/gateway, behavior/identity, engine/intelligence, behavior/minotaur |
| talos SDK | All engine, behavior, and extension packages |

## Package Overview

### talos/ (SDK)
- Server framework for AI agent applications
- HTTP server + Go library interfaces
- Functional options configuration pattern
- DomainRouter interface for product extensibility
- Built-in middleware (auth, logging, request ID)

### engine/core/
- `tool/` - Canonical Tool interface and adapters
- `agent/` - Agent orchestration pipeline (7-stage)
- `gateway/` - LLM gateway and tool execution
- `maat/` - Context engineering and assembly (Blueprint DSL)
- `persona/` - Persona resolution and style overlays
- `compliance/` - PII anonymization and grounding validation

### engine/intelligence/
- Content classifier (27 categories)

### engine/memory/
- Episodic/semantic memory (providers, compilers, recall)
- Vector store support for semantic recall
- Consolidation and decay strategies

### engine/providers/
- `llmiface/` - Platform-agnostic LLM interface + provider registry
- `openrouter/` - OpenRouter (OpenAI-compat) client
- `gemini/` - Google Gemini client
- `bluesky/` - Bluesky client
- `telegram/` - Telegram client
- `twitter/` - Twitter client
- `socialiface/` - Social media interface abstraction
- `shared/` - Shared HTTP utils + retry + error sentinels

### behavior/
- `identity/` - Event-sourced participant identity
- `minotaur/` - Identity persona resolver
- `learning/` - Learning pipeline (DefaultLearningExecutor)
- `session/` - Session management (memory + Postgres stores)

### extensions/
- `compliance/` - PII anonymization and grounding validation
- `packs/` - Domain Pack loader and validation
- `video/` - Video processing utilities

## Learning System & Feedback Loop

The learning system enables adaptive behavior by processing conversation outcomes into stored memories, stance events, and persona adjustments that feed back into future context assembly.

### Architecture

```
Agent Pipeline (Run)
  │
  ├──→ TurnResult.Learning (populated automatically by pipeline)
  │         │
  │         ▼
  │    LearningDispatcher.Dispatch()
  │         │
  │         ▼ (background goroutine)
  │    LearningExecutor.Execute()
  │         │
  │         ├──→ ObservationPipeline
  │         │         │
  │         │         ├── Segmenter.Segment()  → []Segment
  │         │         ├── Compiler.Compile()   → MemoryUnit
  │         │         └── MemoryProvider.Store()
  │         │
  │         ├──→ StanceExtractor
  │         │         │
  │         │         └── StanceEventStore.Append()
  │         │
  │         └──→ PersonaAdapter
  │                   │
  │                   └── PersonaMemoryStore.Update()
  │
  └──→ MemoryRetriever (engine/core/maat layer)
            │
            └── MemoryProvider.Recall() → context assembly via engine/core/maat.Engine
```

### Key Components

| Component | Package | Purpose |
|-----------|---------|---------|
| `LearningExecutor` | `engine/core/agent` | Interface for processing learning results |
| `DefaultLearningExecutor` | `behavior/learning` | Orchestrates memory, stance, persona adaptation |
| `LearningDispatcher` | `engine/core/agent` | Background goroutine launcher for learning |
| `MemoryRetriever` | `engine/core/maat` | Bridges memory into context assembly as a Blueprint layer |
| `SalienceConsolidator` | `engine/memory` | Merges related memory units |
| `TimeSegmenter` | `engine/memory` | Groups observations by time windows |

### Data Flow

1. **Pipeline produces `LearningResult`** — After generation, the pipeline populates `TurnResult.Learning` with classification, stance updates, and learning summary from the generator output
2. **Dispatcher sends to background** — `LearningDispatcher.Dispatch()` spawns a goroutine with detached context
3. **Executor processes observations** — Converts `LearningResult` to `[]Observation`, runs through segment → compile → store pipeline
4. **Stance extraction** — Observations with source "stance_update" become `StanceEvent` writes
5. **Persona adaptation** — Observations with source "persona_adjust" update `AdaptivePersonaMemory`
6. **Consolidation** — Background loop periodically merges related episodic memories by topic
7. **Recall integration** — `engine/core/maat.MemoryRetriever` retrieves stored memories as a Blueprint layer in context assembly (the feedback loop)

### Consumer Wiring

```go
import (
    "github.com/aleconstancio/talos/engine/core/maat"
    "github.com/aleconstancio/talos/engine/memory"
    "github.com/aleconstancio/talos/behavior/learning"
)

// Create memory stack
store := providers.NewInMemoryProvider() // or postgres.NewProvider(...)
segmenter := &memory.TimeSegmenter{}
compiler := compilers.NewRuleBasedCompiler()
consolidator := &memory.SalienceConsolidator{}

// Create learning executor with consolidation
executor := learning.NewDefaultLearningExecutor(
    store, segmenter, compiler,
    stanceStore, personaStore, logger,
).WithConsolidator(consolidator)
executor.StartConsolidation(1 * time.Hour)

// Create dispatcher
dispatcher := agent.NewLearningDispatcher(executor, logger)

// Add memory as a Blueprint layer for recall
bp.Layers = append(bp.Layers, context.Layer{
    Name:      "memory",
    Priority:  50,
    MaxTokens: 2000,
    Retriever: &context.MemoryRetriever{Provider: store, MaxItems: 10},
})

// Create pipeline — learning is populated automatically
p := agent.NewPipeline(
    agent.WithStage(agent.IngestStage(ing)),
    agent.WithStage(agent.ClassifyStage(cls)),
    agent.WithStage(agent.RetrieveStage(assembler)),
    agent.WithStage(agent.PersonaStage(sel)),
    agent.WithStage(agent.GateStage(gater)),
    agent.WithStage(agent.GenerateStage(gen)),
    agent.WithStage(agent.ValidateStage(val)),
)

result, err := p.Run(ctx, raw)
// result.Learning is populated automatically

// Dispatch learning in background
dispatcher.Dispatch(ctx, *result.Learning)
```

### Module Boundaries

- `engine/core/agent` defines `LearningExecutor` interface and depends on `engine/intelligence`, `engine/core/maat`, `behavior/minotaur` for concrete types
- `behavior/learning` package implements `LearningExecutor` by composing memory, identity, persona
- `engine/core/maat.MemoryRetriever` bridges memory into context assembly — recall is a core/context concern, not a pipeline stage
- Consumer wires everything together at startup

## Session Management

Sessions are stored in-memory by default (`MemoryStore`) or PostgreSQL when `DATABASE_URL` is set. Both talos-api and talos-agentd automatically select the Postgres-backed store when a database connection is available.
Turn history is bounded by `MaxTurns` (default 100) with FIFO eviction — when exceeded, oldest turns are dropped.
Expired sessions are cleaned up by a background worker every hour (configurable via `MaxSessionAge`).

## Health Checks

Both talos-api and talos-agentd expose `GET /health`. Use `?deep=true` for dependency checks:
- Database connectivity (if `DATABASE_URL` set)
- At least one LLM provider configured

Deep health returns `503` with detailed JSON when checks fail.

## Error Handling

Sentinel errors are used for programmatic error handling:
- `session.ErrSessionNotFound` — session does not exist
- `session.ErrSessionExpired` — session exceeded max age
- `gateway.ErrToolNotFound` — tool name not in registry
- `gateway.ErrToolExecutionFailed` — tool handler returned error
- `config.ErrMissingJWTSecret` — JWT secret not configured
- `config.ErrNoProviders` — no LLM providers configured
- `agent.ErrStageTimeout` — stage exceeded its timeout
- `agent.ErrMaxIterations` — pipeline exceeded max iterations

Use `errors.Is(err, sentinel)` to check error types.
