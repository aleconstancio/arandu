package run

import (
	"encoding/json"
	"time"
)

// Status is the lifecycle state of a durable run.
type Status string

const (
	// StatusQueued means the run is ready to be claimed by a worker.
	StatusQueued Status = "queued"
	// StatusRunning means a worker holds a valid lease for the run.
	StatusRunning Status = "running"
	// StatusWaiting means the run is paused until an external event arrives.
	StatusWaiting Status = "waiting"
	// StatusBlocked means the run is waiting on a human or policy gate.
	StatusBlocked Status = "blocked"
	// StatusDone means the run completed successfully.
	StatusDone Status = "done"
	// StatusFailed means the run stopped because of an error.
	StatusFailed Status = "failed"
	// StatusCanceled means the run was canceled by a caller.
	StatusCanceled Status = "canceled"
	// StatusExpired means the run exhausted its retry budget.
	StatusExpired Status = "expired"
)

// Valid reports whether s is a defined run status.
func (s Status) Valid() bool {
	switch s {
	case StatusQueued, StatusRunning, StatusWaiting, StatusBlocked,
		StatusDone, StatusFailed, StatusCanceled, StatusExpired:
		return true
	default:
		return false
	}
}

// Terminal reports whether s is a final status.
func (s Status) Terminal() bool {
	switch s {
	case StatusDone, StatusFailed, StatusCanceled, StatusExpired:
		return true
	default:
		return false
	}
}

// Run is a durable unit of agent work.
type Run struct {
	ID                     string          `json:"id"`
	TenantID               string          `json:"tenant_id"`
	WorkID                 string          `json:"work_id,omitempty"`
	Kind                   string          `json:"kind,omitempty"`
	Status                 Status          `json:"status"`
	Input                  json.RawMessage `json:"input,omitempty"`
	State                  json.RawMessage `json:"state,omitempty"`
	StateVersion           uint64          `json:"state_version"`
	CheckpointID           string          `json:"checkpoint_id,omitempty"`
	ParentRunID            string          `json:"parent_run_id,omitempty"`
	ForkedFromCheckpointID string          `json:"forked_from_checkpoint_id,omitempty"`
	Attempts               int             `json:"attempts"`
	MaxAttempts            int             `json:"max_attempts"`
	LeaseOwner             string          `json:"lease_owner,omitempty"`
	LeaseUntil             time.Time       `json:"lease_until,omitempty"`
	CostCents              int64           `json:"cost_cents"`
	CostMicroCents         int64           `json:"cost_micro_cents,omitempty"`
	CreatedAt              time.Time       `json:"created_at"`
	UpdatedAt              time.Time       `json:"updated_at"`
}

// Event is one entry in a run's append-only event log.
type Event struct {
	ID        string          `json:"id"`
	RunID     string          `json:"run_id"`
	Sequence  int64           `json:"sequence"`
	Type      string          `json:"type"`
	Payload   json.RawMessage `json:"payload,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
}

// Checkpoint is a resumable snapshot of a run.
type Checkpoint struct {
	ID                string            `json:"id"`
	RunID             string            `json:"run_id"`
	SnapshotID        string            `json:"snapshot_id,omitempty"`
	Sequence          int64             `json:"sequence"`
	State             json.RawMessage   `json:"state,omitempty"`
	ArtifactRevisions map[string]string `json:"artifact_revisions,omitempty"`
	CreatedAt         time.Time         `json:"created_at"`
}

// CreateRequest describes a new run. Reusing IdempotencyKey within the same
// tenant returns the original run; reusing it with a different request is a
// conflict. An empty IdempotencyKey always creates a new run.
type CreateRequest struct {
	IdempotencyKey string          `json:"idempotency_key,omitempty"`
	TenantID       string          `json:"tenant_id"`
	WorkID         string          `json:"work_id,omitempty"`
	Kind           string          `json:"kind,omitempty"`
	Input          json.RawMessage `json:"input,omitempty"`
	State          json.RawMessage `json:"state,omitempty"`
	// MaxAttempts caps worker claims. Values <= 0 mean unlimited.
	MaxAttempts int `json:"max_attempts,omitempty"`
}

// CreateResult reports the run and whether this call created it. Created is
// false when an idempotency key matched an existing run.
type CreateResult struct {
	Run     *Run `json:"run"`
	Created bool `json:"created"`
}

// ListOptions filters runs. TenantID is required. A zero Limit returns all
// matches. Results are ordered by creation time and then ID.
type ListOptions struct {
	TenantID string   `json:"tenant_id"`
	WorkID   string   `json:"work_id,omitempty"`
	Kind     string   `json:"kind,omitempty"`
	Statuses []Status `json:"statuses,omitempty"`
	Limit    int      `json:"limit,omitempty"`
}

// LeaseRequest claims or renews a worker lease.
type LeaseRequest struct {
	Owner string        `json:"owner"`
	TTL   time.Duration `json:"ttl"`
}

// ResumeRequest validates that a paused run may continue and makes it queued
// again. CheckpointID, when set, must match the run's current checkpoint.
// ArtifactRevisions, when set, must match the checkpoint's recorded revisions;
// a mismatch means the work changed under the run. Rebase skips both checks.
type ResumeRequest struct {
	CheckpointID      string            `json:"checkpoint_id,omitempty"`
	ArtifactRevisions map[string]string `json:"artifact_revisions,omitempty"`
	Rebase            bool              `json:"rebase,omitempty"`
}
