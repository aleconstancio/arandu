package run

import (
	"context"
	"encoding/json"
	"time"

	"github.com/aleconstancio/arandu"
)

// Store persists durable runs, events, checkpoints and leases.
//
// Every method is scoped by tenant; a lookup with the wrong tenant reports
// ErrRunNotFound. Implementations must make Create and Cancel idempotent and
// must assign event sequences monotonically per run.
type Store interface {
	// Create stores a new run or returns the run previously created under the
	// same tenant and idempotency key.
	Create(ctx context.Context, req *CreateRequest) (CreateResult, error)

	// Get returns one run for the tenant.
	Get(ctx context.Context, tenantID, runID string) (*Run, error)

	// List returns runs matching opts.
	List(ctx context.Context, opts *ListOptions) ([]Run, error)

	// AppendEvent appends ev to ev.RunID's log. The store assigns ID, Sequence
	// and CreatedAt and ignores any values supplied for those fields.
	AppendEvent(ctx context.Context, tenantID string, ev *Event) (Event, error)

	// Events returns events after the given sequence, in sequence order.
	Events(ctx context.Context, tenantID, runID string, afterSequence int64) ([]Event, error)

	// SaveCheckpoint stores cp for cp.RunID, assigns its ID and CreatedAt, and
	// makes it the run's current checkpoint and state. A zero Sequence is
	// resolved to the latest event sequence.
	SaveCheckpoint(ctx context.Context, tenantID string, cp *Checkpoint) (Checkpoint, error)

	// LatestCheckpoint returns the most recently saved checkpoint.
	LatestCheckpoint(ctx context.Context, tenantID, runID string) (*Checkpoint, error)

	// Transition moves a run through the lifecycle state machine. Entering
	// running requires Lease or Resume, and final statuses cannot change.
	// Transitioning to the current status is a no-op.
	Transition(ctx context.Context, tenantID, runID string, to Status) (*Run, error)

	// Cancel stops a run. Canceling an already canceled run is a no-op; other
	// final statuses are not cancelable.
	Cancel(ctx context.Context, tenantID, runID string) (*Run, error)

	// Resume validates the run's snapshot and returns it to queued.
	Resume(ctx context.Context, tenantID, runID string, req ResumeRequest) (*Run, error)

	// Lease claims a queued run for a worker or renews/takes over a running
	// run's lease. Each claim increments Attempts.
	Lease(ctx context.Context, tenantID, runID string, req LeaseRequest) (*Run, error)

	// Reap releases expired leases. Runs with attempts remaining return to
	// queued; runs without attempts become expired. It returns the reaped runs.
	Reap(ctx context.Context) ([]Run, error)

	// ListCheckpoints returns all checkpoints saved for runID in save order.
	ListCheckpoints(ctx context.Context, tenantID, runID string) ([]Checkpoint, error)

	// Fork creates a branched queued Run initialized from checkpointID (time-travel).
	Fork(ctx context.Context, tenantID, parentRunID, checkpointID string, req ForkRequest) (*Run, error)

	// RequestApproval records a pending HITL approval and transitions the run to StatusBlocked.
	RequestApproval(ctx context.Context, tenantID, runID string, ap Approval) (Approval, error)

	// SubmitApproval records a human decision and transitions a blocked run back to queued.
	SubmitApproval(ctx context.Context, tenantID, runID string, dec ApprovalDecision) (*Run, error)

	// ListApprovals returns all HITL approvals recorded for runID in creation order.
	ListApprovals(ctx context.Context, tenantID, runID string) ([]Approval, error)

	// PatchState applies an RFC 6902 patch with optimistic concurrency on StateVersion.
	PatchState(ctx context.Context, tenantID, runID string, patch arandu.StatePatch) (uint64, json.RawMessage, error)

	// PutArtifact stores a new version of a named artifact for runID.
	PutArtifact(ctx context.Context, tenantID string, art Artifact) (Artifact, error)

	// GetArtifact loads a single artifact by ID for tenantID.
	GetArtifact(ctx context.Context, tenantID, runID, artifactID string) (*Artifact, error)

	// ListArtifacts lists all artifacts for runID in creation order.
	ListArtifacts(ctx context.Context, tenantID, runID string) ([]Artifact, error)

	// AddUsage increments durable micro-cent cost on a run.
	AddUsage(ctx context.Context, tenantID, runID string, usage arandu.Usage) error

	// ReapTenant releases expired leases for a single tenant (RLS-safe).
	ReapTenant(ctx context.Context, tenantID string) ([]Run, error)
}

// Option configures a MemoryStore.
type Option func(*MemoryStore)

// WithClock injects the time source used for timestamps and lease expiry.
// A nil clock is ignored.
func WithClock(now func() time.Time) Option {
	return func(s *MemoryStore) {
		if now != nil {
			s.now = now
		}
	}
}

var _ Store = (*MemoryStore)(nil)
