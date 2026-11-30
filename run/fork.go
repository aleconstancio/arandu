package run

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/aleconstancio/probat"
)

// ApprovalStatus tracks the decision state of a human-in-the-loop tool approval.
type ApprovalStatus string

// Approval lifecycle states.
const (
	ApprovalPending  ApprovalStatus = "pending"
	ApprovalApproved ApprovalStatus = "approved"
	ApprovalRejected ApprovalStatus = "rejected"
)

// Approval represents a durable pending or decided HITL tool approval request.
type Approval struct {
	ID        string          `json:"id"`
	RunID     string          `json:"run_id"`
	TenantID  string          `json:"tenant_id"`
	CallID    string          `json:"call_id"`
	ToolName  string          `json:"tool_name"`
	Arguments json.RawMessage `json:"arguments,omitempty"`
	Reason    string          `json:"reason"`
	Status    ApprovalStatus  `json:"status"`
	DecidedBy string          `json:"decided_by,omitempty"`
	Note      string          `json:"note,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
	DecidedAt *time.Time      `json:"decided_at,omitempty"`
}

// ApprovalDecision records a human decision on a pending Approval.
type ApprovalDecision struct {
	ApprovalID string `json:"approval_id"`
	Approved   bool   `json:"approved"`
	DecidedBy  string `json:"decided_by"`
	Note       string `json:"note,omitempty"`
}

// ForkRequest configures creating a branched Run from an existing checkpoint (time-travel).
type ForkRequest struct {
	WorkID      string          `json:"work_id,omitempty"`
	Kind        string          `json:"kind,omitempty"`
	State       json.RawMessage `json:"state,omitempty"`
	MaxAttempts int             `json:"max_attempts,omitempty"`
}

func newID(prefix string) string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return prefix + hex.EncodeToString(b[:])
}

// Fork creates a new queued Run initialized from checkpointID of parentRunID.
func (s *MemoryStore) Fork(_ context.Context, tenantID, parentRunID, checkpointID string, req ForkRequest) (*Run, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	parentSR, ok := s.runs[runStorageKey(tenantID, parentRunID)]
	if !ok || parentSR.run.TenantID != tenantID {
		return nil, ErrRunNotFound
	}

	var target *Checkpoint
	for i := range parentSR.checkpoints {
		if parentSR.checkpoints[i].ID == checkpointID {
			target = &parentSR.checkpoints[i]
			break
		}
	}
	if target == nil {
		return nil, ErrCheckpointNotFound
	}

	now := s.now()
	state := target.State
	if len(req.State) > 0 {
		state = req.State
	}
	kind := parentSR.run.Kind
	if req.Kind != "" {
		kind = req.Kind
	}
	workID := parentSR.run.WorkID
	if req.WorkID != "" {
		workID = req.WorkID
	}
	maxAttempts := parentSR.run.MaxAttempts
	if req.MaxAttempts > 0 {
		maxAttempts = req.MaxAttempts
	}

	forked := Run{
		ID:                     newID("run_"),
		TenantID:               tenantID,
		WorkID:                 workID,
		Kind:                   kind,
		Status:                 StatusQueued,
		Input:                  append(json.RawMessage(nil), parentSR.run.Input...),
		State:                  append(json.RawMessage(nil), state...),
		MaxAttempts:            maxAttempts,
		ParentRunID:            parentRunID,
		ForkedFromCheckpointID: checkpointID,
		CreatedAt:              now,
		UpdatedAt:              now,
	}
	initCP := Checkpoint{
		ID:        newID("cp_"),
		RunID:     forked.ID,
		State:     append(json.RawMessage(nil), state...),
		CreatedAt: now,
	}
	forked.CheckpointID = initCP.ID
	s.runs[runStorageKey(tenantID, forked.ID)] = &storedRun{
		run:         forked,
		checkpoints: []Checkpoint{initCP},
	}
	cp := forked
	return &cp, nil
}

// RequestApproval records a pending Approval and moves the run to StatusBlocked.
func (s *MemoryStore) RequestApproval(_ context.Context, tenantID, runID string, ap Approval) (Approval, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sr, ok := s.runs[runStorageKey(tenantID, runID)]
	if !ok || sr.run.TenantID != tenantID {
		return Approval{}, ErrRunNotFound
	}
	if ap.ID == "" {
		ap.ID = newID("apr_")
	}
	ap.RunID = runID
	ap.TenantID = tenantID
	ap.Status = ApprovalPending
	ap.CreatedAt = s.now()
	sr.approvals = append(sr.approvals, ap)
	sr.run.Status = StatusBlocked
	sr.run.LeaseOwner = ""
	sr.run.LeaseUntil = time.Time{}
	sr.run.UpdatedAt = ap.CreatedAt
	return ap, nil
}

// SubmitApproval records a human decision and transitions a blocked run back to queued.
func (s *MemoryStore) SubmitApproval(_ context.Context, tenantID, runID string, dec ApprovalDecision) (*Run, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sr, ok := s.runs[runStorageKey(tenantID, runID)]
	if !ok || sr.run.TenantID != tenantID {
		return nil, ErrRunNotFound
	}
	found := -1
	for i := range sr.approvals {
		if sr.approvals[i].ID == dec.ApprovalID {
			found = i
			break
		}
	}
	if found < 0 {
		return nil, fmt.Errorf("run: approval %s: %w", dec.ApprovalID, probat.ErrNotFound)
	}
	if sr.approvals[found].Status != ApprovalPending {
		return nil, fmt.Errorf("run: approval %s already decided: %w", dec.ApprovalID, probat.ErrConflict)
	}
	now := s.now()
	if dec.Approved {
		sr.approvals[found].Status = ApprovalApproved
	} else {
		sr.approvals[found].Status = ApprovalRejected
	}
	sr.run.Status = StatusQueued
	sr.approvals[found].DecidedBy = dec.DecidedBy
	sr.approvals[found].Note = dec.Note
	sr.approvals[found].DecidedAt = &now
	sr.run.UpdatedAt = now
	cp := sr.run
	return &cp, nil
}

// ListApprovals returns all HITL approvals recorded for runID.
func (s *MemoryStore) ListApprovals(_ context.Context, tenantID, runID string) ([]Approval, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sr, ok := s.runs[runStorageKey(tenantID, runID)]
	if !ok || sr.run.TenantID != tenantID {
		return nil, ErrRunNotFound
	}
	out := make([]Approval, len(sr.approvals))
	copy(out, sr.approvals)
	return out, nil
}

// PatchState applies an RFC 6902 patch with optimistic concurrency on StateVersion.
func (s *MemoryStore) PatchState(_ context.Context, tenantID, runID string, patch probat.StatePatch) (uint64, json.RawMessage, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sr, ok := s.runs[runStorageKey(tenantID, runID)]
	if !ok || sr.run.TenantID != tenantID {
		return 0, nil, ErrRunNotFound
	}
	if sr.run.StateVersion != patch.BaseVersion {
		return 0, nil, fmt.Errorf("run: state version %d != %d: %w", patch.BaseVersion, sr.run.StateVersion, probat.ErrConflict)
	}
	next, err := probat.ApplyPatch(sr.run.State, patch.Ops)
	if err != nil {
		return 0, nil, fmt.Errorf("%w: %w", probat.ErrValidation, err)
	}
	sr.run.State = next
	sr.run.StateVersion++
	sr.run.UpdatedAt = s.now()
	return sr.run.StateVersion, append(json.RawMessage(nil), next...), nil
}
