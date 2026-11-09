package variants

import (
	"strings"
	"time"
)

// Scope identifies the tenant and optional workspace that own variant records.
// An empty WorkspaceID scopes records created without a workspace. Lookups
// match the scope exactly, so a workspace-scoped record is not visible from a
// tenant-wide scope.
type Scope struct {
	TenantID    string `json:"tenant_id"`
	WorkspaceID string `json:"workspace_id,omitempty"`
}

// Validate reports whether the scope has a tenant and no NUL separator in its
// identifiers.
func (s Scope) Validate() error {
	if s.TenantID == "" || strings.ContainsRune(s.TenantID, 0) {
		return ErrInvalidScope
	}
	if strings.ContainsRune(s.WorkspaceID, 0) {
		return ErrInvalidScope
	}
	return nil
}

// Status is the lifecycle state of a variant or variant group.
//
// Variants use pending, running, succeeded, failed and canceled. Groups
// additionally use partial when at least one variant succeeded and at least one
// variant failed or was canceled.
type Status string

const (
	// StatusPending means the variant has not started yet.
	StatusPending Status = "pending"
	// StatusRunning means the variant's run is in progress.
	StatusRunning Status = "running"
	// StatusSucceeded means the variant's run completed successfully.
	StatusSucceeded Status = "succeeded"
	// StatusFailed means the variant's run failed.
	StatusFailed Status = "failed"
	// StatusCanceled means the variant was canceled by a caller.
	StatusCanceled Status = "canceled"
	// StatusPartial means a group has both successful and unsuccessful
	// variants. It is never assigned to an individual variant.
	StatusPartial Status = "partial"
)

// Valid reports whether s is a defined status.
func (s Status) Valid() bool {
	switch s {
	case StatusPending, StatusRunning, StatusSucceeded, StatusFailed,
		StatusCanceled, StatusPartial:
		return true
	default:
		return false
	}
}

// Terminal reports whether s is final for a variant or group. Partial is final
// for a group because every variant has settled.
func (s Status) Terminal() bool {
	switch s {
	case StatusSucceeded, StatusFailed, StatusCanceled, StatusPartial:
		return true
	case StatusPending, StatusRunning:
		return false
	default:
		return false
	}
}

// String returns the textual form of the status.
func (s Status) String() string { return string(s) }

// PromptRef identifies the prompt pack and prompt version used by a variant.
// References are metadata; the variants package never resolves or executes
// prompts.
type PromptRef struct {
	PackID   string `json:"pack_id,omitempty"`
	PromptID string `json:"prompt_id,omitempty"`
	Version  string `json:"version,omitempty"`
}

// VariantGroup is a fanout group. Membership is fixed when the group is
// created; every variant is its own durable run.
type VariantGroup struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenant_id"`
	WorkspaceID string    `json:"workspace_id,omitempty"`
	WorkID      string    `json:"work_id,omitempty"`
	Label       string    `json:"label,omitempty"`
	Status      Status    `json:"status"`
	BudgetCents int64     `json:"budget_cents"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Variant is one branch of a fanout group. RunID points at the durable run that
// executes the variant; the group does not own the run. Outputs maps artifact
// identifiers to revisions or hashes and never stores artifact content.
type Variant struct {
	ID          string            `json:"id"`
	GroupID     string            `json:"group_id"`
	TenantID    string            `json:"tenant_id"`
	WorkspaceID string            `json:"workspace_id,omitempty"`
	Label       string            `json:"label"`
	RunID       string            `json:"run_id"`
	Status      Status            `json:"status"`
	Provider    string            `json:"provider,omitempty"`
	Model       string            `json:"model"`
	Prompt      PromptRef         `json:"prompt"`
	Tools       []string          `json:"tools,omitempty"`
	BudgetCents int64             `json:"budget_cents"`
	CostCents   int64             `json:"cost_cents"`
	Outputs     map[string]string `json:"outputs,omitempty"`
	Error       string            `json:"error,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

// VariantRequest describes one branch at group creation.
type VariantRequest struct {
	Label       string    `json:"label"`
	RunID       string    `json:"run_id"`
	Provider    string    `json:"provider,omitempty"`
	Model       string    `json:"model"`
	Prompt      PromptRef `json:"prompt"`
	Tools       []string  `json:"tools,omitempty"`
	BudgetCents int64     `json:"budget_cents"`
}

// CreateGroupRequest fans work out into a new group with fixed membership.
// Idempotency is not handled here; a caller that needs it should create the
// underlying runs with idempotency keys first.
type CreateGroupRequest struct {
	TenantID    string           `json:"tenant_id"`
	WorkspaceID string           `json:"workspace_id,omitempty"`
	WorkID      string           `json:"work_id,omitempty"`
	Label       string           `json:"label,omitempty"`
	BudgetCents int64            `json:"budget_cents"`
	Variants    []VariantRequest `json:"variants"`
}

// VariantOutcome reports the terminal result of one variant run. Outputs are
// artifact references, not content.
type VariantOutcome struct {
	Status    Status            `json:"status"`
	CostCents int64             `json:"cost_cents"`
	Outputs   map[string]string `json:"outputs,omitempty"`
	Error     string            `json:"error,omitempty"`
}

// FusionRequest asks the store to record a new result selected from at least
// two successful parent variants. It records references and provenance only;
// it does not merge code or content.
type FusionRequest struct {
	TenantID    string            `json:"tenant_id"`
	WorkspaceID string            `json:"workspace_id,omitempty"`
	GroupID     string            `json:"group_id"`
	Label       string            `json:"label,omitempty"`
	ParentIDs   []string          `json:"parent_ids"`
	Outputs     map[string]string `json:"outputs,omitempty"`
	Note        string            `json:"note,omitempty"`
}

// FusionResult is the multi-parent record produced by a fusion. Parents are
// snapshots of the variant provenance at fusion time, so later variant changes
// cannot rewrite the record. Outputs identifies the fused result's artifacts;
// no merged content is ever stored here.
type FusionResult struct {
	ID          string            `json:"id"`
	TenantID    string            `json:"tenant_id"`
	WorkspaceID string            `json:"workspace_id,omitempty"`
	GroupID     string            `json:"group_id"`
	Label       string            `json:"label,omitempty"`
	Parents     []FusionParent    `json:"parents"`
	Outputs     map[string]string `json:"outputs,omitempty"`
	Note        string            `json:"note,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
}

// FusionParent is one immutable parent entry in a fusion result.
type FusionParent struct {
	VariantID string            `json:"variant_id"`
	RunID     string            `json:"run_id"`
	Label     string            `json:"label"`
	Status    Status            `json:"status"`
	Provider  string            `json:"provider,omitempty"`
	Model     string            `json:"model"`
	Prompt    PromptRef         `json:"prompt"`
	CostCents int64             `json:"cost_cents"`
	Outputs   map[string]string `json:"outputs,omitempty"`
}
