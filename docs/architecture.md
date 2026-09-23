# Arandu Architecture

> The Go framework for building production-ready AI agents.

## Design Principles

1. **domain-first**: All shared types live in `domain/` with zero project imports
2. **interface-driven**: Consumers implement only what they need
3. **layered dependencies**: Each layer depends only on layers below it
4. **composable**: Pick and choose components

## Dependency Graph

```
┌─────────────────────────────────────────────────────────┐
│                     apps/agentd                    │
│              (production daemon application)             │
└────────────────────────┬────────────────────────────────┘
                         │
┌────────────────────────▼────────────────────────────────┐
│                     arandu/                              │
│        (HTTP server, handlers, wiring, config)          │
└───────┬───────────────┬───────────────┬────────────────┘
        │               │               │
┌───────▼──────┐ ┌──────▼──────┐ ┌──────▼──────┐
│  behavior/   │ │ extensions/ │ │  security/   │
│  persona     │ │ compliance  │ │  JWT verify  │
│  session     │ │ packs       │ │              │
│  learning    │ │ video       │ │              │
│  identity    │ │             │ │              │
│  compact     │ │             │ │              │
│  share       │ │             │ │              │
└───────┬──────┘ └──────┬──────┘ └──────┬──────┘
        │               │               │
┌───────▼───────────────▼───────────────▼────────────────┐
│                     engine/                             │
│  ┌─────────────┐  ┌──────────────┐  ┌───────────────┐ │
│  │  core/       │  │  memory/     │  │  providers/   │ │
│  │  agent       │  │  providers   │  │  gemini       │ │
│  │  gateway     │  │  vector      │  │  openrouter   │ │
│  │  prompt      │  │  compilers   │  │  telegram     │ │
│  │  cost        │  │  pipeline    │  │  bluesky      │ │
│  │  compliance  │  │              │  │  twitter      │ │
│  │  errors      │  │              │  │  llmiface     │ │
│  │  jsonutil    │  │              │  │  socialiface  │ │
│  └─────────────┘  └──────────────┘  └───────────────┘ │
└────────────────────────────┬───────────────────────────┘
                             │
┌────────────────────────────▼───────────────────────────┐
│                     domain/                             │
│       (pure types, zero project imports)                │
└─────────────────────────────────────────────────────────┘
```

## Package Structure

```
├── domain/                     # Pure domain types (zero imports)
│   ├── types.go                # Core types: Classification, ToolDefinition, TurnResult
│   ├── gateway.go              # WorkingMessage, OutboundMessage, GateResponse, ReplyResponse
│   ├── llm.go                  # LLMClient, Message, RequestOptions, ProviderConfig, ModelInfo
│   ├── memory.go               # MemoryUnit, MemoryProvider, Segmenter, Compiler, DecayStrategy
│   ├── bpst.go                 # BPSTState: Bio, Psycho, Social, Techno state tracking
│   └── learning.go             # LearningExecutor, LearningDispatcher, WorkerPool, LearningResult
│
├── engine/                     # Engine layer (depends on domain/)
│   ├── correspondence/         # Cross-domain structural isomorphism engine
│   ├── core/                   # Pipeline core (agent, gateway, prompt, billing, compliance, errors)
│   │   ├── agent/              # 7-stage agent pipeline
│   │   │   ├── agent.go        # Agent orchestrator
│   │   │   ├── pipeline.go     # Pipeline runner with stages, routing, checkpointing
│   │   │   ├── stage.go        # Stage interface
│   │   │   ├── default_stages.go  # Ingest, Classify, Retrieve, Persona, Gate, Generate, Validate
│   │   │   ├── interfaces.go   # Ingester, Classifier, ContextAssembler, PersonaSelector, Gater, Generator, Validator
│   │   │   ├── state.go        # PipelineState
│   │   │   ├── routing.go      # Stage router
│   │   │   ├── retry.go        # Retry policies
│   │   │   ├── checkpoint.go   # Checkpointing
│   │   │   ├── streaming.go    # SSE streaming
│   │   │   ├── events.go       # Stage events
│   │   │   ├── metrics.go      # Metrics collector
│   │   │   ├── adapters/       # Static, Gateway adapters
│   │   │   ├── backlog/        # Backlog processing
│   │   │   ├── chain/          # Chain of thought
│   │   │   ├── comms/          # Communication
│   │   │   ├── debate/         # Multi-agent debate
│   │   │   ├── human/          # Human-in-the-loop
│   │   │   ├── llmutil/        # LLM utilities
│   │   │   ├── lsp/            # LSP integration
│   │   │   ├── mode/           # Operation modes
│   │   │   ├── orchestrate/    # Multi-agent orchestration
│   │   │   ├── policy/         # Policy engine
│   │   │   ├── projinit/       # Project initialization
│   │   │   ├── question/       # Q&A
│   │   │   ├── reference/      # Reference management
│   │   │   ├── skill/          # Skill system
│   │   │   ├── snapshot/       # Snapshot capture
│   │   │   └── tools/          # BaseTool, SearchProvider
│   │   │
│   │   ├── gateway/            # LLM gateway
│   │   │   ├── gateway.go      # Gateway with tool execution loop
│   │   │   ├── registry.go     # Tool registry
│   │   │   ├── tool.go         # Tool types
│   │   │   ├── stream.go       # Streaming
│   │   │   ├── mcp/            # MCP client
│   │   │   ├── messaging/      # Message handling
│   │   │   └── repository/     # Tool repository
│   │   │
│   │   ├── prompt/             # Context engineering engine
│   │   │   ├── engine.go       # Engine: retrieve → dedup → allocate → gate → render
│   │   │   ├── blueprint.go    # Blueprint definitions
│   │   │   ├── allocator.go    # Token budget allocator
│   │   │   ├── dedup.go        # Jaccard deduplication
│   │   │   ├── gate.go         # Content gating
│   │   │   ├── renderer.go     # XML renderer
│   │   │   ├── retriever.go    # Context retriever
│   │   │   ├── grounding.go    # Grounding validation
│   │   │   ├── memory_retriever.go  # Memory-backed retriever
│   │   │   ├── tokenizer.go    # Token counting
│   │   │   ├── budget/         # Budget management
│   │   │   ├── grounding/      # Grounding rules
│   │   │   ├── rendering/      # Renderers
│   │   │   ├── steps/          # Assembly steps
│   │   │   ├── promptcore/     # Core types
│   │   │   └── tokenizer/      # Tokenizers
│   │   │
│   │   ├── cost/               # Cost tracking interface
│   │   ├── compliance/         # Compliance interface (Anonymizer)
│   │   ├── errors/             # Error types
│   │   └── jsonutil/           # JSON utilities
│   │
│   ├── memory/                 # Memory system
│   │   ├── pipeline.go         # CompilationPipeline: Segmenter → Compiler → Consolidator
│   │   ├── schema.go           # Memory schema
│   │   ├── types.go            # Memory types
│   │   ├── segment.go          # Segmentation
│   │   ├── consolidate.go      # Consolidation
│   │   ├── decay.go            # Exponential decay
│   │   ├── compress.go         # Compression
│   │   ├── keywords.go         # Keyword extraction
│   │   ├── retrieval.go        # Retrieval
│   │   ├── interfaces.go       # Re-exports from domain
│   │   ├── compilers/          # Rule-based compiler
│   │   ├── providers/          # InMemory, Postgres, SQLite providers
│   │   ├── vector/             # Vector search (pgvector)
│   │   └── internal/           # Internal utilities
│   │
│   └── providers/              # LLM & social providers
│       ├── gemini/             # Gemini API client
│       ├── openrouter/         # OpenAI-compatible (OpenRouter, etc.)
│       ├── telegram/           # Telegram bot
│       ├── bluesky/            # Bluesky client
│       ├── twitter/            # Twitter/X client
│       ├── llmiface/           # LLM provider registry
│       ├── socialiface/        # Social provider registry
│       └── internal/           # Internal utilities
│
├── behavior/                   # Behavioral subsystems
│   ├── persona/                # Persona resolution (CoreIdentityProfile + PersonaOverlay)
│   ├── session/                # Conversation session management
│   ├── learning/               # Background learning pipeline
│   │   ├── setup.go            # Executor + dispatcher wiring
│   │   ├── learning.go         # DefaultLearningExecutor
│   │   ├── pipeline.go         # Learning pipeline
│   │   ├── stance.go           # Stance event extraction
│   │   ├── persona.go          # Persona adaptation
│   │   └── store.go            # In-memory stores
│   ├── identity/               # Identity management
│   ├── compact/                # Context compaction
│   └── share/                  # Share links
│
├── extensions/                 # Optional extensions
│   ├── compliance/             # LGPD/Vico compliance profiles, PII anonymizer
│   ├── packs/                  # Pack system (tool/persona/reference bundles)
│   └── video/                  # Video processing
│
├── arandu/                     # HTTP server & application layer
│   ├── server.go               # HTTP server
│   ├── handlers.go             # Chat, stream, session handlers
│   ├── orchestrate_handler.go  # Multi-agent orchestration
│   ├── stream.go               # SSE streaming
│   ├── wire.go                 # Dependency injection
│   ├── config.go               # Config loading (YAML, env)
│   ├── options.go              # Functional options
│   ├── middleware.go           # HTTP middleware
│   ├── health.go               # Health checks
│   ├── errors.go               # Error handling
│   └── types.go                # Server types
│
├── apps/
│   └── agentd/           # Production daemon
│       ├── main.go             # Entry point
│       ├── api/                # API routes
│       ├── config/             # Config
│       ├── handler/            # HTTP handlers
│       ├── server/             # Server
│       └── service/            # Business logic
│
├── cmd/
│   ├── arandu/                  # CLI: run, new, pack commands
│   └── arandu-pack/             # Pack CLI
│
├── security/                   # JWT verification
│
├── examples/                   # Example applications
│
└── templates/                  # Project templates
```

## Core Components

### Agent Pipeline

The agent pipeline processes inputs through 7 sequential stages:

```
Input → Ingest → Classify → Retrieve → Persona → Gate → Generate → Validate → Output
```

| Stage | Interface | Reads | Writes | Description |
|-------|-----------|-------|--------|-------------|
| **Ingest** | `Ingester` | `Metrics["raw"]` | `Input`, `TurnID` | Normalizes raw input into `PipelineInput` |
| **Classify** | `Classifier` | `Input` | `Classification` | Categorizes content with tone analysis |
| **Retrieve** | `ContextAssembler` | `Input` | `Context`, `Blocked` | Assembles context via prompt engine |
| **Persona** | `PersonaSelector` | `Input` | `Persona` | Resolves identity + persona overlays |
| **Gate** | `Gater` | `Input`, `Context`, `Persona` | `GateResult`, `Gated` | Decides whether to proceed |
| **Generate** | `Generator` | `Input`, `Context`, `Persona`, `GateResult` | `Generated` | Calls LLM with tool execution loop |
| **Validate** | `Validator` | `Generated`, `Context` | `Validation` | Grounds response against context |

Each stage is nil-safe: if the interface is nil, the stage is a no-op. Stages can be composed independently via `NewAgent(WithIngester(...), WithGenerator(...))`.

The pipeline supports routing (jump to any stage), retry policies, checkpointing, stage middleware, and event emission.

### Context Engineering (Prompt Engine)

The prompt engine (`engine/core/prompt/`) assembles budgeted, grounded LLM prompts:

```
Blueprint → Validate → Preamble → Retrieve → Deduplicate → Allocate → Gate → Anonymize → Render → Hooks
```

Key concepts:

- **Blueprint**: Defines context sources, layers, token budget, renderer, and gating rules
- **Retriever**: Sources context items (static, Postgres, hybrid search, memory-backed)
- **Deduplicator**: Jaccard similarity filtering across context items
- **Allocator**: Distributes token budget across layers proportionally
- **Gate**: Regex-based content filtering (block/modify/pass)
- **Anonymizer**: PII redaction before LLM processing
- **Renderer**: XML formatting of final prompt
- **Tokenizer**: Token counting (word heuristic or tiktoken)

The engine supports post-assembly hooks (non-blocking audit/telemetry) and output hooks (blocking post-generation transforms like PII redaction).

### Memory System

Multi-tier memory architecture:

```
Observations → Segmenter → Compiler → MemoryUnit → Store
                                           ↓
                              Consolidator ← Multiple Units
                                           ↓
                              DecayStrategy → Eviction
                                           ↓
                              Promoter → Tier Migration
```

**Memory Tiers**: Working → Episodic → Semantic → Procedural

**Memory Capsule Kinds**: EpisodeSnapshot, CaptureSlice, DailySummary, TopicSummary, CategorySummary

**Key interfaces** (defined in `domain/`):
- `MemoryProvider`: Store, Recall, GetByTier, DeleteByID, Forget, Count
- `Segmenter`: Splits observations into compilable segments
- `Compiler`: Turns a segment into a MemoryUnit
- `Consolidator`: Merges multiple MemoryUnits into summaries
- `DecayStrategy`: Exponential decay scoring and eviction
- `Promoter`: Handles tier transitions

**Providers**: InMemory, Postgres, SQLite (in `engine/memory/providers/`)

**Vector search**: pgvector-based semantic recall (in `engine/memory/vector/`)

### LLM Gateway

The gateway (`engine/core/gateway/`) manages LLM interactions:

- **Gateway**: Structured output and multi-round tool execution
- **ToolRegistry**: Registers and executes tools
- **MCPRegistry**: Model Context Protocol client connections
- **Stream**: SSE streaming support

The gateway implements a tool execution loop: call LLM → execute tools → append results → call LLM again (up to `maxRounds`). It tracks token usage via the `CostTracker` interface.

**Provider implementations** (`engine/providers/`):
- `gemini/`: Google Gemini API
- `openrouter/`: OpenAI-compatible APIs (OpenRouter, OpenAI, etc.)
- `telegram/`, `bluesky/`, `twitter/`: Social platform providers (each exposes a `Config` struct for initialization)

### Learning Pipeline

Background learning after pipeline completion:

```
LearningResult → LearningDispatcher → LearningExecutor
                                         ↓
                              ┌───────────┴───────────┐
                              ↓                       ↓
                     Stance Extraction        Persona Adaptation
                     (stance events)          (adaptive style)
                              ↓                       ↓
                     Memory Consolidation     Memory Eviction
                     (6h interval)            (24h interval)
```

The `LearningDispatcher` accepts a `WorkerPool` interface and a `LearningExecutor`. It submits learning work to the pool in a detached background goroutine. Learning never blocks the response pipeline and uses its own timeout (default 30s). The `WorkerPool` abstraction allows swapping concurrency backends (e.g., `arandu/infra/worker.Pool`) without coupling domain types to infrastructure.

**Components** (`behavior/learning/`):
- `DefaultLearningExecutor`: Processes learning results
- `poolAdapter`: Adapts `arandu/infra/worker.Pool` to `domain.WorkerPool`
- `StanceStore`: Tracks stance events
- `PersonaStore`: Tracks persona adaptations
- `SalienceConsolidator`: Merges related memories
- `ExponentialDecay`: Time-based memory decay

## Domain Types

Key types in `domain/` (zero project imports):

| Type | File | Purpose |
|------|------|---------|
| `PipelineInput` | `types.go` | Normalized input after ingestion |
| `Classification` | `types.go` | Content classification with tone |
| `ResolvedPersona` | `types.go` | Resolved identity + overlays |
| `TurnResult` | `types.go` | Full pipeline output |
| `GatewayTurnResult` | `types.go` | Generator stage output |
| `ResponsePlan` | `types.go` | Structured LLM output |
| `ToolDefinition` | `types.go` | Tool schema for LLM |
| `ToolCall` | `types.go` | Tool call from LLM |
| `Completion` | `types.go` | LLM completion result |
| `WorkingMessage` | `gateway.go` | Chat message in working memory |
| `OutboundMessage` | `gateway.go` | Platform-agnostic outbound envelope |
| `GateResponse` | `gateway.go` | Ambient gate structured output |
| `ReplyResponse` | `gateway.go` | Reply turn structured output |
| `LLMClient` | `llm.go` | LLM provider interface |
| `Message` | `llm.go` | Platform-agnostic chat message |
| `ProviderConfig` | `llm.go` | LLM provider configuration |
| `MemoryUnit` | `memory.go` | Core memory record |
| `MemoryProvider` | `memory.go` | Storage backend interface |
| `LearningDispatcher` | `learning.go` | Background learning manager |

## Key Interfaces

| Interface | Package | Signature | Purpose |
|-----------|---------|-----------|---------|
| `Classifier` | `domain` | `Classify(ctx, content) (Classification, error)` | Content classification |
| `Resolver` | `domain` | `Resolve(ctx, participantID, ResolveContext) (*ResolvedPersona, error)` | Persona resolution |
| `LLMClient` | `domain` | `Complete(ctx, messages, stop, RequestOptions) (Completion, error)` | LLM completion |
| `LLMClient` | `domain` | `CompleteStream(ctx, messages, stop, RequestOptions) (<-chan StreamChunk, error)` | Streaming LLM |
| `MemoryProvider` | `domain` | `Store(ctx, MemoryUnit) error` | Memory storage |
| `MemoryProvider` | `domain` | `Recall(ctx, query, RecallOptions) ([]MemoryUnit, error)` | Memory recall |
| `Segmenter` | `domain` | `Segment(ctx, []Observation) ([]Segment, error)` | Observation segmentation |
| `Compiler` | `domain` | `Compile(ctx, Segment) (*MemoryUnit, error)` | Segment compilation |
| `Consolidator` | `domain` | `Consolidate(ctx, []MemoryUnit) (*MemoryUnit, error)` | Memory consolidation |
| `DecayStrategy` | `domain` | `Score(unit, now) float64` | Memory decay scoring |
| `Promoter` | `domain` | `Promote(ctx, MemoryUnit) (MemoryTier, bool)` | Tier transitions |
| `LearningExecutor` | `domain` | `Execute(ctx, LearningResult)` | Background learning |
| `WorkerPool` | `domain` | `Submit(fn func(ctx) error) bool` | Background goroutine pool |
| `CostTracker` | `engine/core/billing` | `RecordUsage(ctx, TokenUsage) error` | Token usage tracking |
| `Anonymizer` | `engine/core/compliance` | `Anonymize(ctx, text) (string, error)` | PII redaction |
| `Ingester` | `engine/core/agent` | `Ingest(ctx, raw) (*PipelineInput, error)` | Input normalization |
| `Gater` | `engine/core/agent` | `ShouldProceed(ctx, input, ctx, persona) (*GateResult, error)` | Pipeline gating |
| `Generator` | `engine/core/agent` | `Generate(ctx, input, ctx, persona, gate) (*GatewayTurnResult, error)` | LLM generation |
| `Validator` | `engine/core/agent` | `Validate(ctx, output, ctx) (*GroundingResult, error)` | Grounding validation |
| `ToolExecutor` | `engine/core/gateway` | `ExecuteTool(ctx, ToolCall) (ToolResult, error)` | Tool execution |
| `Retriever` | `engine/core/prompt` | Retrieves context items for prompt assembly |
| `Gate` | `engine/core/prompt` | Content filtering (pass/block/modify) |
| `Renderer` | `engine/core/prompt` | Renders assembled context to prompt |
| `TokenCounter` | `engine/core/prompt` | Token counting for budget management |

## Testing Strategy

- **Unit tests**: Standard Go `testing` package alongside source files
- **Integration tests**: Postgres-backed tests using `ory/dockertest` for ephemeral databases
- **VCR-style**: LLM provider tests use recorded responses (see `engine/providers/`)
- **Benchmarks**: Pipeline benchmarks in `engine/core/agent/pipeline_bench_test.go`
- **Build tags**: `//go:build integration` for database-dependent tests

## Configuration

Configuration loads from YAML files or environment variables:

```yaml
port: 8081
default_model: openai/gpt-4o
default_provider: openrouter
providers:
  openrouter:
    type: openrouter
    base_url: https://openrouter.ai/api/v1
    api_key: ${OPENROUTER_API_KEY}
mcp:
  filesystem:
    type: stdio
    command: npx
    args: ["-y", "@modelcontextprotocol/server-filesystem", "/tmp"]
compliance_profile: lgpd
learning_enabled: true
database_url: postgres://user:pass@localhost:5432/arandu
```

**Environment variables**: `ARANDU_PORT`, `ARANDU_MODEL`, `ARANDU_DEFAULT_PROVIDER`, `ARANDU_DATABASE_URL`, `ARANDU_JWT_SECRET`, `ARANDU_DEBUG`

**Functional options**: The `arandu.Server` and `arandu.Config` support `With*` options for runtime configuration of session stores, memory providers, vector stores, prompt engines, and persona resolvers.
