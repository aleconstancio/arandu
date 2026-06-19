# Thoth Architecture

> Go workspace structure, shared libraries, applications.

## Top-Level

```
thoth/
├── go.work                    # Go workspace (43 modules)
├── go-libs/                   # Shared Go libraries
│   ├── agent/                 # 7-stage pipeline orchestrator + LearningDispatcher
│   ├── auth/                  # JWT + bcrypt
│   ├── db/                    # Database + migrations
│   │   └── dbtest/            # Test helpers
│   ├── gateway/               # LLM gateway + tool system + MCP
│   │   └── mcp/               # Model Context Protocol adapter
│   ├── identity/              # Event-sourced participant identity
│   ├── intelligence/          # Content classifier (27 categories)
│   ├── llm/
│   │   ├── gemini/            # Google Gemini client
│   │   ├── openrouter/        # OpenRouter (OpenAI-compat) client
│   │   └── shared/            # Shared HTTP utils + retry + error sentinels
│   ├── llmiface/              # Platform-agnostic LLM interface + provider registry
│   ├── maat/                  # MMU / context engineering engine
│   ├── memory/                # Episodic/semantic memory
│   │   ├── compilers/
│   │   ├── providers/
│   │   └── recall/
│   ├── persona/               # Identity profiles + style overlays
│   ├── testing/
│   │   └── vcr/               # VCR test framework
│   ├── util/
│   │   ├── brformat/
│   │   ├── ctxutil/
│   │   ├── env/
│   │   ├── errors/            # Op + Msg + Err structured errors
│   │   ├── httperror/
│   │   ├── idgen/
│   │   ├── middleware/
│   │   ├── sse/
│   │   ├── timeutil/
│   │   └── tracing/
│   └── worker/                # Event-driven worker pattern
├── apps/
│   ├── thoth-agentd/          # Agentic runtime daemon
│   ├── thoth-api/             # REST API server
│   ├── thoth-docs/            # Component documentation site
│   └── thoth-web/             # Svelte 5 dashboard
├── cmd/
│   └── thoth-pack/            # Domain Pack CLI (validate, dump, schema)
├── domains/                   # Reference Domain Packs (discord, support, sales, marketing)
├── go-libs/pack/              # Domain Pack loader + validation
├── templates/starter/         # Starter project template
├── docs/superpowers/          # Design specs + implementation plans
├── Taskfile.yaml              # Canonical build system
├── docker-compose.yml         # 4 services
├── biome.json                 # JS/TS linting
└── flake.nix                  # Nix dev shell
```

## Module Dependency Chain

```
llmiface (foundation types)
  ↑
gateway (uses llmiface, adds tool system + MCP)
  ↑
agent (uses gateway, intelligence, maat, persona — orchestrates pipeline)
  ↑
maat (context engineering, uses memory for MemoryRetriever)

intelligence (independent classifier)
persona (independent identity)
identity (independent event sourcing)
memory (independent memory)
worker (independent event processing)
learning (DefaultLearningExecutor — composes memory, identity, persona)
auth (JWT + password hashing)
db (database + migrations)
util/* (foundation utilities)
llm/* (provider implementations implementing llmiface)
```

## Cross-Project Consumers

| Consumer | Imports |
|----------|---------|
| vico | auth, db, llmiface, maat, worker, util/middleware, llm/gemini, llm/openrouter |
| maze | db, gateway, identity, intelligence, persona, util/timeutil |
| thoth-web | bindrunes (npm) |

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
  └──→ MemoryRetriever (maat layer)
            │
            └── MemoryProvider.Recall() → context assembly via maat.Engine
```

### Key Components

| Component | Package | Purpose |
|-----------|---------|---------|
| `LearningExecutor` | `agent` | Interface for processing learning results |
| `DefaultLearningExecutor` | `learning` | Orchestrates memory, stance, persona adaptation |
| `LearningDispatcher` | `agent` | Background goroutine launcher for learning |
| `MemoryRetriever` | `maat` | Bridges memory into maat's context assembly as a Blueprint layer |
| `SalienceConsolidator` | `memory` | Merges related memory units |
| `TimeSegmenter` | `memory` | Groups observations by time windows |

### Data Flow

1. **Pipeline produces `LearningResult`** — After generation, the pipeline populates `TurnResult.Learning` with classification, stance updates, and learning summary from the generator output
2. **Dispatcher sends to background** — `LearningDispatcher.Dispatch()` spawns a goroutine with detached context
3. **Executor processes observations** — Converts `LearningResult` to `[]Observation`, runs through segment → compile → store pipeline
4. **Stance extraction** — Observations with source "stance_update" become `StanceEvent` writes
5. **Persona adaptation** — Observations with source "persona_adjust" update `AdaptivePersonaMemory`
6. **Consolidation** — Background loop periodically merges related episodic memories by topic
7. **Recall integration** — `maat.MemoryRetriever` retrieves stored memories as a Blueprint layer in context assembly (the feedback loop)

### Consumer Wiring

```go
import (
    "github.com/aleconstancio/thoth/go-libs/maat"
    "github.com/aleconstancio/thoth/go-libs/memory"
    "github.com/aleconstancio/thoth/go-libs/learning"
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

// Add memory as a maat Blueprint layer for recall
bp.Layers = append(bp.Layers, maat.Layer{
    Name:      "memory",
    Priority:  50,
    MaxTokens: 2000,
    Retriever: &maat.MemoryRetriever{Provider: store, MaxItems: 10},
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

- `agent` defines `LearningExecutor` interface and depends on `intelligence`, `maat`, `persona` for concrete types
- `learning` package implements `LearningExecutor` by composing memory, identity, persona
- `maat.MemoryRetriever` bridges memory into context assembly — recall is a maat concern, not a pipeline stage
- Consumer wires everything together at startup

## Session Management

Sessions are stored in-memory by default (`MemoryStore`) or PostgreSQL when `DATABASE_URL` is set.
Turn history is bounded by `MaxTurns` (default 100) with FIFO eviction — when exceeded, oldest turns are dropped.
Expired sessions are cleaned up by a background worker every hour (configurable via `MaxSessionAge`).

## Health Checks

Both thoth-api and thoth-agentd expose `GET /health`. Use `?deep=true` for dependency checks:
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
