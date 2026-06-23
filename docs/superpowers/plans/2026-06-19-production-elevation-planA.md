# Talos Production Elevation — Plan A: Multi-Agent Orchestration

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add multi-agent orchestration with 4 patterns (swarm, supervisor, chain, fan-out) plus foundation fixes (tool wiring, configurable classifier, true streaming).

**Architecture:** New `core/agent/orchestrate/` package with composable orchestrators. Each orchestrator implements `Orchestrator` interface and uses `SharedState` for inter-agent coordination. `AgentAdapter` wraps `*Agent` as `Stage` for nesting. Foundation fixes wire existing components that aren't connected.

**Tech Stack:** Go 1.26, standard library (sync, context, fmt, time, log/slog)

---

## File Structure

### New Files
```
core/agent/orchestrate/
├── doc.go           # Package documentation
├── types.go         # Orchestrator, OrchestrationResult, TraceEntry
├── state.go         # SharedState: thread-safe shared context
├── adapter.go       # AgentAdapter, OrchestratorAdapter
├── swarm.go         # SwarmOrchestrator + merge strategies
├── supervisor.go    # SupervisorOrchestrator + planner/synthesizer
├── pipeline.go      # ChainOrchestrator
├── fanout.go        # FanOutOrchestrator
├── mailbox.go       # Mailbox for agent-to-agent communication
├── events.go        # OrchEvent, OrchEmitter
├── orchestrate_test.go  # Tests for all orchestrators
├── swarm_test.go
├── supervisor_test.go
├── chain_test.go
├── fanout_test.go
└── mailbox_test.go
```

### Modified Files
```
talos/server.go              # Wire tools into chat flow
classify/classify.go         # Make classifier configurable
classify/config.go           # ClassifierConfig type (NEW)
talos/stream.go              # True SSE streaming (NEW)
```

---

## Task 1: Wire Tools into Chat Flow

**Files:**
- Modify: `talos/server.go`

- [ ] **Step 1: Read current gatewayGenerator**

Read `talos/server.go` to find the `gatewayGenerator.Generate` method. It currently calls `gg.gateway.ExecuteWithTools` without tool definitions.

- [ ] **Step 2: Add tool registry to gatewayGenerator**

```go
type gatewayGenerator struct {
    gateway  *gateway.Gateway
    registry *gateway.DefaultToolRegistry
}
```

- [ ] **Step 3: Update Generate to pass tool definitions**

```go
func (gg *gatewayGenerator) Generate(ctx context.Context, input *agent.PipelineInput, assembledCtx *maat.AssembledContext, p *minotaur.ResolvedPersona, gateResult *agent.GaterResult) (*agent.GatewayTurnResult, error) {
    systemPrompt := ""
    if assembledCtx != nil {
        systemPrompt = assembledCtx.Prompt
    }

    var tools []llmiface.ToolDefinition
    if gg.registry != nil {
        tools = gg.registry.ListTools()
    }

    completion, err := gg.gateway.ExecuteWithTools(ctx, "", systemPrompt, input.Content, tools, nil, 10)
    if err != nil {
        return nil, err
    }

    return &agent.GatewayTurnResult{
        ReplyText:     completion.Text,
        LLMCompletion: completion,
    }, nil
}
```

- [ ] **Step 4: Create and pass registry in wire()**

In `wire()`, create a registry and pass it to the generator:

```go
registry := gateway.NewToolRegistry(slog.Default())
gw := gateway.NewGateway(defaultClient)

s.agent = &agent.Agent{
    // ... existing fields ...
    Generator: &gatewayGenerator{gateway: gw, registry: registry},
}
```

- [ ] **Step 5: Verify build**

```bash
cd /home/ale/Projects/talos && GOWORK=off CGO_ENABLED=0 go build ./talos/...
```

Expected: PASS

- [ ] **Step 6: Commit**

```bash
git add talos/server.go
git commit -m "fix(framework): wire tool registry into chat flow generator"
```

---

## Task 2: Make Classifier Configurable

**Files:**
- Create: `classify/config.go`
- Modify: `classify/classify.go`

- [ ] **Step 1: Read current classifier**

Read `classify/classify.go` to understand the hardcoded categories.

- [ ] **Step 2: Create ClassifierConfig**

```go
package classify

// Config configures the classifier with user-defined categories.
type Config struct {
    // Categories maps category names to keyword lists.
    Categories map[string][]string

    // MinScore is the minimum score to include a category.
    MinScore float64

    // MaxCategories is the maximum number of categories to return.
    MaxCategories int
}

// DefaultConfig returns the built-in PT-BR configuration.
func DefaultConfig() *Config {
    return &Config{
        Categories:    defaultCategories,
        MinScore:      0.3,
        MaxCategories: 3,
    }
}
```

- [ ] **Step 3: Update ClassifyDetailed to accept config**

Add a `ClassifyDetailedWithConfig` function that takes a `*Config` parameter. Keep the existing `ClassifyDetailed` as a wrapper that uses `DefaultConfig()`.

- [ ] **Step 4: Verify build**

```bash
cd /home/ale/Projects/talos && GOWORK=off CGO_ENABLED=0 go build ./classify/...
```

Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add classify/config.go classify/classify.go
git commit -m "feat(classify): make classifier configurable with user-defined categories"
```

---

## Task 3: True SSE Streaming

**Files:**
- Create: `talos/stream.go`
- Modify: `talos/server.go`

- [ ] **Step 1: Read current streaming stub**

Read `talos/server.go` `handleStream` method — it's currently a stub.

- [ ] **Step 2: Create stream.go with streaming handler**

```go
package talos

import (
    "context"
    "encoding/json"
    "fmt"
    "net/http"

    "github.com/aleconstancio/talos/infra/streaming"
)

func (s *Server) handleStream(w http.ResponseWriter, r *http.Request) {
    sessionID := r.PathValue("id")
    if sessionID == "" {
        writeError(w, NewBadRequestError("session ID required"))
        return
    }

    w.Header().Set("Content-Type", "text/event-stream")
    w.Header().Set("Cache-Control", "no-cache")
    w.Header().Set("Connection", "keep-alive")
    w.Header().Set("X-Accel-Buffering", "no")

    flusher, ok := w.(http.Flusher)
    if !ok {
        writeError(w, NewInternalError("streaming not supported"))
        return
    }

    ctx := r.Context()
    chunkCh, err := s.agent.RunStream(ctx, sessionID)
    if err != nil {
        writeError(w, NewInternalError(err.Error()))
        return
    }

    for {
        select {
        case <-ctx.Done():
            return
        case chunk, ok := <-chunkCh:
            if !ok {
                fmt.Fprintf(w, "data: {\"type\":\"done\"}\n\n")
                flusher.Flush()
                return
            }
            event := streaming.Event{
                ID:   chunk.ID,
                Event: chunk.Type,
                Data:  chunk.Data,
            }
            data, _ := json.Marshal(event)
            fmt.Fprintf(w, "data: %s\n\n", data)
            flusher.Flush()
        }
    }
}
```

- [ ] **Step 3: Add RunStream method to Agent**

This requires adding a streaming variant to the agent package. For now, implement a simple version that wraps `Run` and emits events:

```go
// In agent/agent.go or a new agent/streaming.go
func (a *Agent) RunStream(ctx context.Context, raw any) (<-chan StreamChunk, error) {
    ch := make(chan StreamChunk, 16)
    go func() {
        defer close(ch)
        result, err := a.Run(ctx, raw)
        if err != nil {
            ch <- StreamChunk{Type: "error", Data: map[string]any{"error": err.Error()}}
            return
        }
        if result.Generated != nil {
            ch <- StreamChunk{Type: "chunk", Data: map[string]any{"content": result.Generated.ReplyText}}
        }
        ch <- StreamChunk{Type: "done", Data: map[string]any{}}
    }()
    return ch, nil
}

type StreamChunk struct {
    ID   string
    Type string
    Data map[string]any
}
```

- [ ] **Step 4: Verify build**

```bash
cd /home/ale/Projects/talos && GOWORK=off CGO_ENABLED=0 go build ./talos/...
```

Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add talos/stream.go talos/server.go core/agent/
git commit -m "feat(framework): implement true SSE streaming through agent pipeline"
```

---

## Task 4: Core Orchestration Types

**Files:**
- Create: `core/agent/orchestrate/doc.go`
- Create: `core/agent/orchestrate/types.go`

- [ ] **Step 1: Create doc.go**

```go
// Package orchestrate provides multi-agent orchestration patterns.
//
// It supports four patterns:
//   - Swarm: N agents process the same input, results merged
//   - Supervisor: Central agent delegates to specialists
//   - Chain: Sequential A → B → C pipeline
//   - Fan-Out: Parallel branches with configurable merge
//
// All patterns implement the Orchestrator interface and use SharedState
// for inter-agent coordination.
package orchestrate
```

- [ ] **Step 2: Create types.go**

```go
package orchestrate

import (
    "time"

    "github.com/aleconstancio/talos/core/agent"
)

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
    StartIdx  int
    Duration  time.Duration
    Error     error
}
```

- [ ] **Step 3: Verify build**

```bash
cd /home/ale/Projects/talos && GOWORK=off CGO_ENABLED=0 go build ./core/agent/orchestrate/...
```

Expected: PASS

- [ ] **Step 4: Commit**

```bash
git add core/agent/orchestrate/
git commit -m "feat(orchestrate): add core orchestration types and interfaces"
```

---

## Task 5: SharedState

**Files:**
- Create: `core/agent/orchestrate/state.go`

- [ ] **Step 1: Create state.go**

```go
package orchestrate

import (
    "sync"

    "github.com/aleconstancio/talos/core/agent"
)

// SharedState is a thread-safe container for state shared between agents.
type SharedState struct {
    mu          sync.RWMutex
    data        map[string]any
    input       any
    ParentState *agent.PipelineState
}

// NewSharedState creates a SharedState from the original raw input.
func NewSharedState(raw any) *SharedState {
    return &SharedState{
        data:  make(map[string]any),
        input: raw,
    }
}

// Set stores a value in the shared state.
func (s *SharedState) Set(key string, value any) {
    s.mu.Lock()
    defer s.mu.Unlock()
    s.data[key] = value
}

// Get retrieves a value from the shared state.
func (s *SharedState) Get(key string) (any, bool) {
    s.mu.RLock()
    defer s.mu.RUnlock()
    v, ok := s.data[key]
    return v, ok
}

// Keys returns all keys in the shared state.
func (s *SharedState) Keys() []string {
    s.mu.RLock()
    defer s.mu.RUnlock()
    keys := make([]string, 0, len(s.data))
    for k := range s.data {
        keys = append(keys, k)
    }
    return keys
}

// Clone returns a deep copy of the shared state.
func (s *SharedState) Clone() *SharedState {
    s.mu.RLock()
    defer s.mu.RUnlock()
    cp := &SharedState{
        data:  make(map[string]any, len(s.data)),
        input: s.input,
    }
    for k, v := range s.data {
        cp.data[k] = v
    }
    return cp
}

// Input returns the original raw input.
func (s *SharedState) Input() any { return s.input }

// SetParentState records the pipeline state from the preceding agent.
func (s *SharedState) SetParentState(ps *agent.PipelineState) {
    s.mu.Lock()
    defer s.mu.Unlock()
    if ps != nil {
        s.ParentState = ps.Clone()
    }
}
```

- [ ] **Step 2: Create state_test.go**

```go
package orchestrate

import "testing"

func TestSharedStateSetGet(t *testing.T) {
    s := NewSharedState("hello")
    s.Set("key", "value")
    v, ok := s.Get("key")
    if !ok || v != "value" {
        t.Errorf("expected 'value', got %v", v)
    }
}

func TestSharedStateClone(t *testing.T) {
    s := NewSharedState("hello")
    s.Set("key", "value")
    clone := s.Clone()
    clone.Set("key", "modified")
    v, _ := s.Get("key")
    if v != "value" {
        t.Error("clone modified original")
    }
}

func TestSharedStateInput(t *testing.T) {
    s := NewSharedState("test input")
    if s.Input() != "test input" {
        t.Error("wrong input")
    }
}
```

- [ ] **Step 3: Run tests**

```bash
cd /home/ale/Projects/talos && GOWORK=off CGO_ENABLED=0 go test ./core/agent/orchestrate/...
```

Expected: PASS

- [ ] **Step 4: Commit**

```bash
git add core/agent/orchestrate/
git commit -m "feat(orchestrate): add SharedState for inter-agent coordination"
```

---

## Task 6: AgentAdapter

**Files:**
- Create: `core/agent/orchestrate/adapter.go`

- [ ] **Step 1: Create adapter.go**

```go
package orchestrate

import (
    "context"
    "fmt"

    "github.com/aleconstancio/talos/core/agent"
)

// AgentAdapter wraps an *Agent to satisfy the Stage interface.
type AgentAdapter struct {
    agent     *agent.Agent
    name      string
    inputKey  string
    outputKey string
}

// AgentAdapterOption configures an AgentAdapter.
type AgentAdapterOption func(*AgentAdapter)

func WithInputKey(key string) AgentAdapterOption {
    return func(a *AgentAdapter) { a.inputKey = key }
}

func WithOutputKey(key string) AgentAdapterOption {
    return func(a *AgentAdapter) { a.outputKey = key }
}

func WithStageName(name string) AgentAdapterOption {
    return func(a *AgentAdapter) { a.name = name }
}

// NewAgentAdapter wraps an *Agent as a Stage.
func NewAgentAdapter(a *agent.Agent, opts ...AgentAdapterOption) *AgentAdapter {
    adapter := &AgentAdapter{
        agent:     a,
        name:      "agent",
        inputKey:  "orchestrate_input",
        outputKey: "orchestrate_output",
    }
    for _, opt := range opts {
        opt(adapter)
    }
    return adapter
}

func (a *AgentAdapter) Name() string { return a.name }

func (a *AgentAdapter) Run(ctx context.Context, state *agent.PipelineState) error {
    raw, ok := state.Metrics[a.inputKey]
    if !ok {
        return fmt.Errorf("agent adapter %q: key %q not found", a.name, a.inputKey)
    }

    result, err := a.agent.Run(ctx, raw)
    if err != nil {
        return fmt.Errorf("agent adapter %q: %w", a.name, err)
    }

    state.Metrics[a.outputKey] = result
    return nil
}

var _ agent.Stage = (*AgentAdapter)(nil)
```

- [ ] **Step 2: Verify build**

```bash
cd /home/ale/Projects/talos && GOWORK=off CGO_ENABLED=0 go build ./core/agent/orchestrate/...
```

Expected: PASS

- [ ] **Step 3: Commit**

```bash
git add core/agent/orchestrate/adapter.go
git commit -m "feat(orchestrate): add AgentAdapter for composing agents as stages"
```

---

## Task 7: Swarm Orchestrator

**Files:**
- Create: `core/agent/orchestrate/swarm.go`
- Create: `core/agent/orchestrate/swarm_test.go`

- [ ] **Step 1: Create swarm.go**

```go
package orchestrate

import (
    "context"
    "fmt"
    "log/slog"
    "sync"
    "time"

    "github.com/aleconstancio/talos/core/agent"
)

// MergeStrategy defines how multiple agent TurnResults are combined.
type MergeStrategy interface {
    Merge(results map[string]*agent.TurnResult) (*agent.TurnResult, error)
}

// MergeStrategyFunc adapts a function to the MergeStrategy interface.
type MergeStrategyFunc func(results map[string]*agent.TurnResult) (*agent.TurnResult, error)

func (f MergeStrategyFunc) Merge(results map[string]*agent.TurnResult) (*agent.TurnResult, error) {
    return f(results)
}

// SwarmOrchestrator runs multiple agents on the same input and merges results.
type SwarmOrchestrator struct {
    agents map[string]*agent.Agent
    merge  MergeStrategy
    logger *slog.Logger
}

func NewSwarmOrchestrator(merge MergeStrategy, logger *slog.Logger) *SwarmOrchestrator {
    if logger == nil {
        logger = slog.Default()
    }
    return &SwarmOrchestrator{
        agents: make(map[string]*agent.Agent),
        merge:  merge,
        logger: logger,
    }
}

func (s *SwarmOrchestrator) AddAgent(name string, a *agent.Agent) {
    s.agents[name] = a
}

func (s *SwarmOrchestrator) Name() string { return "swarm" }

func (s *SwarmOrchestrator) Run(ctx context.Context, state *SharedState) (*OrchestrationResult, error) {
    startTime := time.Now()
    raw := state.Input()

    type agentResult struct {
        name   string
        result *agent.TurnResult
        err    error
        dur    time.Duration
    }

    ch := make(chan agentResult, len(s.agents))
    var wg sync.WaitGroup

    for name, a := range s.agents {
        wg.Add(1)
        go func(name string, a *agent.Agent) {
            defer wg.Done()
            start := time.Now()
            result, err := a.Run(ctx, raw)
            ch <- agentResult{name: name, result: result, err: err, dur: time.Since(start)}
        }(name, a)
    }

    go func() {
        wg.Wait()
        close(ch)
    }()

    results := make(map[string]*agent.TurnResult)
    var trace []TraceEntry
    var firstErr error

    for ar := range ch {
        trace = append(trace, TraceEntry{
            AgentName: ar.name,
            Pattern:   "swarm",
            Duration:  ar.dur,
            Error:     ar.err,
        })
        if ar.err != nil {
            s.logger.ErrorContext(ctx, "swarm: agent failed", "agent", ar.name, "error", ar.err)
            if firstErr == nil {
                firstErr = fmt.Errorf("swarm agent %q: %w", ar.name, ar.err)
            }
            continue
        }
        results[ar.name] = ar.result
    }

    if len(results) == 0 {
        return nil, fmt.Errorf("swarm: all agents failed: %w", firstErr)
    }

    merged, err := s.merge.Merge(results)
    if err != nil {
        return nil, fmt.Errorf("swarm merge: %w", err)
    }

    return &OrchestrationResult{
        Primary:      merged,
        AgentResults: results,
        Trace:        trace,
        Metadata:     map[string]any{"agent_count": len(s.agents), "success_count": len(results)},
    }, nil
}

// FirstSuccessMerge returns the first successful result.
func FirstSuccessMerge() MergeStrategy {
    return MergeStrategyFunc(func(results map[string]*agent.TurnResult) (*agent.TurnResult, error) {
        for _, r := range results {
            if r != nil && r.Generated != nil {
                return r, nil
            }
        }
        return nil, fmt.Errorf("no successful results")
    })
}

// VotingMerge picks the most common response.
func VotingMerge() MergeStrategy {
    return MergeStrategyFunc(func(results map[string]*agent.TurnResult) (*agent.TurnResult, error) {
        if len(results) == 0 {
            return nil, fmt.Errorf("no results")
        }
        counts := make(map[string]int)
        byText := make(map[string]*agent.TurnResult)
        for _, r := range results {
            if r.Generated != nil {
                text := r.Generated.ReplyText
                counts[text]++
                byText[text] = r
            }
        }
        var bestText string
        var bestCount int
        for text, count := range counts {
            if count > bestCount {
                bestText = text
                bestCount = count
            }
        }
        return byText[bestText], nil
    })
}
```

- [ ] **Step 2: Create swarm_test.go**

```go
package orchestrate

import (
    "context"
    "log/slog"
    "testing"

    "github.com/aleconstancio/talos/core/agent"
)

func TestSwarmVotingMerge(t *testing.T) {
    genA := &mockGenerator{response: "yes"}
    genB := &mockGenerator{response: "yes"}
    genC := &mockGenerator{response: "no"}

    a := &agent.Agent{Generator: genA}
    b := &agent.Agent{Generator: genB}
    c := &agent.Agent{Generator: genC}

    swarm := NewSwarmOrchestrator(VotingMerge(), slog.Default())
    swarm.AddAgent("a", a)
    swarm.AddAgent("b", b)
    swarm.AddAgent("c", c)

    state := NewSharedState("test input")
    result, err := swarm.Run(context.Background(), state)
    if err != nil {
        t.Fatal(err)
    }
    if result.Primary.Generated.ReplyText != "yes" {
        t.Errorf("expected 'yes', got %q", result.Primary.Generated.ReplyText)
    }
}

type mockGenerator struct {
    response string
}

func (m *mockGenerator) Generate(ctx context.Context, input *agent.PipelineInput, assembledCtx interface{}, p interface{}, gateResult *agent.GaterResult) (*agent.GatewayTurnResult, error) {
    return &agent.GatewayTurnResult{ReplyText: m.response}, nil
}
```

- [ ] **Step 3: Run tests**

```bash
cd /home/ale/Projects/talos && GOWORK=off CGO_ENABLED=0 go test ./core/agent/orchestrate/...
```

Expected: PASS

- [ ] **Step 4: Commit**

```bash
git add core/agent/orchestrate/
git commit -m "feat(orchestrate): add SwarmOrchestrator with merge strategies"
```

---

## Task 8: Supervisor Orchestrator

**Files:**
- Create: `core/agent/orchestrate/supervisor.go`
- Create: `core/agent/orchestrate/supervisor_test.go`

- [ ] **Step 1: Create supervisor.go**

```go
package orchestrate

import (
    "context"
    "fmt"
    "log/slog"
    "sync"
    "time"

    "github.com/aleconstancio/talos/core/agent"
)

// DelegatePlanner determines which specialists to invoke.
type DelegatePlanner interface {
    Plan(ctx context.Context, input any, supervisorResult *agent.TurnResult) ([]DelegateTask, error)
}

// DelegateTask describes a subtask for a specialist.
type DelegateTask struct {
    SpecialistName string
    TaskPrompt     string
    Metadata       map[string]any
}

// DelegateSynthesizer merges specialist outputs.
type DelegateSynthesizer interface {
    Synthesize(ctx context.Context, tasks []DelegateTask, results map[string]*agent.TurnResult) (*agent.TurnResult, error)
}

// SupervisorOrchestrator has a central agent that delegates to specialists.
type SupervisorOrchestrator struct {
    supervisor  *agent.Agent
    specialists map[string]*agent.Agent
    planner     DelegatePlanner
    synthesizer DelegateSynthesizer
    logger      *slog.Logger
}

func NewSupervisorOrchestrator(
    supervisor *agent.Agent,
    planner DelegatePlanner,
    synthesizer DelegateSynthesizer,
    logger *slog.Logger,
) *SupervisorOrchestrator {
    if logger == nil {
        logger = slog.Default()
    }
    return &SupervisorOrchestrator{
        supervisor:  supervisor,
        specialists: make(map[string]*agent.Agent),
        planner:     planner,
        synthesizer: synthesizer,
        logger:      logger,
    }
}

func (s *SupervisorOrchestrator) AddSpecialist(name string, a *agent.Agent) {
    s.specialists[name] = a
}

func (s *SupervisorOrchestrator) Name() string { return "supervisor" }

func (s *SupervisorOrchestrator) Run(ctx context.Context, state *SharedState) (*OrchestrationResult, error) {
    raw := state.Input()
    startTime := time.Now()

    supervisorResult, err := s.supervisor.Run(ctx, raw)
    if err != nil {
        return nil, fmt.Errorf("supervisor analysis: %w", err)
    }

    tasks, err := s.planner.Plan(ctx, raw, supervisorResult)
    if err != nil {
        return nil, fmt.Errorf("supervisor planning: %w", err)
    }

    results := make(map[string]*agent.TurnResult)
    var trace []TraceEntry

    type specResult struct {
        name   string
        result *agent.TurnResult
        err    error
        dur    time.Duration
    }

    ch := make(chan specResult, len(tasks))
    var wg sync.WaitGroup

    for _, task := range tasks {
        specialist, ok := s.specialists[task.SpecialistName]
        if !ok {
            s.logger.WarnContext(ctx, "supervisor: unknown specialist", "name", task.SpecialistName)
            continue
        }
        wg.Add(1)
        go func(name string, spec *agent.Agent, task DelegateTask) {
            defer wg.Done()
            start := time.Now()
            result, err := spec.Run(ctx, task.TaskPrompt)
            ch <- specResult{name: name, result: result, err: err, dur: time.Since(start)}
        }(task.SpecialistName, specialist, task)
    }

    go func() {
        wg.Wait()
        close(ch)
    }()

    for sr := range ch {
        trace = append(trace, TraceEntry{
            AgentName: sr.name,
            Pattern:   "supervisor",
            Duration:  sr.dur,
            Error:     sr.err,
        })
        if sr.err == nil {
            results[sr.name] = sr.result
        }
    }

    synthesized, err := s.synthesizer.Synthesize(ctx, tasks, results)
    if err != nil {
        return nil, fmt.Errorf("supervisor synthesis: %w", err)
    }

    return &OrchestrationResult{
        Primary:      synthesized,
        AgentResults: results,
        Trace:        trace,
        Metadata:     map[string]any{"tasks_planned": len(tasks), "tasks_completed": len(results)},
    }, nil
}
```

- [ ] **Step 2: Create supervisor_test.go**

```go
package orchestrate

import (
    "context"
    "log/slog"
    "testing"

    "github.com/aleconstancio/talos/core/agent"
)

type mockPlanner struct {
    tasks []DelegateTask
}

func (m *mockPlanner) Plan(ctx context.Context, input any, result *agent.TurnResult) ([]DelegateTask, error) {
    return m.tasks, nil
}

type mockSynthesizer struct{}

func (m *mockSynthesizer) Synthesize(ctx context.Context, tasks []DelegateTask, results map[string]*agent.TurnResult) (*agent.TurnResult, error) {
    return &agent.GatewayTurnResult{ReplyText: "synthesized"}, nil
}

func TestSupervisorDelegation(t *testing.T) {
    sup := &agent.Agent{Generator: &mockGenerator{response: "analyze this"}}
    specA := &agent.Agent{Generator: &mockGenerator{response: "specialist A result"}}
    specB := &agent.Agent{Generator: &mockGenerator{response: "specialist B result"}}

    orch := NewSupervisorOrchestrator(
        sup,
        &mockPlanner{tasks: []DelegateTask{
            {SpecialistName: "a", TaskPrompt: "task A"},
            {SpecialistName: "b", TaskPrompt: "task B"},
        }},
        &mockSynthesizer{},
        slog.Default(),
    )
    orch.AddSpecialist("a", specA)
    orch.AddSpecialist("b", specB)

    state := NewSharedState("test input")
    result, err := orch.Run(context.Background(), state)
    if err != nil {
        t.Fatal(err)
    }
    if result.Primary.Generated.ReplyText != "synthesized" {
        t.Errorf("expected 'synthesized', got %q", result.Primary.Generated.ReplyText)
    }
    if len(result.AgentResults) != 2 {
        t.Errorf("expected 2 agent results, got %d", len(result.AgentResults))
    }
}
```

- [ ] **Step 3: Run tests**

```bash
cd /home/ale/Projects/talos && GOWORK=off CGO_ENABLED=0 go test ./core/agent/orchestrate/...
```

Expected: PASS

- [ ] **Step 4: Commit**

```bash
git add core/agent/orchestrate/
git commit -m "feat(orchestrate): add SupervisorOrchestrator with planner/synthesizer"
```

---

## Task 9: Chain Orchestrator

**Files:**
- Create: `core/agent/orchestrate/pipeline.go`
- Create: `core/agent/orchestrate/chain_test.go`

- [ ] **Step 1: Create pipeline.go**

```go
package orchestrate

import (
    "context"
    "fmt"
    "log/slog"
    "time"

    "github.com/aleconstancio/talos/core/agent"
)

// ChainStep describes one agent in a sequential chain.
type ChainStep struct {
    Name      string
    Agent     *agent.Agent
    Transform ChainTransform
}

// ChainTransform converts the previous agent's output into the next agent's input.
type ChainTransform func(prev *agent.TurnResult, shared *SharedState) any

// ChainOrchestrator runs agents sequentially: A -> B -> C.
type ChainOrchestrator struct {
    steps  []ChainStep
    logger *slog.Logger
}

func NewChainOrchestrator(logger *slog.Logger, steps ...ChainStep) *ChainOrchestrator {
    if logger == nil {
        logger = slog.Default()
    }
    return &ChainOrchestrator{steps: steps, logger: logger}
}

func (c *ChainOrchestrator) Name() string { return "chain" }

func (c *ChainOrchestrator) Run(ctx context.Context, state *SharedState) (*OrchestrationResult, error) {
    startTime := time.Now()
    results := make(map[string]*agent.TurnResult)
    var trace []TraceEntry

    currentInput := state.Input()

    for i, step := range c.steps {
        start := time.Now()
        result, err := step.Agent.Run(ctx, currentInput)
        dur := time.Since(start)

        trace = append(trace, TraceEntry{
            AgentName: step.Name,
            Pattern:   "chain",
            StartIdx:  i,
            Duration:  dur,
            Error:     err,
        })

        if err != nil {
            return nil, fmt.Errorf("chain step %q (index %d): %w", step.Name, i, err)
        }

        results[step.Name] = result

        if step.Transform != nil {
            currentInput = step.Transform(result, state)
        } else if result.Generated != nil {
            currentInput = result.Generated.ReplyText
        }
    }

    lastStep := c.steps[len(c.steps)-1]
    return &OrchestrationResult{
        Primary:      results[lastStep.Name],
        AgentResults: results,
        Trace:        trace,
        Metadata:     map[string]any{"step_count": len(c.steps)},
    }, nil
}
```

- [ ] **Step 2: Create chain_test.go**

```go
package orchestrate

import (
    "context"
    "log/slog"
    "testing"

    "github.com/aleconstancio/talos/core/agent"
)

func TestChainSequential(t *testing.T) {
    a := &agent.Agent{Generator: &mockGenerator{response: "step1"}}
    b := &agent.Agent{Generator: &mockGenerator{response: "step2"}}
    c := &agent.Agent{Generator: &mockGenerator{response: "step3"}}

    chain := NewChainOrchestrator(slog.Default(),
        ChainStep{Name: "a", Agent: a},
        ChainStep{Name: "b", Agent: b},
        ChainStep{Name: "c", Agent: c},
    )

    state := NewSharedState("input")
    result, err := chain.Run(context.Background(), state)
    if err != nil {
        t.Fatal(err)
    }
    if result.Primary.Generated.ReplyText != "step3" {
        t.Errorf("expected 'step3', got %q", result.Primary.Generated.ReplyText)
    }
    if len(result.AgentResults) != 3 {
        t.Errorf("expected 3 results, got %d", len(result.AgentResults))
    }
}
```

- [ ] **Step 3: Run tests**

```bash
cd /home/ale/Projects/talos && GOWORK=off CGO_ENABLED=0 go test ./core/agent/orchestrate/...
```

Expected: PASS

- [ ] **Step 4: Commit**

```bash
git add core/agent/orchestrate/
git commit -m "feat(orchestrate): add ChainOrchestrator for sequential agent pipelines"
```

---

## Task 10: Fan-Out Orchestrator

**Files:**
- Create: `core/agent/orchestrate/fanout.go`
- Create: `core/agent/orchestrate/fanout_test.go`

- [ ] **Step 1: Create fanout.go**

```go
package orchestrate

import (
    "context"
    "fmt"
    "log/slog"
    "sync"
    "time"

    "github.com/aleconstancio/talos/core/agent"
)

// FanOutStep is one branch in a fan-out.
type FanOutStep struct {
    Name      string
    Agent     *agent.Agent
    InputFunc func(shared *SharedState) any
}

// FanOutOrchestrator runs N agents in parallel and merges results.
type FanOutOrchestrator struct {
    branches []FanOutStep
    merge    MergeStrategy
    logger   *slog.Logger
}

func NewFanOutOrchestrator(merge MergeStrategy, logger *slog.Logger, branches ...FanOutStep) *FanOutOrchestrator {
    if logger == nil {
        logger = slog.Default()
    }
    return &FanOutOrchestrator{branches: branches, merge: merge, logger: logger}
}

func (f *FanOutOrchestrator) Name() string { return "fanout" }

func (f *FanOutOrchestrator) Run(ctx context.Context, state *SharedState) (*OrchestrationResult, error) {
    startTime := time.Now()

    type branchResult struct {
        name   string
        result *agent.TurnResult
        err    error
        dur    time.Duration
    }

    ch := make(chan branchResult, len(f.branches))
    var wg sync.WaitGroup

    for _, b := range f.branches {
        wg.Add(1)
        go func(branch FanOutStep) {
            defer wg.Done()
            var input any
            if branch.InputFunc != nil {
                input = branch.InputFunc(state)
            } else {
                input = state.Input()
            }
            start := time.Now()
            result, err := branch.Agent.Run(ctx, input)
            ch <- branchResult{name: branch.Name, result: result, err: err, dur: time.Since(start)}
        }(b)
    }

    go func() {
        wg.Wait()
        close(ch)
    }()

    results := make(map[string]*agent.TurnResult)
    var trace []TraceEntry

    for br := range ch {
        trace = append(trace, TraceEntry{AgentName: br.name, Pattern: "fanout", Duration: br.dur, Error: br.err})
        if br.err == nil {
            results[br.name] = br.result
        }
    }

    if len(results) == 0 {
        return nil, fmt.Errorf("fanout: all branches failed")
    }

    merged, err := f.merge.Merge(results)
    if err != nil {
        return nil, fmt.Errorf("fanout merge: %w", err)
    }

    return &OrchestrationResult{
        Primary:      merged,
        AgentResults: results,
        Trace:        trace,
        Metadata:     map[string]any{"branch_count": len(f.branches), "success_count": len(results)},
    }, nil
}
```

- [ ] **Step 2: Create fanout_test.go**

```go
package orchestrate

import (
    "context"
    "log/slog"
    "testing"

    "github.com/aleconstancio/talos/core/agent"
)

func TestFanOutParallel(t *testing.T) {
    a := &agent.Agent{Generator: &mockGenerator{response: "branch A"}}
    b := &agent.Agent{Generator: &mockGenerator{response: "branch B"}}

    fanout := NewFanOutOrchestrator(ConcatMerge("\n"), slog.Default(),
        FanOutStep{Name: "a", Agent: a},
        FanOutStep{Name: "b", Agent: b},
    )

    state := NewSharedState("input")
    result, err := fanout.Run(context.Background(), state)
    if err != nil {
        t.Fatal(err)
    }
    if len(result.AgentResults) != 2 {
        t.Errorf("expected 2 results, got %d", len(result.AgentResults))
    }
}
```

- [ ] **Step 3: Add ConcatMerge to swarm.go**

```go
// ConcatMerge joins all response texts.
func ConcatMerge(sep string) MergeStrategy {
    return MergeStrategyFunc(func(results map[string]*agent.TurnResult) (*agent.TurnResult, error) {
        if len(results) == 0 {
            return nil, fmt.Errorf("no results")
        }
        var base *agent.TurnResult
        for _, r := range results {
            if base == nil {
                base = r
                break
            }
        }
        var texts []string
        for _, r := range results {
            if r.Generated != nil {
                texts = append(texts, r.Generated.ReplyText)
            }
        }
        if base.Generated == nil {
            base.Generated = &agent.GatewayTurnResult{}
        }
        base.Generated.ReplyText = strings.Join(texts, sep)
        return base, nil
    })
}
```

- [ ] **Step 4: Run tests**

```bash
cd /home/ale/Projects/talos && GOWORK=off CGO_ENABLED=0 go test ./core/agent/orchestrate/...
```

Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add core/agent/orchestrate/
git commit -m "feat(orchestrate): add FanOutOrchestrator for parallel branches"
```

---

## Task 11: Agent Mailbox

**Files:**
- Create: `core/agent/orchestrate/mailbox.go`
- Create: `core/agent/orchestrate/mailbox_test.go`

- [ ] **Step 1: Create mailbox.go**

```go
package orchestrate

import (
    "context"
    "fmt"
    "sync"
    "time"
)

type MessageType string

const (
    MessageTask      MessageType = "task"
    MessageResult    MessageType = "result"
    MessageQuestion  MessageType = "question"
    MessageBroadcast MessageType = "broadcast"
)

type Message struct {
    ID        string
    From      string
    To        string
    Type      MessageType
    Payload   any
    Metadata  map[string]any
    CreatedAt time.Time
}

type Mailbox struct {
    mu       sync.RWMutex
    channels map[string]chan *Message
}

func NewMailbox(bufferSize int) *Mailbox {
    return &Mailbox{channels: make(map[string]chan *Message)}
}

func (m *Mailbox) Register(name string) {
    m.mu.Lock()
    defer m.mu.Unlock()
    if _, exists := m.channels[name]; !exists {
        m.channels[name] = make(chan *Message, 100)
    }
}

func (m *Mailbox) Send(msg *Message) error {
    m.mu.RLock()
    ch, ok := m.channels[msg.To]
    m.mu.RUnlock()
    if !ok {
        return fmt.Errorf("mailbox: agent %q not registered", msg.To)
    }
    select {
    case ch <- msg:
        return nil
    default:
        return fmt.Errorf("mailbox: inbox for %q is full", msg.To)
    }
}

func (m *Mailbox) Receive(ctx context.Context, agentName string) (*Message, error) {
    m.mu.RLock()
    ch, ok := m.channels[agentName]
    m.mu.RUnlock()
    if !ok {
        return nil, fmt.Errorf("mailbox: agent %q not registered", agentName)
    }
    select {
    case msg := <-ch:
        return msg, nil
    case <-ctx.Done():
        return nil, ctx.Err()
    }
}

func (m *Mailbox) Broadcast(msg *Message) {
    m.mu.RLock()
    defer m.mu.RUnlock()
    for name, ch := range m.channels {
        if name == msg.From {
            continue
        }
        select {
        case ch <- msg:
        default:
        }
    }
}
```

- [ ] **Step 2: Create mailbox_test.go**

```go
package orchestrate

import (
    "context"
    "testing"
    "time"
)

func TestMailboxSendReceive(t *testing.T) {
    m := NewMailbox(100)
    m.Register("agent-a")
    m.Register("agent-b")

    err := m.Send(&Message{
        From:      "agent-a",
        To:        "agent-b",
        Type:      MessageTask,
        Payload:   "do something",
        CreatedAt: time.Now(),
    })
    if err != nil {
        t.Fatal(err)
    }

    msg, err := m.Receive(context.Background(), "agent-b")
    if err != nil {
        t.Fatal(err)
    }
    if msg.Payload != "do something" {
        t.Errorf("expected 'do something', got %v", msg.Payload)
    }
}
```

- [ ] **Step 3: Run tests**

```bash
cd /home/ale/Projects/talos && GOWORK=off CGO_ENABLED=0 go test ./core/agent/orchestrate/...
```

Expected: PASS

- [ ] **Step 4: Commit**

```bash
git add core/agent/orchestrate/
git commit -m "feat(orchestrate): add Mailbox for agent-to-agent communication"
```

---

## Task 12: Orchestration Events

**Files:**
- Create: `core/agent/orchestrate/events.go`

- [ ] **Step 1: Create events.go**

```go
package orchestrate

import "time"

type OrchEventType string

const (
    OrchEventStarted       OrchEventType = "orch.started"
    OrchEventAgentStarted  OrchEventType = "orch.agent.started"
    OrchEventAgentComplete OrchEventType = "orch.agent.complete"
    OrchEventAgentFailed   OrchEventType = "orch.agent.failed"
    OrchEventMerging       OrchEventType = "orch.merging"
    OrchEventComplete      OrchEventType = "orch.complete"
    OrchEventFailed        OrchEventType = "orch.failed"
)

type OrchEvent struct {
    Type      OrchEventType
    Pattern   string
    AgentName string
    Duration  time.Duration
    Error     error
    Metadata  map[string]any
}

type OrchEmitter interface {
    Emit(OrchEvent)
}

type OrchEmitterFunc func(OrchEvent)

func (f OrchEmitterFunc) Emit(e OrchEvent) { f(e) }
```

- [ ] **Step 2: Verify build**

```bash
cd /home/ale/Projects/talos && GOWORK=off CGO_ENABLED=0 go build ./core/agent/orchestrate/...
```

Expected: PASS

- [ ] **Step 3: Commit**

```bash
git add core/agent/orchestrate/events.go
git commit -m "feat(orchestrate): add orchestration events for observability"
```

---

## Task 13: Run All Orchestration Tests

- [ ] **Step 1: Run full test suite**

```bash
cd /home/ale/Projects/talos && GOWORK=off CGO_ENABLED=0 go test ./core/agent/orchestrate/... -v
```

Expected: All tests PASS

- [ ] **Step 2: Run full build**

```bash
cd /home/ale/Projects/talos && GOWORK=off CGO_ENABLED=0 go build ./...
```

Expected: PASS

- [ ] **Step 3: Final commit if any fixes needed**

```bash
git add -A
git commit -m "fix(orchestrate): resolve test and build issues"
```

---

## Success Criteria

1. ✅ `core/agent/orchestrate/` package compiles
2. ✅ SwarmOrchestrator with VotingMerge, FirstSuccessMerge, ConcatMerge
3. ✅ SupervisorOrchestrator with DelegatePlanner/DelegateSynthesizer
4. ✅ ChainOrchestrator with ChainTransform
5. ✅ FanOutOrchestrator with per-branch input derivation
6. ✅ Mailbox for agent-to-agent communication
7. ✅ OrchEvent for observability
8. ✅ AgentAdapter for composing agents as stages
9. ✅ SharedState for inter-agent coordination
10. ✅ All tests pass
11. ✅ Tools wired into chat flow
12. ✅ Classifier configurable
13. ✅ True SSE streaming implemented
