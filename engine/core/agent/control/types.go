package control

import (
	"context"
	"encoding/json"
	"time"

	"github.com/urupedev/arandu/v2/behavior/run"
)

// RunStore is the consumer-side run surface control needs. It is satisfied by
// behavior/run.Store implementations and by a dispatching Runtime API service.
type RunStore interface {
	Create(ctx context.Context, req *run.CreateRequest) (run.CreateResult, error)
	Get(ctx context.Context, tenantID, runID string) (*run.Run, error)
	List(ctx context.Context, opts *run.ListOptions) ([]run.Run, error)
	Cancel(ctx context.Context, tenantID, runID string) (*run.Run, error)
}

// RunSummary is the bounded view of a run returned to the model. Run input,
// state and checkpoints stay server-side.
type RunSummary struct {
	ID           string        `json:"id"`
	WorkID       string        `json:"work_id,omitempty"`
	Kind         string        `json:"kind,omitempty"`
	Status       run.RunStatus `json:"status"`
	CheckpointID string        `json:"checkpoint_id,omitempty"`
	Attempts     int           `json:"attempts"`
	MaxAttempts  int           `json:"max_attempts"`
	CostCents    int64         `json:"cost_cents"`
	CreatedAt    time.Time     `json:"created_at"`
	UpdatedAt    time.Time     `json:"updated_at"`
}

// ListRunsInput filters the tenant's runs. TenantID is deliberately absent:
// the tenant comes from the execution context.
type ListRunsInput struct {
	WorkID   string          `json:"work_id,omitempty"`
	Kind     string          `json:"kind,omitempty"`
	Statuses []run.RunStatus `json:"statuses,omitempty"`
	Limit    int             `json:"limit,omitempty"`
}

// ListRunsResult is the bounded run list.
type ListRunsResult struct {
	Runs []RunSummary `json:"runs"`
}

// StartRunInput creates a queued run of a host-registered kind. Input is opaque
// data stored with the run; control never executes it.
type StartRunInput struct {
	Kind           string          `json:"kind"`
	WorkID         string          `json:"work_id,omitempty"`
	Input          json.RawMessage `json:"input,omitempty"`
	IdempotencyKey string          `json:"idempotency_key,omitempty"`
	MaxAttempts    int             `json:"max_attempts,omitempty"`
}

// StartRunResult reports the run and whether this call created it.
type StartRunResult struct {
	Run     RunSummary `json:"run"`
	Created bool       `json:"created"`
}

func (r *StartRunResult) controlAuditIDs() (runID, routineID string) { return r.Run.ID, "" }

// FollowUpInput starts a new run in the parent's work and kind. Instruction
// and Payload are recorded in a parent_run_id envelope; control does not
// interpret them.
type FollowUpInput struct {
	RunID          string          `json:"run_id"`
	Instruction    string          `json:"instruction"`
	Payload        json.RawMessage `json:"payload,omitempty"`
	IdempotencyKey string          `json:"idempotency_key,omitempty"`
	MaxAttempts    int             `json:"max_attempts,omitempty"`
}

// FollowUpResult reports the parent and the new run.
type FollowUpResult struct {
	ParentRunID string     `json:"parent_run_id"`
	Run         RunSummary `json:"run"`
	Created     bool       `json:"created"`
}

func (r *FollowUpResult) controlAuditIDs() (runID, routineID string) { return r.Run.ID, "" }

// CancelRunInput cancels one run. It cannot delete the run.
type CancelRunInput struct {
	RunID  string `json:"run_id"`
	Reason string `json:"reason,omitempty"`
}

// CancelRunResult reports the canceled run. AlreadyCanceled is true for an
// idempotent repeat.
type CancelRunResult struct {
	Run             RunSummary `json:"run"`
	AlreadyCanceled bool       `json:"already_canceled"`
	Reason          string     `json:"reason,omitempty"`
}

func (r *CancelRunResult) controlAuditIDs() (runID, routineID string) { return r.Run.ID, "" }

// InspectUsageInput selects one run or, with an empty RunID, tenant-wide usage.
type InspectUsageInput struct {
	RunID string `json:"run_id,omitempty"`
}

// ContextLayer is one context-accounting bucket reported by the host.
type ContextLayer struct {
	Name   string `json:"name"`
	Tokens int64  `json:"tokens"`
	Source string `json:"source,omitempty"`
}

// Usage is the bounded usage and context report returned by UsageReader.
// TenantID is checked by control and never serialized to the model.
type Usage struct {
	TenantID         string         `json:"-"`
	RunID            string         `json:"run_id,omitempty"`
	PromptTokens     int64          `json:"prompt_tokens"`
	CompletionTokens int64          `json:"completion_tokens"`
	TotalTokens      int64          `json:"total_tokens"`
	CostCents        int64          `json:"cost_cents"`
	ContextTokens    int64          `json:"context_tokens"`
	ContextLimit     int64          `json:"context_limit"`
	Compactions      int            `json:"compactions"`
	Layers           []ContextLayer `json:"context_layers,omitempty"`
	UpdatedAt        time.Time      `json:"updated_at,omitempty"`
}

// UsageReader reports per-run or tenant-wide usage. An empty runID asks for
// aggregate usage. Implementations must scope every lookup by tenantID and set
// Usage.TenantID to that tenant.
type UsageReader interface {
	Usage(ctx context.Context, tenantID, runID string) (Usage, error)
}

// KnowledgeQuery filters project knowledge. Limit is clamped by control.
type KnowledgeQuery struct {
	ProjectID string
	Query     string
	Limit     int
}

// KnowledgeEntry is one read-only project knowledge record. TenantID is
// checked by control and never serialized to the model.
type KnowledgeEntry struct {
	TenantID  string    `json:"-"`
	ID        string    `json:"id"`
	ProjectID string    `json:"project_id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}

// KnowledgeReader reads project knowledge. Implementations must scope every
// lookup by tenantID and set KnowledgeEntry.TenantID on returned entries.
type KnowledgeReader interface {
	ReadProjectKnowledge(ctx context.Context, tenantID string, query KnowledgeQuery) ([]KnowledgeEntry, error)
}

// ReadProjectKnowledgeInput selects a project and optional free-text query.
type ReadProjectKnowledgeInput struct {
	ProjectID string `json:"project_id"`
	Query     string `json:"query,omitempty"`
	Limit     int    `json:"limit,omitempty"`
}

// ReadProjectKnowledgeResult is the bounded knowledge page.
type ReadProjectKnowledgeResult struct {
	Entries []KnowledgeEntry `json:"entries"`
}
