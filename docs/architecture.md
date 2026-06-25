# Talos Architecture

> Single-module Go project structure, shared packages, applications.

## Top-Level

```
talos/
├── engine/
│   ├── core/
│   │   ├── agent/             # 7-stage pipeline orchestrator + LearningDispatcher
│   │   ├── context/           # MMU / context engineering engine (Blueprint DSL)
│   │   ├── gateway/           # LLM gateway + tool system + MCP
│   │   └── tool/              # Canonical Tool interface and adapters
│   ├── intelligence/          # Content classifier (27 categories)
│   ├── memory/                # Episodic/semantic memory (providers, compilers, recall)
│   └── providers/
│       ├── llmiface/          # Platform-agnostic LLM interface + provider registry
│       ├── openrouter/        # OpenRouter (OpenAI-compat) client
│       ├── gemini/            # Google Gemini client
│       ├── bluesky/           # Bluesky client
│       ├── telegram/          # Telegram client
│       ├── twitter/           # Twitter client
│       ├── socialiface/       # Social media interface abstraction
│       └── shared/            # Shared HTTP utils + retry + error sentinels
├── behavior/
│   ├── identity/              # Event-sourced participant identity
│   ├── persona/               # Identity profiles + style overlays
│   ├── session/               # Session management (memory + Postgres stores)
│   └── learning/              # Learning pipeline (DefaultLearningExecutor)
├── extensions/
│   ├── compliance/            # PII anonymization + grounding validation
│   ├── packs/                 # Domain Pack loader + validation + eval harness
│   │   ├── eval/              # Pack evaluation harness
│   │   └── reference/         # Reference domain packs (discord, support, sales, marketing)
│   └── video/                 # Video processing utilities
├── util/
│   ├── middleware/             # HTTP middleware (auth, logging, sentry)
│   └── vcr/                   # VCR test framework
├── apps/
│   ├── talos-api/             # REST API server (chi router, JWT auth, RBAC, SSE)
│   └── talos-agentd/          # Agentic runtime daemon (agent pipeline + LLM gateway)
├── cmd/
│   ├── talos/                 # Main binary
│   └── talos-pack/            # Domain Pack CLI (validate, dump, schema)
├── templates/starter/         # Starter project template
├── docs/                      # Architecture docs, specs, plans
├── Taskfile.yaml              # Canonical build system
├── Makefile                   # Build commands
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

engine/intelligence (independent classifier)
behavior/persona (independent identity)
behavior/identity (independent event sourcing)
engine/memory (independent memory)
behavior/session (session management)
extensions/* (extensions)
util/* (foundation utilities)
```

## Cross-Project Consumers

| Consumer | Imports |
|----------|---------|
| vico | engine/core/tool, engine/core/agent, engine/core/gateway, engine/core/context |
| maze | engine/core/gateway, behavior/identity, engine/intelligence, behavior/persona |

## Package Overview

### engine/core/
- `tool/` - Canonical Tool interface and adapters
- `agent/` - Agent orchestration pipeline
- `gateway/` - LLM gateway and tool execution
- `context/` - Context engineering and assembly

### engine/intelligence/
- Content classifier (27 categories)

### engine/memory/
- Episodic/semantic memory (providers, compilers, recall)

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
- `persona/` - Identity profiles and style overlays
- `session/` - Session management
- `learning/` - Learning pipeline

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
  └──→ MemoryRetriever (engine/core/context layer)
            │
            └── MemoryProvider.Recall() → context assembly via engine/core/context.Engine
```

### Key Components

| Component | Package | Purpose |
|-----------|---------|---------|
| `LearningExecutor` | `engine/core/agent` | Interface for processing learning results |
| `DefaultLearningExecutor` | `behavior/learning` | Orchestrates memory, stance, persona adaptation |
| `LearningDispatcher` | `engine/core/agent` | Background goroutine launcher for learning |
| `MemoryRetriever` | `engine/core/context` | Bridges memory into context assembly as a Blueprint layer |
| `SalienceConsolidator` | `engine/memory` | Merges related memory units |
| `TimeSegmenter` | `engine/memory` | Groups observations by time windows |

### Data Flow

1. **Pipeline produces `LearningResult`** — After generation, the pipeline populates `TurnResult.Learning` with classification, stance updates, and learning summary from the generator output
2. **Dispatcher sends to background** — `LearningDispatcher.Dispatch()` spawns a goroutine with detached context
3. **Executor processes observations** — Converts `LearningResult` to `[]Observation`, runs through segment → compile → store pipeline
4. **Stance extraction** — Observations with source "stance_update" become `StanceEvent` writes
5. **Persona adaptation** — Observations with source "persona_adjust" update `AdaptivePersonaMemory`
6. **Consolidation** — Background loop periodically merges related episodic memories by topic
7. **Recall integration** — `engine/core/context.MemoryRetriever` retrieves stored memories as a Blueprint layer in context assembly (the feedback loop)

### Consumer Wiring

```go
import (
    "github.com/aleconstancio/talos/engine/core/context"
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

- `engine/core/agent` defines `LearningExecutor` interface and depends on `engine/intelligence`, `engine/core/context`, `behavior/persona` for concrete types
- `behavior/learning` package implements `LearningExecutor` by composing memory, identity, persona
- `engine/core/context.MemoryRetriever` bridges memory into context assembly — recall is a core/context concern, not a pipeline stage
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
