# Talos Architecture

> Single-module Go project structure, shared packages, applications.

## Top-Level

```
talos/
├── core/
│   ├── agent/                 # 7-stage pipeline orchestrator + LearningDispatcher
│   ├── context/               # MMU / context engineering engine (Blueprint DSL)
│   └── gateway/               # LLM gateway + tool system + MCP
│       └── mcp/               # Model Context Protocol adapter
├── providers/
│   ├── llmiface/              # Platform-agnostic LLM interface + provider registry
│   ├── openrouter/            # OpenRouter (OpenAI-compat) client
│   ├── gemini/                # Google Gemini client
│   └── shared/                # Shared HTTP utils + retry + error sentinels
├── infra/
│   ├── auth/                  # JWT + bcrypt
│   ├── budget/                # Token budget management
│   ├── cost/                  # Token cost tracking
│   ├── db/                    # Database + migrations + test helpers
│   ├── health/                # Health check handlers
│   ├── resilience/            # Circuit breaker, retry, rate limiting
│   ├── streaming/             # SSE streaming infrastructure
│   └── worker/                # Event-driven worker pattern
├── memory/                    # Episodic/semantic memory (providers, compilers, recall)
├── identity/                  # Event-sourced participant identity
├── persona/                   # Identity profiles + style overlays
├── session/                   # Session management (memory + Postgres stores)
├── learning/                  # Learning pipeline (DefaultLearningExecutor)
├── classify/                  # Content classifier (27 categories)
├── compliance/                # PII anonymization + grounding validation
├── packs/                     # Domain Pack loader + validation + eval harness
│   ├── eval/                  # Pack evaluation harness
│   └── reference/             # Reference domain packs (discord, support, sales, marketing)
├── video/                     # Video processing utilities
├── util/
│   ├── errors/                # Op + Msg + Err structured errors
│   ├── httperror/             # HTTP error responses
│   ├── middleware/             # HTTP middleware (auth, logging, sentry)
│   ├── idgen/                 # ID generation
│   ├── timeutil/              # Time utilities
│   ├── ctxutil/               # Context utilities
│   ├── env/                   # Environment variable helpers
│   ├── sse/                   # SSE broker
│   ├── retry/                 # Retry utilities
│   ├── tracing/               # OpenTelemetry tracing
│   ├── brformat/              # Byte rate formatting
│   ├── pagination/            # Pagination utilities
│   └── vcr/                   # VCR test framework
├── apps/
│   ├── talos-api/             # REST API server (chi router, JWT auth, RBAC, SSE)
│   └── talos-agentd/          # Agentic runtime daemon (agent pipeline + LLM gateway)
├── cmd/
│   └── talos-pack/            # Domain Pack CLI (validate, dump, schema)
├── templates/starter/         # Starter project template
├── docs/                      # Architecture docs, specs, plans
├── Taskfile.yaml              # Canonical build system
├── docker-compose.yml         # 3 services (postgres, api, agentd)
├── biome.json                 # JS/TS linting
└── flake.nix                  # Nix dev shell
```

## Package Dependency Chain

```
engine/core/tool (canonical Tool interface)
  ↑
engine/core/agent/tools (tool implementations)
  ↑
engine/core/gateway (uses tool, adds LLM integration)
  ↑
engine/core/agent (orchestrates pipeline)
  ↑
engine/core/context (context engineering)

engine/classify (independent classifier)
engine/behavior/persona (independent identity)
engine/behavior/identity (independent event sourcing)
engine/behavior/memory (independent memory)
engine/behavior/session (session management)
engine/extensions/* (extensions)
util/* (foundation utilities)
```

## Cross-Project Consumers

| Consumer | Imports |
|----------|---------|
| vico | engine/core/tool, engine/core/agent, engine/core/gateway, engine/core/context |
| maze | engine/core/gateway, engine/behavior/identity, engine/classify, engine/behavior/persona |

## Package Overview

### engine/core/
- `tool/` - Canonical Tool interface and adapters
- `agent/` - Agent orchestration pipeline
- `gateway/` - LLM gateway and tool execution
- `context/` - Context engineering and assembly

### engine/behavior/
- `identity/` - Event-sourced participant identity
- `persona/` - Identity profiles and style overlays
- `session/` - Session management
- `memory/` - Episodic/semantic memory
- `learning/` - Learning pipeline

### engine/classify/
- Content classifier (27 categories)

### engine/extensions/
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
  └──→ MemoryRetriever (core/context layer)
            │
            └── MemoryProvider.Recall() → context assembly via core/context.Engine
```

### Key Components

| Component | Package | Purpose |
|-----------|---------|---------|
| `LearningExecutor` | `core/agent` | Interface for processing learning results |
| `DefaultLearningExecutor` | `learning` | Orchestrates memory, stance, persona adaptation |
| `LearningDispatcher` | `core/agent` | Background goroutine launcher for learning |
| `MemoryRetriever` | `core/context` | Bridges memory into context assembly as a Blueprint layer |
| `SalienceConsolidator` | `memory` | Merges related memory units |
| `TimeSegmenter` | `memory` | Groups observations by time windows |

### Data Flow

1. **Pipeline produces `LearningResult`** — After generation, the pipeline populates `TurnResult.Learning` with classification, stance updates, and learning summary from the generator output
2. **Dispatcher sends to background** — `LearningDispatcher.Dispatch()` spawns a goroutine with detached context
3. **Executor processes observations** — Converts `LearningResult` to `[]Observation`, runs through segment → compile → store pipeline
4. **Stance extraction** — Observations with source "stance_update" become `StanceEvent` writes
5. **Persona adaptation** — Observations with source "persona_adjust" update `AdaptivePersonaMemory`
6. **Consolidation** — Background loop periodically merges related episodic memories by topic
7. **Recall integration** — `core/context.MemoryRetriever` retrieves stored memories as a Blueprint layer in context assembly (the feedback loop)

### Consumer Wiring

```go
import (
    "github.com/aleconstancio/talos/core/context"
    "github.com/aleconstancio/talos/memory"
    "github.com/aleconstancio/talos/learning"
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

- `core/agent` defines `LearningExecutor` interface and depends on `classify`, `core/context`, `persona` for concrete types
- `learning` package implements `LearningExecutor` by composing memory, identity, persona
- `core/context.MemoryRetriever` bridges memory into context assembly — recall is a core/context concern, not a pipeline stage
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
