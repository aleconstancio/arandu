# Thoth Elevation: Production-Grade Agentic Framework

> Transform Thoth from a single-agent framework into a production-grade multi-agent platform.

## Goal

Make Thoth the Go-native framework for building production AI agents with multi-agent orchestration, real-time streaming, vector memory, human-in-the-loop, and cost tracking.

## Target Developer

Go developers building production AI agents who need multi-agent orchestration, real-time streaming, and enterprise features.

## Competitive Positioning

Not "Go's LangChain" — Thoth is the only framework with:
- Context engineering engine (Maat) — unique
- Multi-agent orchestration with 4 patterns — competitive with CrewAI/AutoGen
- Compliance-first design — LGPD, PII, grounding
- Domain Packs — YAML-based agent configuration
- Go-native performance — compiled, type-safe

---

## Phase 1: Foundation Fixes

### Task 1: Wire Tools into Chat Flow

**Problem:** `ExecuteWithTools` not connected to pipeline's generator stage. Tools are registered but never executed during chat.

**Fix:** Update `thoth/server.go` `gatewayGenerator` to pass tool definitions from the registry to `ExecuteWithTools`.

**Files:** `thoth/server.go`

### Task 2: Make Classifier Configurable

**Problem:** Classifier is hardcoded with PT-BR categories. Not usable for non-Portuguese audiences.

**Fix:** Add `ClassifierConfig` with user-defined categories and fallback to keyword-based matching.

**Files:** `classify/classify.go`, `classify/config.go`

### Task 3: Fix True SSE Streaming

**Problem:** HTTP streaming endpoint is a stub — sends "connected" but doesn't stream LLM tokens.

**Fix:** Wire `gateway.ExecuteWithToolsStream` through pipeline to HTTP response. Use `sse.SSEBroker` for transport.

**Files:** `thoth/server.go`, `thoth/stream.go`

---

## Phase 2: Multi-Agent Orchestration

### New Package: `core/agent/orchestrate/`

Multi-agent orchestration with 4 patterns, shared state, agent-to-agent communication, and observability.

#### Core Types (`types.go`)

```go
// Orchestrator is the interface for all multi-agent patterns.
type Orchestrator interface {
    Run(ctx context.Context, state *SharedState) (*OrchestrationResult, error)
    Name() string
}

// OrchestrationResult captures the output of a multi-agent run.
type OrchestrationResult struct {
    Primary      *agent.TurnResult
    AgentResults map[string]*agent.TurnResult
    Trace        []TraceEntry
    Metadata     map[string]any
}

// TraceEntry records one agent execution within the orchestration.
type TraceEntry struct {
    AgentName string
    Pattern   string
    Duration  time.Duration
    Error     error
}
```

#### SharedState (`state.go`)

Thread-safe container for state shared between agents. Agents read/write to named slots. Each agent gets a Clone() for safe concurrent access.

```go
type SharedState struct {
    mu      sync.RWMutex
    data    map[string]any
    input   any
    ParentState *agent.PipelineState
}
```

Methods: `Set(key, value)`, `Get(key)`, `Keys()`, `Clone()`, `Input()`, `SetParentState()`

#### AgentAdapter (`adapter.go`)

Wraps `*Agent` to satisfy `Stage` interface. Enables composition: an Agent's full 7-stage pipeline becomes one stage in a larger orchestration.

```go
type AgentAdapter struct {
    agent     *agent.Agent
    name      string
    inputKey  string
    outputKey string
}
```

Also: `OrchestratorAdapter` wraps `Orchestrator` as `Stage` for nesting.

#### Swarm Orchestrator (`swarm.go`)

Fan-out to N agents, concurrent execution, merge results.

```go
type SwarmOrchestrator struct {
    agents map[string]*agent.Agent
    merge  MergeStrategy
}
```

Built-in merge strategies:
- `FirstSuccessMerge()` — fastest wins
- `ConcatMerge(sep)` — join all responses
- `VotingMerge()` — majority vote

#### Supervisor Orchestrator (`supervisor.go`)

Central agent delegates to specialists.

```go
type SupervisorOrchestrator struct {
    supervisor  *agent.Agent
    specialists map[string]*agent.Agent
    planner     DelegatePlanner
    synthesizer DelegateSynthesizer
}
```

Interfaces:
- `DelegatePlanner` — determines which specialists to invoke
- `DelegateSynthesizer` — merges specialist outputs
- Built-in: `LLMDelegatePlanner` for LLM-based routing

#### Chain Orchestrator (`pipeline.go`)

Sequential A → B → C pipeline.

```go
type ChainOrchestrator struct {
    steps []ChainStep
}

type ChainStep struct {
    Name      string
    Agent     *agent.Agent
    Transform ChainTransform  // optional: transform input between steps
}
```

#### Fan-Out Orchestrator (`fanout.go`)

Parallel branches with configurable merge.

```go
type FanOutOrchestrator struct {
    branches []FanOutStep
    merge    MergeStrategy
}

type FanOutStep struct {
    Name      string
    Agent     *agent.Agent
    InputFunc func(shared *SharedState) any
}
```

#### Agent Mailbox (`mailbox.go`)

Agent-to-agent message passing.

```go
type Mailbox struct {
    channels map[string]chan *Message
}

type Message struct {
    From, To string
    Type     MessageType  // "task", "result", "question", "broadcast"
    Payload  any
}
```

Methods: `Register(name)`, `Send(msg)`, `Receive(ctx, name)`, `Broadcast(msg)`

#### Events (`events.go`)

Orchestration lifecycle events for observability.

```go
type OrchEvent struct {
    Type      OrchEventType
    Pattern   string
    AgentName string
    Duration  time.Duration
    Error     error
}
```

---

## Phase 3: Vector Memory

### New Package: `memory/vector/`

#### Interface (`vector.go`)

```go
type VectorProvider interface {
    Store(ctx context.Context, docs []VectorDocument) error
    Search(ctx context.Context, query string, opts SearchOptions) ([]VectorResult, error)
    Delete(ctx context.Context, ids []string) error
}

type VectorDocument struct {
    ID        string
    Content   string
    Embedding []float32
    Metadata  map[string]any
}

type VectorResult struct {
    Document VectorDocument
    Score    float32
}
```

#### Implementations

- `InMemoryProvider` — brute-force cosine similarity (dev/testing)
- `PGVectorProvider` — PostgreSQL + pgvector (production)

#### Integration

Update `memory/recall/recall.go` with `VectorCaller` that uses `VectorProvider`. Merge keyword + vector results via Reciprocal Rank Fusion.

---

## Phase 4: Cost Tracking

### New Package: `infra/cost/`

#### Interface (`tracker.go`)

```go
type CostTracker interface {
    RecordUsage(ctx context.Context, usage TokenUsage) error
    GetTenantCost(ctx context.Context, tenantID string, period time.Duration) (float64, error)
    CheckBudget(ctx context.Context, tenantID string) (*BudgetStatus, error)
    SetBudget(ctx context.Context, limit BudgetLimit) error
}

type TokenUsage struct {
    TenantID    string
    Model       string
    InputTokens int
    OutputTokens int
    CostUSD     float64
    Timestamp   time.Time
}
```

#### Implementations

- `InMemoryTracker` — thread-safe map
- `PostgresTracker` — persistent with budget limits

#### Integration

Update `core/gateway/gateway.go` to track token usage per LLM call and enforce budget limits.

---

## Phase 5: Human-in-the-Loop

### New Package: `core/agent/human/`

#### Types (`types.go`)

```go
type ApprovalRequest struct {
    ID        string
    AgentName string
    Prompt    string
    Context   map[string]any
    Status    HITLStatus
    CreatedAt time.Time
}

type HITLStatus string

const (
    HITLPending  HITLStatus = "pending"
    HITLApproved HITLStatus = "approved"
    HITLRejected HITLStatus = "rejected"
    HITLTimeout  HITLStatus = "timeout"
)
```

#### Approval Gate (`approval.go`)

Pauses pipeline for human review.

```go
type ApprovalGate struct {
    timeout time.Duration
    fallback HITLStatus
}
```

#### Review Checkpoint (`review.go`)

Saves state for async review, resumes after approval.

#### HTTP Handlers (`handlers.go`)

- `POST /api/v1/agent/approve/{requestID}` — approve/reject
- `GET /api/v1/agent/pending` — list pending approvals

---

## Phase 6: Integration & Polish

### Wire into thoth/ Facade

Add options:
- `WithOrchestrator(orch Orchestrator)`
- `WithSwarm(agents, merge)`
- `WithSupervisor(supervisor, specialists)`
- `WithCostTracker(tracker)`
- `WithBudgetLimit(amount)`
- `WithApprovalGate(gate)`

### Update Starter Template

Add multi-agent, cost tracking, and HITL examples.

### Update Examples

- `examples/multi-agent/` — swarm + supervisor demo
- `examples/cost-tracking/` — budget enforcement demo
- `examples/hitl/` — approval workflow demo

### Write Documentation

- `docs/multi-agent.md` — orchestration guide
- `docs/streaming.md` — streaming guide
- `docs/vector-memory.md` — memory guide
- `docs/cost-tracking.md` — cost guide
- `docs/hitl.md` — human-in-the-loop guide

---

## File Summary

| Category | New Files | Modified Files | Lines (est.) |
|----------|-----------|----------------|--------------|
| Orchestration | 9 | 0 | ~1,115 |
| Vector Memory | 3 | 1 | ~480 |
| Cost Tracking | 3 | 1 | ~330 |
| Human-in-the-Loop | 4 | 0 | ~530 |
| Streaming | 1 | 2 | ~200 |
| Quick Fixes | 0 | 3 | ~100 |
| Integration | 0 | 3 | ~140 |
| Tests | 5 | 0 | ~1,450 |
| Docs | 5 | 1 | ~500 |
| Examples | 3 | 1 | ~200 |
| **Total** | **33** | **11** | **~5,045** |

---

## Success Criteria

1. Multi-agent orchestration with 4 patterns (swarm, supervisor, chain, fan-out)
2. Agent-to-agent communication via mailbox
3. True SSE streaming through the pipeline
4. Vector-based memory retrieval (pgvector + in-memory)
5. Cost tracking with budget enforcement
6. Human-in-the-loop approval gates
7. Configurable classifier (not PT-BR only)
8. Tools wired into chat flow
9. All tests pass
10. Documentation and examples complete

---

## Risk

Medium. The orchestration system is additive (no existing code modified). The streaming and vector memory changes touch existing code but are well-isolated. The main risk is integration complexity — multiple new packages must work together seamlessly.

## Dependencies

- `pgvector` extension for PostgreSQL vector provider
- `golang.org/x/text` for cosine similarity (already in go.mod)
- No new external dependencies for orchestration, cost tracking, or HITL
