# Comprehensive Deep Refactoring Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Comprehensive deep refactoring of the Talos repository for improved maintainability, performance, and code quality.

**Architecture:** Five-phase approach: (1) Critical safety & correctness fixes, (2) Architectural improvements, (3) Performance optimizations, (4) Test coverage improvements, (5) Documentation enhancements. Each phase is independently deployable.

**Tech Stack:** Go, sync.RWMutex, doublestar library, golang.org/x/exp/mmap, standard testing package.

---

## File Structure

### Phase 1: Critical Safety & Correctness Fixes

**Modified Files:**
- `engine/core/agent/chain.go` - Add RWMutex to ChainRegistry, implement ChainStep.Parallel
- `engine/core/agent/tools/file.go` - Fix GlobTool `**` support
- `engine/core/agent/agent.go` - No changes (ErrStageTimeout already defined)
- `engine/core/agent/pipeline.go` - Wrap context deadline errors with ErrStageTimeout
- `engine/core/agent/human/approval.go` - Fix memory leak in ApprovalGate
- `engine/core/agent/orchestrate/mailbox.go` - Fix bufferSize parameter
- `engine/core/agent/orchestrate/swarm.go` - Remove unused variable, fix VotingMerge

### Phase 2: Architectural Improvements

**New Files:**
- `engine/core/tool/tool.go` - Canonical Tool interface
- `engine/core/tool/adapter.go` - Adapters for existing implementations
- `engine/core/agent/llmutil/json.go` - Shared JSON cleaning utilities
- `engine/core/agent/debate/config.go` - DebateConfig and patterns
- `engine/core/agent/debate/types.go` - Data types
- `engine/core/agent/debate/events.go` - Event types and emitters
- `engine/core/agent/debate/generator.go` - DebateGenerator implementation
- `engine/core/agent/debate/json.go` - JSON cleaning utilities

**Modified Files:**
- `engine/core/agent/state.go` - Refactor PipelineState to typed registry
- `engine/core/agent/tools/shell/shell.go` - Add LRU cache and lifecycle management
- `engine/core/agent/orchestrate/state.go` - Clarify SharedState vs PipelineState
- `engine/core/agent/defaults.go` - Remove PermissiveGater struct
- `engine/core/agent/gater_structured.go` - Keep NewPermissiveGater() as canonical

### Phase 3: Performance & Efficiency Optimizations

**Modified Files:**
- `engine/core/agent/tools/file.go` - Optimize GrepTool memory usage
- `engine/core/agent/tools/file.go` - Optimize GlobTool with streaming
- `engine/core/agent/tools/shell/shell.go` - Improve session management
- `engine/core/agent/chain.go` - Optimize ChainRegistry concurrency
- `engine/core/agent/pipeline.go` - Rename Metrics to Context/DataBag
- `engine/core/agent/question/question.go` - Make timeout configurable
- `engine/core/agent/chain.go` - Optimize ChainCondition evaluation

### Phase 4: Test Coverage & Quality Improvements

**New Files:**
- `engine/core/agent/comms_test.go` - InMemoryComms tests
- `engine/core/agent/llmutil/json_test.go` - JSON utility tests
- `engine/core/agent/pipeline_bench_test.go` - Pipeline benchmarks
- `engine/core/agent/tools_bench_test.go` - Tool benchmarks
- `engine/core/agent/orchestrate_bench_test.go` - Orchestration benchmarks

**Modified Files:**
- `engine/core/agent/chain_test.go` - Add concurrency tests, condition tests, parallel tests
- `engine/core/agent/agent_test.go` - Add integration tests
- `engine/core/agent/orchestrate/*_test.go` - Add error case tests

### Phase 5: Documentation & Code Style Improvements

**Modified Files:**
- `docs/architecture.md` - Update to reflect current structure
- All `doc.go` files - Improve package documentation
- Throughout codebase - Enhance comments and error messages

---

## Task 1: Fix Data Race in ChainRegistry

**Files:**
- Modify: `engine/core/agent/chain.go:1-100` (add mutex)
- Test: `engine/core/agent/chain_test.go`

- [ ] **Step 1: Add RWMutex to ChainRegistry struct**

```go
// In engine/core/agent/chain.go
type ChainRegistry struct {
    mu       sync.RWMutex
    chains   map[string]*ChainDefinition
    patterns []*regexp.Regexp
}
```

- [ ] **Step 2: Add write lock to Register method**

```go
func (r *ChainRegistry) Register(chain *ChainDefinition) {
    r.mu.Lock()
    defer r.mu.Unlock()
    // existing implementation
}
```

- [ ] **Step 3: Add read locks to read methods**

```go
func (r *ChainRegistry) MatchChain(msg string) *ChainDefinition {
    r.mu.RLock()
    defer r.mu.RUnlock()
    // existing implementation
}

// Similar for MatchChainByKeywords, GetChain, ListChains
```

- [ ] **Step 4: Add goroutine safety documentation**

```go
// ChainRegistry is goroutine-safe. All public methods are protected by sync.RWMutex.
// Register uses write lock, read methods use read locks.
```

- [ ] **Step 5: Write concurrency test**

```go
// In engine/core/agent/chain_test.go
func TestChainRegistry_ConcurrentAccess(t *testing.T) {
    reg := NewChainRegistry()
    var wg sync.WaitGroup
    
    // Start 100 goroutines registering chains
    for i := 0; i < 100; i++ {
        wg.Add(1)
        go func(i int) {
            defer wg.Done()
            chain := &ChainDefinition{Name: fmt.Sprintf("chain_%d", i)}
            reg.Register(chain)
        }(i)
    }
    
    // Start 100 goroutines matching chains
    for i := 0; i < 100; i++ {
        wg.Add(1)
        go func(i int) {
            defer wg.Done()
            reg.MatchChain(fmt.Sprintf("test_%d", i))
        }(i)
    }
    
    wg.Wait()
}
```

- [ ] **Step 6: Run tests with race detector**

Run: `go test -race ./engine/core/agent/... -run TestChainRegistry`
Expected: PASS with no data race warnings

- [ ] **Step 7: Commit**

```bash
git add engine/core/agent/chain.go engine/core/agent/chain_test.go
git commit -m "fix: add RWMutex to ChainRegistry for goroutine safety"
```

---

## Task 2: Fix GlobTool Broken ** Support

**Files:**
- Modify: `engine/core/agent/tools/file.go:261-280` (replace filepath.Glob)
- Test: `engine/core/agent/tools/file_test.go`

- [ ] **Step 1: Add doublestar dependency**

Run: `go get github.com/bmatcuk/doublestar/v4`

- [ ] **Step 2: Write failing test for ** pattern**

```go
// In engine/core/agent/tools/file_test.go
func TestGlobTool_RecursivePattern(t *testing.T) {
    // Create test directory structure
    os.MkdirAll("testdir/sub1/sub2", 0755)
    os.WriteFile("testdir/sub1/sub2/file.txt", []byte("content"), 0644)
    defer os.RemoveAll("testdir")
    
    tool := &GlobTool{}
    result, err := tool.Run(context.Background(), json.RawMessage(`{"pattern": "testdir/**/*.txt"}`))
    
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    
    if !strings.Contains(string(result), "file.txt") {
        t.Errorf("expected to find file.txt, got: %s", result)
    }
}
```

- [ ] **Step 3: Run test to verify it fails**

Run: `go test ./engine/core/agent/tools/... -run TestGlobTool_RecursivePattern`
Expected: FAIL with "no results" or similar

- [ ] **Step 4: Implement doublestar glob**

```go
// In engine/core/agent/tools/file.go
import "github.com/bmatcuk/doublestar/v4"

func (t *GlobTool) Run(ctx context.Context, params json.RawMessage) (tools.ToolResponse, error) {
    var input struct {
        Pattern string `json:"pattern"`
    }
    if err := json.Unmarshal(params, &input); err != nil {
        return tools.ToolResponse{}, err
    }
    
    var matches []string
    err := filepath.Walk(".", func(path string, info os.FileInfo, err error) error {
        if err != nil {
            return err
        }
        if info.IsDir() {
            return nil
        }
        
        matched, err := doublestar.PathMatch(input.Pattern, path)
        if err != nil {
            return err
        }
        if matched {
            matches = append(matches, path)
        }
        return nil
    })
    
    if err != nil {
        return tools.ToolResponse{}, err
    }
    
    return tools.ToolResponse{Content: strings.Join(matches, "\n")}, nil
}
```

- [ ] **Step 5: Run test to verify it passes**

Run: `go test ./engine/core/agent/tools/... -run TestGlobTool_RecursivePattern`
Expected: PASS

- [ ] **Step 6: Add fallback for non-recursive patterns**

```go
// Optimize: use filepath.Glob for simple patterns
if !strings.Contains(input.Pattern, "**") {
    matches, err = filepath.Glob(input.Pattern)
    if err != nil {
        return tools.ToolResponse{}, err
    }
} else {
    // Use doublestar for recursive patterns
    // ... implementation above
}
```

- [ ] **Step 7: Run all glob tests**

Run: `go test ./engine/core/agent/tools/... -run TestGlobTool`
Expected: PASS

- [ ] **Step 8: Commit**

```bash
git add engine/core/agent/tools/file.go engine/core/agent/tools/file_test.go go.mod go.sum
git commit -m "fix: replace filepath.Glob with doublestar for ** support"
```

---

## Task 3: Implement ErrStageTimeout Return

**Files:**
- Modify: `engine/core/agent/pipeline.go:170-194` (wrap deadline errors)
- Test: `engine/core/agent/pipeline_test.go`

- [ ] **Step 1: Write failing test for ErrStageTimeout**

```go
// In engine/core/agent/pipeline_test.go
func TestPipeline_StageTimeout(t *testing.T) {
    // Create a stage that takes too long
    slowStage := &mockStage{
        name: "slow",
        runFunc: func(ctx context.Context, state *PipelineState) error {
            select {
            case <-time.After(2 * time.Second):
                return nil
            case <-ctx.Done():
                return ctx.Err()
            }
        },
    }
    
    pipeline := NewPipeline(
        WithStage(slowStage),
        WithStageTimeout("slow", 100*time.Millisecond),
    )
    
    _, err := pipeline.Run(context.Background(), nil)
    
    if !errors.Is(err, ErrStageTimeout) {
        t.Errorf("expected ErrStageTimeout, got: %v", err)
    }
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./engine/core/agent/... -run TestPipeline_StageTimeout`
Expected: FAIL with "expected ErrStageTimeout"

- [ ] **Step 3: Implement ErrStageTimeout wrapping**

```go
// In engine/core/agent/pipeline.go
if err := stage.Run(pipeCtx, state); err != nil {
    if cancel != nil {
        cancel()
    }
    duration := time.Since(stageStart)
    state.Audit = append(state.Audit, StageAudit{Stage: name, Duration: duration, Error: err})
    p.metrics.RecordStage(name, duration, err)
    p.metrics.RecordTurn(state.TurnID, time.Since(startTime), false)
    p.log().ErrorContext(ctx, "pipeline: stage failed", "stage", name, "duration", duration, "error", err)
    
    // Check if error is due to stage timeout
    if errors.Is(err, context.DeadlineExceeded) && pipeCtx.Err() == context.DeadlineExceeded {
        err = fmt.Errorf("%w: %v", ErrStageTimeout, err)
    }
    
    if p.emitter != nil {
        p.emitter.Emit(StageEvent{
            TurnID: state.TurnID,
            Stage:  name,
            Type:   StageEventFailed,
            Error:  err.Error(),
        })
    }
    return mapToTurnResult(state), fmt.Errorf("pipeline stage %q: %w", name, err)
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./engine/core/agent/... -run TestPipeline_StageTimeout`
Expected: PASS

- [ ] **Step 5: Run all pipeline tests**

Run: `go test ./engine/core/agent/... -run TestPipeline`
Expected: PASS

- [ ] **Step 6: Commit**

```bash
git add engine/core/agent/pipeline.go engine/core/agent/pipeline_test.go
git commit -m "fix: wrap context deadline errors with ErrStageTimeout"
```

---

## Task 4: Fix Memory Leak in ApprovalGate

**Files:**
- Modify: `engine/core/agent/human/approval.go:36-70` (add cleanup)
- Test: `engine/core/agent/human/approval_test.go`

- [ ] **Step 1: Write failing test for memory leak**

```go
// In engine/core/agent/human/approval_test.go
func TestApprovalGate_MemoryLeak(t *testing.T) {
    gate := NewApprovalGate(100 * time.Millisecond)
    
    // Create 100 requests that will timeout
    for i := 0; i < 100; i++ {
        go func() {
            ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
            defer cancel()
            gate.RequestApproval(ctx, "test", "request")
        }()
    }
    
    // Wait for timeouts
    time.Sleep(200 * time.Millisecond)
    
    // Check that timed-out requests are cleaned up
    pending := gate.GetPending()
    if len(pending) > 0 {
        t.Errorf("expected 0 pending requests, got: %d", len(pending))
    }
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./engine/core/agent/human/... -run TestApprovalGate_MemoryLeak`
Expected: FAIL with "expected 0 pending requests"

- [ ] **Step 3: Implement lazy cleanup**

```go
// In engine/core/agent/human/approval.go
func (g *ApprovalGate) GetPending() []*PendingRequest {
    g.mu.Lock()
    defer g.mu.Unlock()
    
    var pending []*PendingRequest
    for id, req := range g.requests {
        if req.Status == Pending {
            // Check if request has timed out
            if time.Since(req.CreatedAt) > 5*time.Minute {
                req.Status = HITLTimeout
                delete(g.requests, id)
            } else {
                pending = append(pending, req)
            }
        }
    }
    return pending
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./engine/core/agent/human/... -run TestApprovalGate_MemoryLeak`
Expected: PASS

- [ ] **Step 5: Run all approval gate tests**

Run: `go test ./engine/core/agent/human/... -run TestApprovalGate`
Expected: PASS

- [ ] **Step 6: Commit**

```bash
git add engine/core/agent/human/approval.go engine/core/agent/human/approval_test.go
git commit -m "fix: add lazy cleanup for timed-out requests in ApprovalGate"
```

---

## Task 5: Fix Mailbox bufferSize Parameter

**Files:**
- Modify: `engine/core/agent/orchestrate/mailbox.go:34-42` (use bufferSize)
- Test: `engine/core/agent/orchestrate/mailbox_test.go`

- [ ] **Step 1: Write failing test for bufferSize**

```go
// In engine/core/agent/orchestrate/mailbox_test.go
func TestMailbox_BufferSize(t *testing.T) {
    mailbox := NewMailbox(10) // Small buffer
    
    // Try to send 15 messages
    for i := 0; i < 15; i++ {
        mailbox.Send(&Message{Content: fmt.Sprintf("msg_%d", i)})
    }
    
    // Check that only 10 messages are queued
    pending := mailbox.GetPending("test")
    if len(pending) > 10 {
        t.Errorf("expected at most 10 messages, got: %d", len(pending))
    }
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./engine/core/agent/orchestrate/... -run TestMailbox_BufferSize`
Expected: FAIL with "expected at most 10 messages"

- [ ] **Step 3: Implement bufferSize in struct**

```go
// In engine/core/agent/orchestrate/mailbox.go
type Mailbox struct {
    mu         sync.RWMutex
    channels   map[string]chan *Message
    bufferSize int
}

func NewMailbox(bufferSize int) *Mailbox {
    return &Mailbox{
        channels:   make(map[string]chan *Message),
        bufferSize: bufferSize,
    }
}

func (m *Mailbox) Register(id string) {
    m.mu.Lock()
    defer m.mu.Unlock()
    
    if _, exists := m.channels[id]; !exists {
        m.channels[id] = make(chan *Message, m.bufferSize)
    }
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./engine/core/agent/orchestrate/... -run TestMailbox_BufferSize`
Expected: PASS

- [ ] **Step 5: Run all mailbox tests**

Run: `go test ./engine/core/agent/orchestrate/... -run TestMailbox`
Expected: PASS

- [ ] **Step 6: Commit**

```bash
git add engine/core/agent/orchestrate/mailbox.go engine/core/agent/orchestrate/mailbox_test.go
git commit -m "fix: use bufferSize parameter in Mailbox instead of hardcoded value"
```

---

## Task 6: Fix SwarmOrchestrator Unused Variable and VotingMerge

**Files:**
- Modify: `engine/core/agent/orchestrate/swarm.go:51-52,146-152`
- Test: `engine/core/agent/orchestrate/swarm_test.go`

- [ ] **Step 1: Remove unused startTime variable**

```go
// In engine/core/agent/orchestrate/swarm.go
func (s *SwarmOrchestrator) Run(ctx context.Context, task string) (*SwarmResult, error) {
    // Remove: startTime := time.Now()
    // Remove: _ = startTime
    // ... rest of implementation
}
```

- [ ] **Step 2: Write failing test for deterministic VotingMerge**

```go
// In engine/core/agent/orchestrate/swarm_test.go
func TestVotingMerge_Deterministic(t *testing.T) {
    candidates := []*Candidate{
        {Text: "option_a", Count: 2},
        {Text: "option_b", Count: 2},
        {Text: "option_c", Count: 2},
    }
    
    // Run multiple times to check determinism
    results := make(map[string]int)
    for i := 0; i < 100; i++ {
        result := VotingMerge(candidates)
        results[result]++
    }
    
    // Should always return the same result (lexicographically first)
    if len(results) != 1 {
        t.Errorf("expected deterministic results, got: %v", results)
    }
}
```

- [ ] **Step 3: Run test to verify it fails**

Run: `go test ./engine/core/agent/orchestrate/... -run TestVotingMerge_Deterministic`
Expected: FAIL with "expected deterministic results"

- [ ] **Step 4: Implement deterministic VotingMerge**

```go
// In engine/core/agent/orchestrate/swarm.go
func VotingMerge(candidates []*Candidate) string {
    if len(candidates) == 0 {
        return ""
    }
    
    // Find max count
    maxCount := 0
    for _, c := range candidates {
        if c.Count > maxCount {
            maxCount = c.Count
        }
    }
    
    // Collect candidates with max count
    var best []*Candidate
    for _, c := range candidates {
        if c.Count == maxCount {
            best = append(best, c)
        }
    }
    
    // Sort by text for determinism
    sort.Slice(best, func(i, j int) bool {
        return best[i].Text < best[j].Text
    })
    
    return best[0].Text
}
```

- [ ] **Step 5: Run test to verify it passes**

Run: `go test ./engine/core/agent/orchestrate/... -run TestVotingMerge_Deterministic`
Expected: PASS

- [ ] **Step 6: Run all swarm tests**

Run: `go test ./engine/core/agent/orchestrate/... -run TestSwarm`
Expected: PASS

- [ ] **Step 7: Commit**

```bash
git add engine/core/agent/orchestrate/swarm.go engine/core/agent/orchestrate/swarm_test.go
git commit -m "fix: remove unused variable and make VotingMerge deterministic"
```

---

## Task 7: Implement ChainStep.Parallel Execution

**Files:**
- Modify: `engine/core/agent/chain.go:239-260` (add parallel execution)
- Test: `engine/core/agent/chain_test.go`

- [ ] **Step 1: Write failing test for parallel execution**

```go
// In engine/core/agent/chain_test.go
func TestChainStep_ParallelExecution(t *testing.T) {
    chain := &ChainDefinition{
        Name: "parallel_chain",
        Steps: []*ChainStep{
            {Tool: "tool1", Parallel: true},
            {Tool: "tool2", Parallel: true},
            {Tool: "tool3", Parallel: false},
        },
    }
    
    registry := NewChainRegistry()
    registry.Register(chain)
    
    // Track execution order
    var mu sync.Mutex
    var order []string
    
    executor := &mockToolExecutor{
        executeFunc: func(ctx context.Context, name string, params any) (any, error) {
            mu.Lock()
            order = append(order, name)
            mu.Unlock()
            time.Sleep(10 * time.Millisecond)
            return nil, nil
        },
    }
    
    // Execute chain
    result, err := ExecuteChain(context.Background(), registry, "parallel_chain", nil, executor)
    
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    
    // tool1 and tool2 should execute in parallel
    // tool3 should execute after them
    if len(order) != 3 {
        t.Errorf("expected 3 tools executed, got: %d", len(order))
    }
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./engine/core/agent/... -run TestChainStep_ParallelExecution`
Expected: FAIL with "expected 3 tools executed"

- [ ] **Step 3: Implement parallel execution**

```go
// In engine/core/agent/chain.go
func executeChain(ctx context.Context, chain *ChainDefinition, params any, executor ToolExecutor) (any, error) {
    var result any
    
    for i, step := range chain.Steps {
        if step.Parallel {
            // Execute parallel steps concurrently
            var wg sync.WaitGroup
            var mu sync.Mutex
            var errs []error
            
            for j := i; j < len(chain.Steps) && chain.Steps[j].Parallel; j++ {
                wg.Add(1)
                go func(s *ChainStep) {
                    defer wg.Done()
                    _, err := executor.ExecuteTool(ctx, s.Tool, params)
                    if err != nil {
                        mu.Lock()
                        errs = append(errs, err)
                        mu.Unlock()
                    }
                }(chain.Steps[j])
                i = j // Skip parallel steps in main loop
            }
            
            wg.Wait()
            
            if len(errs) > 0 {
                return nil, fmt.Errorf("parallel execution failed: %v", errs)
            }
        } else {
            // Execute sequential step
            var err error
            result, err = executor.ExecuteTool(ctx, step.Tool, params)
            if err != nil {
                return nil, err
            }
        }
    }
    
    return result, nil
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./engine/core/agent/... -run TestChainStep_ParallelExecution`
Expected: PASS

- [ ] **Step 5: Run all chain tests**

Run: `go test ./engine/core/agent/... -run TestChain`
Expected: PASS

- [ ] **Step 6: Commit**

```bash
git add engine/core/agent/chain.go engine/core/agent/chain_test.go
git commit -m "feat: implement ChainStep.Parallel execution with error aggregation"
```

---

## Task 8: Create Canonical Tool Interface

**Files:**
- Create: `engine/core/tool/tool.go`
- Create: `engine/core/tool/adapter.go`
- Test: `engine/core/tool/tool_test.go`

- [ ] **Step 1: Create canonical Tool interface**

```go
// In engine/core/tool/tool.go
package tool

import (
    "context"
    "encoding/json"
)

// Tool is the canonical interface for all tools in the system.
type Tool interface {
    // Execute runs the tool with the given parameters.
    Execute(ctx context.Context, params json.RawMessage) (Result, error)
    
    // Name returns the tool's name.
    Name() string
    
    // Description returns the tool's description.
    Description() string
}

// Result represents the output of a tool execution.
type Result struct {
    Content string         `json:"content"`
    Data    any           `json:"data,omitempty"`
    Error   string        `json:"error,omitempty"`
}
```

- [ ] **Step 2: Create adapter for existing BaseTool**

```go
// In engine/core/tool/adapter.go
package tool

import (
    "context"
    "encoding/json"
    
    "github.com/aleconstancio/talos/engine/core/agent/tools"
)

// BaseToolAdapter wraps the existing BaseTool interface.
type BaseToolAdapter struct {
    inner tools.BaseTool
}

func NewBaseToolAdapter(t tools.BaseTool) *BaseToolAdapter {
    return &BaseToolAdapter{inner: t}
}

func (a *BaseToolAdapter) Execute(ctx context.Context, params json.RawMessage) (Result, error) {
    resp, err := a.inner.Run(ctx, params)
    if err != nil {
        return Result{Error: err.Error()}, err
    }
    return Result{Content: resp.Content}, nil
}

func (a *BaseToolAdapter) Name() string {
    return a.inner.Name()
}

func (a *BaseToolAdapter) Description() string {
    return a.inner.Description()
}
```

- [ ] **Step 3: Write test for adapter**

```go
// In engine/core/tool/tool_test.go
func TestBaseToolAdapter(t *testing.T) {
    inner := &mockBaseTool{name: "test_tool"}
    adapter := NewBaseToolAdapter(inner)
    
    if adapter.Name() != "test_tool" {
        t.Errorf("expected name 'test_tool', got: %s", adapter.Name())
    }
    
    result, err := adapter.Execute(context.Background(), json.RawMessage(`{}`))
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    
    if result.Content != "mock response" {
        t.Errorf("expected 'mock response', got: %s", result.Content)
    }
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./engine/core/tool/... -run TestBaseToolAdapter`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add engine/core/tool/
git commit -m "feat: create canonical Tool interface with adapters"
```

---

## Task 9: Extract JSON Cleaning to Shared Utility

**Files:**
- Create: `engine/core/agent/llmutil/json.go`
- Create: `engine/core/agent/llmutil/json_test.go`
- Modify: `engine/core/agent/debate.go:460-486` (remove functions)

- [ ] **Step 1: Create llmutil package with JSON functions**

```go
// In engine/core/agent/llmutil/json.go
package llmutil

import (
    "encoding/json"
    "regexp"
    "strings"
)

// CleanLLMJSON cleans JSON output from LLMs.
// It removes trailing commas, extracts JSON from markdown, and fixes common issues.
func CleanLLMJSON(s string) string {
    // Remove trailing commas
    re := regexp.MustCompile(`,\s*([}\]])`)
    s = re.ReplaceAllString(s, "$1")
    
    // Extract JSON from markdown code blocks
    if strings.Contains(s, "```json") {
        start := strings.Index(s, "```json") + 7
        end := strings.Index(s[start:], "```")
        if end != -1 {
            s = s[start : start+end]
        }
    }
    
    return strings.TrimSpace(s)
}

// ParseJSON parses JSON with cleaning.
func ParseJSON(s string, v any) error {
    cleaned := CleanLLMJSON(s)
    return json.Unmarshal([]byte(cleaned), v)
}
```

- [ ] **Step 2: Write tests for JSON utilities**

```go
// In engine/core/agent/llmutil/json_test.go
func TestCleanLLMJSON(t *testing.T) {
    tests := []struct {
        name     string
        input    string
        expected string
    }{
        {
            name:     "trailing comma",
            input:    `{"key": "value",}`,
            expected: `{"key": "value"}`,
        },
        {
            name:     "markdown code block",
            input:    "```json\n{\"key\": \"value\"}\n```",
            expected: `{"key": "value"}`,
        },
        {
            name:     "nested objects",
            input:    `{"a": {"b": 1,},}`,
            expected: `{"a": {"b": 1}}`,
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := CleanLLMJSON(tt.input)
            if result != tt.expected {
                t.Errorf("expected %q, got %q", tt.expected, result)
            }
        })
    }
}
```

- [ ] **Step 3: Run tests to verify they pass**

Run: `go test ./engine/core/agent/llmutil/... -run TestCleanLLMJSON`
Expected: PASS

- [ ] **Step 4: Update debate.go to use llmutil**

```go
// In engine/core/agent/debate.go
import "github.com/aleconstancio/talos/engine/core/agent/llmutil"

// Replace local cleanLLMJSON calls with llmutil.CleanLLMJSON
// Replace local parseJSON calls with llmutil.ParseJSON
```

- [ ] **Step 5: Remove duplicate functions from debate.go**

```go
// Remove from debate.go:
// - cleanLLMJSON function
// - parseJSON function
```

- [ ] **Step 6: Run debate tests**

Run: `go test ./engine/core/agent/... -run TestDebate`
Expected: PASS

- [ ] **Step 7: Commit**

```bash
git add engine/core/agent/llmutil/ engine/core/agent/debate.go
git commit -m "refactor: extract JSON cleaning to shared llmutil package"
```

---

## Task 10: Improve Shell Lifecycle Management

**Files:**
- Modify: `engine/core/agent/tools/shell/shell.go:19-36` (add LRU cache)
- Test: `engine/core/agent/tools/shell/shell_test.go`

- [ ] **Step 1: Write failing test for LRU cache**

```go
// In engine/core/agent/tools/shell/shell_test.go
func TestShell_LRUCache(t *testing.T) {
    manager := NewShellManager(3) // Max 3 shells
    
    // Create 5 shells
    for i := 0; i < 5; i++ {
        shell := manager.GetShell(fmt.Sprintf("/dir_%d", i))
        shell.Exec("echo test")
    }
    
    // Should only have 3 shells cached
    if len(manager.shells) > 3 {
        t.Errorf("expected at most 3 shells, got: %d", len(manager.shells))
    }
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./engine/core/agent/tools/shell/... -run TestShell_LRUCache`
Expected: FAIL with "expected at most 3 shells"

- [ ] **Step 3: Implement LRU cache**

```go
// In engine/core/agent/tools/shell/shell.go
type ShellManager struct {
    mu       sync.RWMutex
    shells   map[string]*Shell
    order    []string // LRU order
    maxSize  int
}

func NewShellManager(maxSize int) *ShellManager {
    return &ShellManager{
        shells:  make(map[string]*Shell),
        order:   make([]string, 0),
        maxSize: maxSize,
    }
}

func (m *ShellManager) GetShell(workDir string) *Shell {
    m.mu.Lock()
    defer m.mu.Unlock()
    
    if shell, exists := m.shells[workDir]; exists {
        // Move to front (most recently used)
        m.moveToFront(workDir)
        return shell
    }
    
    // Create new shell
    shell := &Shell{
        WorkDir: workDir,
        Cmd:     exec.Command("bash"),
    }
    
    // Evict if at capacity
    if len(m.shells) >= m.maxSize {
        m.evict()
    }
    
    // Add new shell
    m.shells[workDir] = shell
    m.order = append([]string{workDir}, m.order...)
    
    return shell
}

func (m *ShellManager) moveToFront(key string) {
    for i, k := range m.order {
        if k == key {
            m.order = append(m.order[:i], m.order[i+1:]...)
            m.order = append([]string{key}, m.order...)
            return
        }
    }
}

func (m *ShellManager) evict() {
    if len(m.order) == 0 {
        return
    }
    
    // Remove least recently used
    lastKey := m.order[len(m.order)-1]
    m.order = m.order[:len(m.order)-1]
    delete(m.shells, lastKey)
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./engine/core/agent/tools/shell/... -run TestShell_LRUCache`
Expected: PASS

- [ ] **Step 5: Add TTL expiration**

```go
// In engine/core/agent/tools/shell/shell.go
type Shell struct {
    WorkDir  string
    Cmd      *exec.Cmd
    LastUsed time.Time
}

func (m *ShellManager) CleanupIdle(maxIdle time.Duration) {
    m.mu.Lock()
    defer m.mu.Unlock()
    
    now := time.Now()
    for key, shell := range m.shells {
        if now.Sub(shell.LastUsed) > maxIdle {
            delete(m.shells, key)
            // Remove from order
            for i, k := range m.order {
                if k == key {
                    m.order = append(m.order[:i], m.order[i+1:]...)
                    break
                }
            }
        }
    }
}
```

- [ ] **Step 6: Run all shell tests**

Run: `go test ./engine/core/agent/tools/shell/...`
Expected: PASS

- [ ] **Step 7: Commit**

```bash
git add engine/core/agent/tools/shell/shell.go engine/core/agent/tools/shell/shell_test.go
git commit -m "feat: add LRU cache and TTL expiration for shell sessions"
```

---

## Task 11: Optimize GrepTool Memory Usage

**Files:**
- Modify: `engine/core/agent/tools/file.go:361-400` (stream processing)
- Test: `engine/core/agent/tools/file_test.go`

- [ ] **Step 1: Write failing test for memory usage**

```go
// In engine/core/agent/tools/file_test.go
func TestGrepTool_MemoryUsage(t *testing.T) {
    // Create a large file (>1MB)
    largeContent := strings.Repeat("test line\n", 100000)
    os.WriteFile("large_file.txt", []byte(largeContent), 0644)
    defer os.Remove("large_file.txt")
    
    tool := &GrepTool{}
    result, err := tool.Run(context.Background(), json.RawMessage(`{"pattern": "test", "path": "large_file.txt"}`))
    
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    
    if !strings.Contains(string(result), "test line") {
        t.Error("expected to find matching lines")
    }
}
```

- [ ] **Step 2: Run test to verify it passes (baseline)**

Run: `go test ./engine/core/agent/tools/... -run TestGrepTool_MemoryUsage`
Expected: PASS

- [ ] **Step 3: Optimize with streaming**

```go
// In engine/core/agent/tools/file.go
func (t *GrepTool) Run(ctx context.Context, params json.RawMessage) (tools.ToolResponse, error) {
    var input struct {
        Pattern string `json:"pattern"`
        Path    string `json:"path"`
    }
    if err := json.Unmarshal(params, &input); err != nil {
        return tools.ToolResponse{}, err
    }
    
    re, err := regexp.Compile(input.Pattern)
    if err != nil {
        return tools.ToolResponse{}, err
    }
    
    file, err := os.Open(input.Path)
    if err != nil {
        return tools.ToolResponse{}, err
    }
    defer file.Close()
    
    var matches []string
    scanner := bufio.NewScanner(file)
    for scanner.Scan() {
        line := scanner.Text()
        if re.MatchString(line) {
            matches = append(matches, line)
        }
        
        if ctx.Err() != nil {
            return tools.ToolResponse{}, ctx.Err()
        }
    }
    
    return tools.ToolResponse{Content: strings.Join(matches, "\n")}, nil
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./engine/core/agent/tools/... -run TestGrepTool_MemoryUsage`
Expected: PASS

- [ ] **Step 5: Run all grep tests**

Run: `go test ./engine/core/agent/tools/... -run TestGrepTool`
Expected: PASS

- [ ] **Step 6: Commit**

```bash
git add engine/core/agent/tools/file.go engine/core/agent/tools/file_test.go
git commit -m "perf: optimize GrepTool to stream results instead of loading entire file"
```

---

## Task 12: Add Comprehensive Tests for ChainRegistry

**Files:**
- Modify: `engine/core/agent/chain_test.go` (add edge case tests)

- [ ] **Step 1: Add tests for condition evaluation edge cases**

```go
// In engine/core/agent/chain_test.go
func TestEvalCondition_NumericComparisons(t *testing.T) {
    tests := []struct {
        name     string
        left     any
        op       string
        right    any
        expected bool
    }{
        {"int gt float", 5, ">", 4.5, true},
        {"float lt int", 3.5, "<", 4, true},
        {"int gte equal", 5, ">=", 5, true},
        {"float lte equal", 3.5, "<=", 3.5, true},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := evalCondition(tt.left, tt.op, tt.right)
            if result != tt.expected {
                t.Errorf("expected %v, got %v", tt.expected, result)
            }
        })
    }
}

func TestEvalCondition_Truthiness(t *testing.T) {
    tests := []struct {
        name     string
        value    any
        expected bool
    }{
        {"non-empty string", "hello", true},
        {"empty string", "", false},
        {"non-zero int", 42, true},
        {"zero int", 0, false},
        {"nil", nil, false},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := evalCondition(tt.value, "!=", nil)
            if result != tt.expected {
                t.Errorf("expected %v, got %v", tt.expected, result)
            }
        })
    }
}
```

- [ ] **Step 2: Run tests to verify they pass**

Run: `go test ./engine/core/agent/... -run TestEvalCondition`
Expected: PASS

- [ ] **Step 3: Add tests for != operator**

```go
func TestEvalCondition_NotEqual(t *testing.T) {
    tests := []struct {
        name     string
        left     any
        op       string
        right    any
        expected bool
    }{
        {"string not equal", "a", "!=", "b", true},
        {"string equal", "a", "!=", "a", false},
        {"int not equal", 1, "!=", 2, true},
        {"int equal", 1, "!=", 1, false},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := evalCondition(tt.left, tt.op, tt.right)
            if result != tt.expected {
                t.Errorf("expected %v, got %v", tt.expected, result)
            }
        })
    }
}
```

- [ ] **Step 4: Run all condition tests**

Run: `go test ./engine/core/agent/... -run TestEvalCondition`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add engine/core/agent/chain_test.go
git commit -m "test: add comprehensive tests for ChainDefinition condition evaluation"
```

---

## Task 13: Add InMemoryComms Tests

**Files:**
- Create: `engine/core/agent/comms_test.go`

- [ ] **Step 1: Create test file with basic tests**

```go
// In engine/core/agent/comms_test.go
package agent

import (
    "context"
    "sync"
    "testing"
    "time"
)

func TestInMemoryComms_SendReceive(t *testing.T) {
    comms := NewInMemoryComms()
    
    // Subscribe to channel
    ch := comms.Subscribe("test")
    
    // Send message
    err := comms.Send("test", &Message{Content: "hello"})
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    
    // Receive message
    select {
    case msg := <-ch:
        if msg.Content != "hello" {
            t.Errorf("expected 'hello', got: %s", msg.Content)
        }
    case <-time.After(time.Second):
        t.Error("timeout waiting for message")
    }
}

func TestInMemoryComms_Broadcast(t *testing.T) {
    comms := NewInMemoryComms()
    
    // Subscribe multiple clients
    ch1 := comms.Subscribe("test")
    ch2 := comms.Subscribe("test")
    
    // Send message
    comms.Send("test", &Message{Content: "broadcast"})
    
    // Both should receive
    select {
    case <-ch1:
    case <-time.After(time.Second):
        t.Error("timeout waiting for ch1")
    }
    
    select {
    case <-ch2:
    case <-time.After(time.Second):
        t.Error("timeout waiting for ch2")
    }
}

func TestInMemoryComms_ConcurrentAccess(t *testing.T) {
    comms := NewInMemoryComms()
    var wg sync.WaitGroup
    
    // Concurrent sends
    for i := 0; i < 100; i++ {
        wg.Add(1)
        go func(i int) {
            defer wg.Done()
            comms.Send("test", &Message{Content: "msg"})
        }(i)
    }
    
    // Concurrent subscribes
    for i := 0; i < 100; i++ {
        wg.Add(1)
        go func(i int) {
            defer wg.Done()
            comms.Subscribe("test")
        }(i)
    }
    
    wg.Wait()
}
```

- [ ] **Step 2: Run tests to verify they pass**

Run: `go test ./engine/core/agent/... -run TestInMemoryComms`
Expected: PASS

- [ ] **Step 3: Add test for channel full dropping**

```go
func TestInMemoryComms_ChannelFull(t *testing.T) {
    comms := NewInMemoryComms()
    
    // Subscribe with small buffer
    ch := comms.Subscribe("test")
    
    // Send many messages to fill buffer
    for i := 0; i < 100; i++ {
        comms.Send("test", &Message{Content: "msg"})
    }
    
    // Should still receive at least one message
    select {
    case <-ch:
    case <-time.After(time.Second):
        t.Error("timeout waiting for message")
    }
}
```

- [ ] **Step 4: Run all comms tests**

Run: `go test ./engine/core/agent/... -run TestInMemoryComms`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add engine/core/agent/comms_test.go
git commit -m "test: add comprehensive tests for InMemoryComms"
```

---

## Task 14: Update Architecture Documentation

**Files:**
- Modify: `docs/architecture.md`

- [ ] **Step 1: Update package dependency chain**

```markdown
## Package Dependency Chain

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

- [ ] **Step 2: Update cross-project consumers table**

```markdown
## Cross-Project Consumers

| Consumer | Imports |
|----------|---------|
| vico | engine/core/tool, engine/core/agent, engine/core/gateway, engine/core/context |
| maze | engine/core/gateway, engine/behavior/identity, engine/classify, engine/behavior/persona |
```

- [ ] **Step 3: Add missing packages**

```markdown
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
```

- [ ] **Step 4: Commit**

```bash
git add docs/architecture.md
git commit -m "docs: update architecture documentation to reflect current structure"
```

---

## Task 15: Add Performance Benchmarks

**Files:**
- Create: `engine/core/agent/pipeline_bench_test.go`
- Create: `engine/core/agent/tools_bench_test.go`

- [ ] **Step 1: Create pipeline benchmarks**

```go
// In engine/core/agent/pipeline_bench_test.go
package agent

import (
    "context"
    "testing"
)

func BenchmarkPipeline_Simple(b *testing.B) {
    pipeline := NewPipeline(
        WithStage(IngestStage(&mockIngester{})),
        WithStage(GenerateStage(&mockGenerator{})),
    )
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        pipeline.Run(context.Background(), "test input")
    }
}

func BenchmarkPipeline_Full(b *testing.B) {
    pipeline := NewPipeline(
        WithStage(IngestStage(&mockIngester{})),
        WithStage(ClassifyStage(&mockClassifier{})),
        WithStage(RetrieveStage(&mockContextAssembler{})),
        WithStage(PersonaStage(&mockPersonaSelector{})),
        WithStage(GateStage(&mockGater{})),
        WithStage(GenerateStage(&mockGenerator{})),
        WithStage(ValidateStage(&mockValidator{})),
    )
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        pipeline.Run(context.Background(), "test input")
    }
}
```

- [ ] **Step 2: Create tool benchmarks**

```go
// In engine/core/agent/tools_bench_test.go
package tools

import (
    "context"
    "testing"
)

func BenchmarkGlobTool_Simple(b *testing.B) {
    tool := &GlobTool{}
    params := []byte(`{"pattern": "*.go"}`)
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        tool.Run(context.Background(), params)
    }
}

func BenchmarkGrepTool_SmallFile(b *testing.B) {
    tool := &GrepTool{}
    params := []byte(`{"pattern": "func", "path": "file.go"}`)
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        tool.Run(context.Background(), params)
    }
}
```

- [ ] **Step 3: Run benchmarks**

Run: `go test -bench=. ./engine/core/agent/... -benchtime=10s`
Expected: Benchmarks complete without errors

- [ ] **Step 4: Commit**

```bash
git add engine/core/agent/pipeline_bench_test.go engine/core/agent/tools_bench_test.go
git commit -m "test: add performance benchmarks for pipeline and tools"
```

---

## Implementation Order

Execute tasks in this order:

1. **Phase 1 (Week 1):** Tasks 1-7 (Critical Safety & Correctness Fixes)
2. **Phase 2 (Weeks 2-3):** Tasks 8-10 (Architectural Improvements)
3. **Phase 3 (Week 4):** Task 11 (Performance Optimizations)
4. **Phase 4 (Weeks 5-6):** Tasks 12-13, 15 (Test Coverage)
5. **Phase 5 (Ongoing):** Task 14 (Documentation)

## Verification

After each task, run:
```bash
go test ./engine/core/...
go vet ./engine/core/...
```

After all tasks, run:
```bash
go test -race ./engine/core/...
go test -bench=. ./engine/core/...
```

## Success Criteria

- All tests pass with race detector
- No data races detected
- Test coverage >80%
- All benchmarks complete without errors
- Documentation updated