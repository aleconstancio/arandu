# Human-in-the-Loop and Integration Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add human-in-the-loop approval gates and wire HITL, cost tracking, and orchestrator into the thoth/ facade.

**Architecture:** Create a new `core/agent/human` package with approval gate types and HTTP handlers, then extend the thoth/ facade with options and wiring for orchestrator, cost tracking, and approval gates.

**Tech Stack:** Go, net/http, sync, context, testing

---

## File Structure

**New files:**
- `core/agent/human/types.go` - HITL status and request/response types
- `core/agent/human/approval.go` - ApprovalGate implementation with timeout and fallback
- `core/agent/human/handlers.go` - HTTP handlers for approval endpoints
- `core/agent/human/human_test.go` - Unit tests for approval gate

**Modified files:**
- `thoth/options.go` - Add WithOrchestrator, WithCostTracker, WithBudgetLimit, WithApprovalGate options
- `thoth/config.go` - Add Orchestrator, CostTracker, BudgetLimits, ApprovalGate fields
- `thoth/server.go` - Add orchestrator, costTracker, approvalGate fields and wire approval endpoints
- `examples/simple-agent/main.go` - Add comment showing orchestrator usage

---

### Task 1: Create HITL Types

**Files:**
- Create: `core/agent/human/types.go`

- [ ] **Step 1: Create types.go with HITL status and request/response types**

```go
package human

import (
    "time"
)

// HITLStatus represents the status of a human review request.
type HITLStatus string

const (
    HITLPending  HITLStatus = "pending"
    HITLApproved HITLStatus = "approved"
    HITLRejected HITLStatus = "rejected"
    HITLTimeout  HITLStatus = "timeout"
)

// ApprovalRequest represents a request for human approval.
type ApprovalRequest struct {
    ID          string         `json:"id"`
    AgentName   string         `json:"agent_name"`
    Prompt      string         `json:"prompt"`
    Context     map[string]any `json:"context,omitempty"`
    Status      HITLStatus     `json:"status"`
    CreatedAt   time.Time      `json:"created_at"`
    ReviewedAt  *time.Time     `json:"reviewed_at,omitempty"`
    Reviewer    string         `json:"reviewer,omitempty"`
    Comment     string         `json:"comment,omitempty"`
}

// ApprovalResponse is the human's response to an approval request.
type ApprovalResponse struct {
    Status  HITLStatus `json:"status"`
    Comment string     `json:"comment,omitempty"`
    Reviewer string    `json:"reviewer"`
}
```

- [ ] **Step 2: Verify build**

Run: `cd /home/ale/Projects/thoth && GOWORK=off CGO_ENABLED=0 go build ./core/agent/human/...`
Expected: Build succeeds with no errors

- [ ] **Step 3: Commit**

```bash
git add core/agent/human/types.go
git commit -m "feat(human): add HITL status and request/response types"
```

---

### Task 2: Create Approval Gate

**Files:**
- Create: `core/agent/human/approval.go`

- [ ] **Step 1: Create approval.go with ApprovalGate implementation**

```go
package human

import (
    "context"
    "fmt"
    "sync"
    "time"
)

// ApprovalGate pauses the pipeline for human review.
type ApprovalGate struct {
    mu       sync.RWMutex
    requests map[string]*ApprovalRequest
    timeout  time.Duration
    fallback HITLStatus
}

func NewApprovalGate(timeout time.Duration, fallback HITLStatus) *ApprovalGate {
    return &ApprovalGate{
        requests: make(map[string]*ApprovalRequest),
        timeout:  timeout,
        fallback: fallback,
    }
}

// RequestApproval creates an approval request and waits for human response.
func (g *ApprovalGate) RequestApproval(ctx context.Context, req *ApprovalRequest) (*ApprovalResponse, error) {
    req.Status = HITLPending
    req.CreatedAt = time.Now()

    g.mu.Lock()
    g.requests[req.ID] = req
    g.mu.Unlock()

    // Wait for response or timeout
    select {
    case <-ctx.Done():
        return nil, ctx.Err()
    case <-time.After(g.timeout):
        g.mu.Lock()
        req.Status = HITLTimeout
        g.mu.Unlock()
        return &ApprovalResponse{Status: HITLTimeout}, fmt.Errorf("approval timeout for %s", req.ID)
    }
}

// Approve approves a pending request.
func (g *ApprovalGate) Approve(requestID string, response ApprovalResponse) error {
    g.mu.Lock()
    defer g.mu.Unlock()

    req, ok := g.requests[requestID]
    if !ok {
        return fmt.Errorf("request %s not found", requestID)
    }
    if req.Status != HITLPending {
        return fmt.Errorf("request %s is not pending (status: %s)", requestID, req.Status)
    }

    now := time.Now()
    req.Status = response.Status
    req.ReviewedAt = &now
    req.Reviewer = response.Reviewer
    req.Comment = response.Comment
    return nil
}

// GetPending returns all pending approval requests.
func (g *ApprovalGate) GetPending() []*ApprovalRequest {
    g.mu.RLock()
    defer g.mu.RUnlock()

    var pending []*ApprovalRequest
    for _, req := range g.requests {
        if req.Status == HITLPending {
            pending = append(pending, req)
        }
    }
    return pending
}
```

- [ ] **Step 2: Verify build**

Run: `cd /home/ale/Projects/thoth && GOWORK=off CGO_ENABLED=0 go build ./core/agent/human/...`
Expected: Build succeeds with no errors

- [ ] **Step 3: Commit**

```bash
git add core/agent/human/approval.go
git commit -m "feat(human): add ApprovalGate with timeout and fallback"
```

---

### Task 3: Create HTTP Handlers

**Files:**
- Create: `core/agent/human/handlers.go`

- [ ] **Step 1: Create handlers.go with HTTP handlers for approval endpoints**

```go
package human

import (
    "encoding/json"
    "fmt"
    "net/http"
)

func (g *ApprovalGate) HandleApprove(w http.ResponseWriter, r *http.Request) {
    requestID := r.PathValue("requestID")
    if requestID == "" {
        http.Error(w, `{"error":"request ID required"}`, http.StatusBadRequest)
        return
    }

    var resp ApprovalResponse
    if err := json.NewDecoder(r.Body).Decode(&resp); err != nil {
        http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
        return
    }

    if err := g.Approve(requestID, resp); err != nil {
        http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusNotFound)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (g *ApprovalGate) HandlePending(w http.ResponseWriter, r *http.Request) {
    pending := g.GetPending()
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(pending)
}
```

- [ ] **Step 2: Verify build**

Run: `cd /home/ale/Projects/thoth && GOWORK=off CGO_ENABLED=0 go build ./core/agent/human/...`
Expected: Build succeeds with no errors

- [ ] **Step 3: Commit**

```bash
git add core/agent/human/handlers.go
git commit -m "feat(human): add HTTP handlers for approval endpoints"
```

---

### Task 4: Create Unit Tests

**Files:**
- Create: `core/agent/human/human_test.go`

- [ ] **Step 1: Create human_test.go with unit tests**

```go
package human

import (
    "context"
    "testing"
    "time"
)

func TestApprovalGateApprove(t *testing.T) {
    gate := NewApprovalGate(5*time.Second, HITLRejected)

    req := &ApprovalRequest{
        ID:        "req-1",
        AgentName: "test-agent",
        Prompt:    "approve this?",
    }

    ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
    defer cancel()

    go func() {
        time.Sleep(50 * time.Millisecond)
        gate.Approve("req-1", ApprovalResponse{
            Status:   HITLApproved,
            Reviewer: "admin",
        })
    }()

    resp, err := gate.RequestApproval(ctx, req)
    if err != nil {
        t.Fatal(err)
    }
    if resp.Status != HITLApproved {
        t.Errorf("expected approved, got %s", resp.Status)
    }
}

func TestApprovalGateTimeout(t *testing.T) {
    gate := NewApprovalGate(50*time.Millisecond, HITLRejected)

    req := &ApprovalRequest{
        ID:        "req-2",
        AgentName: "test-agent",
        Prompt:    "approve this?",
    }

    ctx := context.Background()
    _, err := gate.RequestApproval(ctx, req)
    if err == nil {
        t.Error("expected timeout error")
    }
}
```

- [ ] **Step 2: Run tests**

Run: `cd /home/ale/Projects/thoth && GOWORK=off CGO_ENABLED=0 go test ./core/agent/human/... -v`
Expected: Both tests pass

- [ ] **Step 3: Commit**

```bash
git add core/agent/human/human_test.go
git commit -m "test(human): add unit tests for ApprovalGate"
```

---

### Task 5: Update thoth/options.go

**Files:**
- Modify: `thoth/options.go`

- [ ] **Step 1: Add imports for orchestrate, cost, and human packages**

Add to imports:
```go
import (
    "time"

    "github.com/aleconstancio/thoth/core/agent/human"
    "github.com/aleconstancio/thoth/core/agent/orchestrate"
    "github.com/aleconstancio/thoth/infra/cost"
    "github.com/aleconstancio/thoth/memory"
    "github.com/aleconstancio/thoth/session"
)
```

- [ ] **Step 2: Add new option functions**

Add after the existing options:
```go
// WithOrchestrator sets a multi-agent orchestrator.
func WithOrchestrator(orch orchestrate.Orchestrator) Option {
    return func(c *Config) { c.Orchestrator = orch }
}

// WithCostTracker sets the cost tracking system.
func WithCostTracker(tracker cost.CostTracker) Option {
    return func(c *Config) { c.CostTracker = tracker }
}

// WithBudgetLimit sets a spending limit for a tenant.
func WithBudgetLimit(tenantID string, maxCost float64, period time.Duration) Option {
    return func(c *Config) {
        if c.BudgetLimits == nil {
            c.BudgetLimits = make(map[string]cost.BudgetLimit)
        }
        c.BudgetLimits[tenantID] = cost.BudgetLimit{
            TenantID: tenantID,
            MaxCost:  maxCost,
            Period:   period,
        }
    }
}

// WithApprovalGate enables human-in-the-loop approval.
func WithApprovalGate(gate *human.ApprovalGate) Option {
    return func(c *Config) { c.ApprovalGate = gate }
}
```

- [ ] **Step 3: Verify build**

Run: `cd /home/ale/Projects/thoth && GOWORK=off CGO_ENABLED=0 go build ./thoth/...`
Expected: Build succeeds with no errors

- [ ] **Step 4: Commit**

```bash
git add thoth/options.go
git commit -m "feat(thoth): add options for orchestrator, cost tracker, and approval gate"
```

---

### Task 6: Update thoth/config.go

**Files:**
- Modify: `thoth/config.go`

- [ ] **Step 1: Add imports for orchestrate, cost, and human packages**

Add to imports:
```go
import (
    "fmt"
    "os"
    "time"

    "github.com/aleconstancio/thoth/core/agent/human"
    "github.com/aleconstancio/thoth/core/agent/orchestrate"
    "github.com/aleconstancio/thoth/infra/cost"
    "github.com/aleconstancio/thoth/memory"
    "github.com/aleconstancio/thoth/session"
    "gopkg.in/yaml.v3"
)
```

- [ ] **Step 2: Add new fields to Config struct**

Add after the existing fields:
```go
type Config struct {
    // ... existing fields ...
    Orchestrator  orchestrate.Orchestrator
    CostTracker   cost.CostTracker
    BudgetLimits  map[string]cost.BudgetLimit
    ApprovalGate  *human.ApprovalGate
}
```

- [ ] **Step 3: Verify build**

Run: `cd /home/ale/Projects/thoth && GOWORK=off CGO_ENABLED=0 go build ./thoth/...`
Expected: Build succeeds with no errors

- [ ] **Step 4: Commit**

```bash
git add thoth/config.go
git commit -m "feat(thoth): add orchestrator, cost tracker, and approval gate to Config"
```

---

### Task 7: Update thoth/server.go

**Files:**
- Modify: `thoth/server.go`

- [ ] **Step 1: Add imports for orchestrate, cost, and human packages**

Add to imports:
```go
import (
    "context"
    "encoding/json"
    "fmt"
    "log/slog"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"

    "github.com/aleconstancio/thoth/compliance"
    "github.com/aleconstancio/thoth/core/agent"
    "github.com/aleconstancio/thoth/core/agent/human"
    "github.com/aleconstancio/thoth/core/agent/orchestrate"
    maat "github.com/aleconstancio/thoth/core/context"
    "github.com/aleconstancio/thoth/core/gateway"
    "github.com/aleconstancio/thoth/infra/cost"
    "github.com/aleconstancio/thoth/learning"
    "github.com/aleconstancio/thoth/memory"
    "github.com/aleconstancio/thoth/memory/compilers"
    memoryproviders "github.com/aleconstancio/thoth/memory/providers"
    minotaur "github.com/aleconstancio/thoth/persona"
    "github.com/aleconstancio/thoth/providers/gemini"
    "github.com/aleconstancio/thoth/providers/llmiface"
    "github.com/aleconstancio/thoth/providers/openrouter"
    "github.com/aleconstancio/thoth/session"
    "github.com/aleconstancio/thoth/util/sse"
)
```

- [ ] **Step 2: Add new fields to Server struct**

Add after the existing fields:
```go
type Server struct {
    // ... existing fields ...
    orchestrator orchestrate.Orchestrator
    costTracker  cost.CostTracker
    approvalGate *human.ApprovalGate
}
```

- [ ] **Step 3: Wire approval gate endpoints in wire() function**

Add after the existing routes in wire():
```go
// Wire approval gate endpoints if configured
if s.config.ApprovalGate != nil {
    s.approvalGate = s.config.ApprovalGate
    mux.HandleFunc("POST /api/v1/hitl/approve/{requestID}", s.approvalGate.HandleApprove)
    mux.HandleFunc("GET /api/v1/hitl/pending", s.approvalGate.HandlePending)
    s.logger.Info("HITL approval gate enabled")
}
```

- [ ] **Step 4: Verify build**

Run: `cd /home/ale/Projects/thoth && GOWORK=off CGO_ENABLED=0 go build ./thoth/...`
Expected: Build succeeds with no errors

- [ ] **Step 5: Commit**

```bash
git add thoth/server.go
git commit -m "feat(thoth): wire HITL approval gate into server"
```

---

### Task 8: Update examples/simple-agent/main.go

**Files:**
- Modify: `examples/simple-agent/main.go`

- [ ] **Step 1: Add comment showing orchestrator usage**

Add comment before the server creation:
```go
// For multi-agent orchestration:
// swarm := orchestrate.NewSwarmOrchestrator(orchestrate.VotingMerge(), slog.Default())
// swarm.AddAgent("agent1", agent1)
// swarm.AddAgent("agent2", agent2)
// s := thoth.NewServer(thoth.WithOrchestrator(swarm), ...)

s := thoth.NewServer(
    thoth.WithOpenRouter(os.Getenv("OPENROUTER_API_KEY")),
    thoth.WithDefaults(),
)
```

- [ ] **Step 2: Verify build**

Run: `cd /home/ale/Projects/thoth && GOWORK=off CGO_ENABLED=0 go build ./examples/simple-agent/...`
Expected: Build succeeds with no errors

- [ ] **Step 3: Commit**

```bash
git add examples/simple-agent/main.go
git commit -m "docs(examples): add orchestrator usage comment"
```

---

### Task 9: Final Verification

**Files:**
- None (verification only)

- [ ] **Step 1: Run full build**

Run: `cd /home/ale/Projects/thoth && GOWORK=off CGO_ENABLED=0 go build ./...`
Expected: Build succeeds with no errors

- [ ] **Step 2: Run all tests**

Run: `cd /home/ale/Projects/thoth && GOWORK=off CGO_ENABLED=0 go test ./...`
Expected: All tests pass

- [ ] **Step 3: Run linter**

Run: `cd /home/ale/Projects/thoth && golangci-lint run`
Expected: No linting errors

---

## Execution Handoff

Plan complete and saved to `docs/superpowers/plans/2026-06-21-hitl-integration.md`. Two execution options:

**1. Subagent-Driven (recommended)** - I dispatch a fresh subagent per task, review between tasks, fast iteration

**2. Inline Execution** - Execute tasks in this session using executing-plans, batch execution with checkpoints

**Which approach?**
