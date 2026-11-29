package run

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash"
	"maps"
	"slices"
	"sort"
	"strconv"
	"sync"
	"time"
)

// MemoryStore is an in-process Store. It is safe for concurrent use and keeps
// every run, event and checkpoint until the process exits.
type MemoryStore struct {
	mu      sync.RWMutex
	now     func() time.Time
	runs    map[string]*storedRun
	creates map[string]createRecord
}

type storedRun struct {
	run         Run
	events      []Event
	eventSeq    int64
	checkpoints []Checkpoint
	approvals   []Approval
	artifacts   []Artifact
}

type createRecord struct {
	runKey      string
	fingerprint [sha256.Size]byte
}

// NewMemoryStore creates an empty store. Use WithClock to make lease tests
// deterministic.
func NewMemoryStore(opts ...Option) *MemoryStore {
	s := &MemoryStore{
		now:     time.Now,
		runs:    make(map[string]*storedRun),
		creates: make(map[string]createRecord),
	}
	for _, opt := range opts {
		opt(s)
	}
	if s.now == nil {
		s.now = time.Now
	}
	return s
}

// Create implements Store.
func (s *MemoryStore) Create(_ context.Context, req *CreateRequest) (CreateResult, error) {
	if req == nil {
		return CreateResult{}, fmt.Errorf("%w: request is required", ErrInvalidRequest)
	}
	normalized := *req
	if normalized.MaxAttempts < 0 {
		normalized.MaxAttempts = 0
	}
	req = &normalized
	if req.TenantID == "" {
		return CreateResult{}, fmt.Errorf("%w: tenant id is required", ErrInvalidRequest)
	}
	if err := validateJSON("input", req.Input); err != nil {
		return CreateResult{}, err
	}
	if err := validateJSON("state", req.State); err != nil {
		return CreateResult{}, err
	}
	fingerprint := createFingerprint(req)

	s.mu.Lock()
	defer s.mu.Unlock()

	if req.IdempotencyKey != "" {
		key := idempotencyStorageKey(req.TenantID, req.IdempotencyKey)
		if record, ok := s.creates[key]; ok {
			if record.fingerprint != fingerprint {
				return CreateResult{}, fmt.Errorf("%w: %q", ErrIdempotencyConflict, req.IdempotencyKey)
			}
			stored, ok := s.runs[record.runKey]
			if !ok {
				return CreateResult{}, fmt.Errorf("%w: idempotent run is missing", ErrRunNotFound)
			}
			return CreateResult{Run: cloneRun(stored), Created: false}, nil
		}
	}

	id, err := randomID("run_")
	if err != nil {
		return CreateResult{}, err
	}
	now := s.now()
	stored := &storedRun{
		run: Run{
			ID:          id,
			TenantID:    req.TenantID,
			WorkID:      req.WorkID,
			Kind:        req.Kind,
			Status:      StatusQueued,
			Input:       cloneRaw(req.Input),
			State:       cloneRaw(req.State),
			MaxAttempts: req.MaxAttempts,
			CreatedAt:   now,
			UpdatedAt:   now,
		},
	}
	key := runStorageKey(req.TenantID, id)
	s.runs[key] = stored
	if req.IdempotencyKey != "" {
		s.creates[idempotencyStorageKey(req.TenantID, req.IdempotencyKey)] = createRecord{
			runKey:      key,
			fingerprint: fingerprint,
		}
	}
	return CreateResult{Run: cloneRun(stored), Created: true}, nil
}

// Get implements Store.
func (s *MemoryStore) Get(_ context.Context, tenantID, runID string) (*Run, error) {
	if err := validateScope(tenantID, runID); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()

	stored, err := s.lookup(tenantID, runID)
	if err != nil {
		return nil, err
	}
	return cloneRun(stored), nil
}

// List implements Store.
func (s *MemoryStore) List(_ context.Context, opts *ListOptions) ([]Run, error) {
	if opts == nil {
		return nil, fmt.Errorf("%w: options are required", ErrInvalidRequest)
	}
	if opts.TenantID == "" {
		return nil, fmt.Errorf("%w: tenant id is required", ErrInvalidRequest)
	}
	if opts.Limit < 0 {
		return nil, fmt.Errorf("%w: limit cannot be negative", ErrInvalidRequest)
	}
	for _, status := range opts.Statuses {
		if !status.Valid() {
			return nil, fmt.Errorf("%w: %q", ErrInvalidStatus, status)
		}
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	runs := make([]Run, 0)
	for _, stored := range s.runs {
		item := &stored.run
		if item.TenantID != opts.TenantID {
			continue
		}
		if opts.WorkID != "" && item.WorkID != opts.WorkID {
			continue
		}
		if opts.Kind != "" && item.Kind != opts.Kind {
			continue
		}
		if len(opts.Statuses) > 0 && !slices.Contains(opts.Statuses, item.Status) {
			continue
		}
		runs = append(runs, *cloneRun(stored))
	}

	sort.Slice(runs, func(i, j int) bool {
		if !runs[i].CreatedAt.Equal(runs[j].CreatedAt) {
			return runs[i].CreatedAt.Before(runs[j].CreatedAt)
		}
		return runs[i].ID < runs[j].ID
	})
	if opts.Limit > 0 && len(runs) > opts.Limit {
		runs = runs[:opts.Limit]
	}
	return runs, nil
}

// AppendEvent implements Store.
func (s *MemoryStore) AppendEvent(_ context.Context, tenantID string, ev *Event) (Event, error) {
	if tenantID == "" {
		return Event{}, fmt.Errorf("%w: tenant id is required", ErrInvalidRequest)
	}
	if ev == nil {
		return Event{}, fmt.Errorf("%w: event is required", ErrInvalidEvent)
	}
	if ev.RunID == "" {
		return Event{}, fmt.Errorf("%w: run id is required", ErrInvalidEvent)
	}
	if ev.Type == "" {
		return Event{}, fmt.Errorf("%w: type is required", ErrInvalidEvent)
	}
	if err := validateJSON("payload", ev.Payload); err != nil {
		return Event{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	stored, err := s.lookup(tenantID, ev.RunID)
	if err != nil {
		return Event{}, err
	}
	id, err := randomID("evt_")
	if err != nil {
		return Event{}, err
	}

	stored.eventSeq++
	event := *ev
	event.ID = id
	event.RunID = stored.run.ID
	event.Sequence = stored.eventSeq
	event.CreatedAt = s.now()
	event.Payload = cloneRaw(event.Payload)
	stored.events = append(stored.events, event)
	stored.run.UpdatedAt = event.CreatedAt

	return cloneEvent(&event), nil
}

// Events implements Store.
func (s *MemoryStore) Events(_ context.Context, tenantID, runID string, afterSequence int64) ([]Event, error) {
	if err := validateScope(tenantID, runID); err != nil {
		return nil, err
	}
	if afterSequence < 0 {
		return nil, fmt.Errorf("%w: sequence cannot be negative", ErrInvalidRequest)
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	stored, err := s.lookup(tenantID, runID)
	if err != nil {
		return nil, err
	}
	events := make([]Event, 0, len(stored.events))
	for _, ev := range stored.events {
		if ev.Sequence > afterSequence {
			events = append(events, cloneEvent(&ev))
		}
	}
	return events, nil
}

// SaveCheckpoint implements Store.
func (s *MemoryStore) SaveCheckpoint(_ context.Context, tenantID string, cp *Checkpoint) (Checkpoint, error) {
	if tenantID == "" {
		return Checkpoint{}, fmt.Errorf("%w: tenant id is required", ErrInvalidRequest)
	}
	if cp == nil {
		return Checkpoint{}, fmt.Errorf("%w: checkpoint is required", ErrInvalidCheckpoint)
	}
	if cp.RunID == "" {
		return Checkpoint{}, fmt.Errorf("%w: run id is required", ErrInvalidCheckpoint)
	}
	if cp.Sequence < 0 {
		return Checkpoint{}, fmt.Errorf("%w: sequence cannot be negative", ErrInvalidCheckpoint)
	}
	if err := validateJSON("state", cp.State); err != nil {
		return Checkpoint{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	stored, err := s.lookup(tenantID, cp.RunID)
	if err != nil {
		return Checkpoint{}, err
	}
	if cp.Sequence > stored.eventSeq {
		return Checkpoint{}, fmt.Errorf(
			"%w: sequence %d is ahead of event log %d",
			ErrInvalidCheckpoint, cp.Sequence, stored.eventSeq,
		)
	}
	id, err := randomID("ckpt_")
	if err != nil {
		return Checkpoint{}, err
	}

	checkpoint := *cp
	checkpoint.ID = id
	checkpoint.RunID = stored.run.ID
	if checkpoint.Sequence == 0 {
		checkpoint.Sequence = stored.eventSeq
	}
	checkpoint.CreatedAt = s.now()
	checkpoint.State = cloneRaw(checkpoint.State)
	checkpoint.ArtifactRevisions = maps.Clone(checkpoint.ArtifactRevisions)
	stored.checkpoints = append(stored.checkpoints, checkpoint)

	stored.run.CheckpointID = checkpoint.ID
	stored.run.State = cloneRaw(checkpoint.State)
	stored.run.UpdatedAt = checkpoint.CreatedAt

	return cloneCheckpoint(&checkpoint), nil
}

// LatestCheckpoint implements Store.
func (s *MemoryStore) LatestCheckpoint(_ context.Context, tenantID, runID string) (*Checkpoint, error) {
	if err := validateScope(tenantID, runID); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()

	stored, err := s.lookup(tenantID, runID)
	if err != nil {
		return nil, err
	}
	if len(stored.checkpoints) == 0 {
		return nil, ErrCheckpointNotFound
	}
	last := stored.checkpoints[len(stored.checkpoints)-1]
	cp := cloneCheckpoint(&last)
	return &cp, nil
}

// ListCheckpoints returns every checkpoint for a run in save order.
func (s *MemoryStore) ListCheckpoints(_ context.Context, tenantID, runID string) ([]Checkpoint, error) {
	if err := validateScope(tenantID, runID); err != nil {
		return nil, err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	stored, err := s.lookup(tenantID, runID)
	if err != nil {
		return nil, err
	}
	checkpoints := make([]Checkpoint, 0, len(stored.checkpoints))
	for i := range stored.checkpoints {
		checkpoints = append(checkpoints, cloneCheckpoint(&stored.checkpoints[i]))
	}
	return checkpoints, nil
}

// Transition implements Store.
func (s *MemoryStore) Transition(_ context.Context, tenantID, runID string, to Status) (*Run, error) {
	if err := validateScope(tenantID, runID); err != nil {
		return nil, err
	}
	if !to.Valid() {
		return nil, fmt.Errorf("%w: %q", ErrInvalidStatus, to)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	stored, err := s.lookup(tenantID, runID)
	if err != nil {
		return nil, err
	}
	from := stored.run.Status
	if from == to {
		return cloneRun(stored), nil
	}
	if from.Terminal() {
		return nil, fmt.Errorf("%w: cannot transition from %s to %s", ErrRunTerminal, from, to)
	}
	if to == StatusRunning {
		return nil, fmt.Errorf("%w: use Lease or Resume", ErrLeaseRequired)
	}
	if !canTransition(from, to) {
		return nil, fmt.Errorf("%w: %s to %s", ErrInvalidTransition, from, to)
	}

	stored.run.Status = to
	stored.run.LeaseOwner = ""
	stored.run.LeaseUntil = time.Time{}
	stored.run.UpdatedAt = s.now()
	return cloneRun(stored), nil
}

// Cancel implements Store.
func (s *MemoryStore) Cancel(_ context.Context, tenantID, runID string) (*Run, error) {
	if err := validateScope(tenantID, runID); err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	stored, err := s.lookup(tenantID, runID)
	if err != nil {
		return nil, err
	}
	if stored.run.Status == StatusCanceled {
		return cloneRun(stored), nil
	}
	if stored.run.Status.Terminal() {
		return nil, fmt.Errorf("%w: cannot cancel %s run", ErrRunTerminal, stored.run.Status)
	}

	stored.run.Status = StatusCanceled
	stored.run.LeaseOwner = ""
	stored.run.LeaseUntil = time.Time{}
	stored.run.UpdatedAt = s.now()
	return cloneRun(stored), nil
}

// Resume implements Store.
func (s *MemoryStore) Resume(_ context.Context, tenantID, runID string, req ResumeRequest) (*Run, error) {
	if err := validateScope(tenantID, runID); err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	stored, err := s.lookup(tenantID, runID)
	if err != nil {
		return nil, err
	}
	r := &stored.run
	now := s.now()

	if r.Status.Terminal() {
		return nil, fmt.Errorf("%w: cannot resume %s run", ErrRunTerminal, r.Status)
	}
	if r.Status == StatusRunning && r.LeaseOwner != "" && now.Before(r.LeaseUntil) {
		return nil, fmt.Errorf("%w: %s", ErrLeaseHeld, r.LeaseOwner)
	}
	if err := validateSnapshot(stored, req); err != nil {
		return nil, err
	}
	if r.Attempts >= r.MaxAttempts && r.MaxAttempts > 0 {
		r.Status = StatusExpired
		r.LeaseOwner = ""
		r.LeaseUntil = time.Time{}
		r.UpdatedAt = now
		return nil, fmt.Errorf("%w: %d/%d", ErrAttemptsExhausted, r.Attempts, r.MaxAttempts)
	}
	if r.Status == StatusQueued {
		return cloneRun(stored), nil
	}

	r.Status = StatusQueued
	r.LeaseOwner = ""
	r.LeaseUntil = time.Time{}
	r.UpdatedAt = now
	return cloneRun(stored), nil
}

// Lease implements Store.
func (s *MemoryStore) Lease(_ context.Context, tenantID, runID string, req LeaseRequest) (*Run, error) {
	if err := validateScope(tenantID, runID); err != nil {
		return nil, err
	}
	if req.Owner == "" || req.TTL <= 0 {
		return nil, fmt.Errorf("%w: owner and positive ttl are required", ErrInvalidLease)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	stored, err := s.lookup(tenantID, runID)
	if err != nil {
		return nil, err
	}
	r := &stored.run
	now := s.now()

	switch r.Status {
	case StatusQueued:
		return s.claim(stored, req, now)
	case StatusRunning:
		if r.LeaseOwner != "" && now.Before(r.LeaseUntil) {
			if r.LeaseOwner != req.Owner {
				return nil, fmt.Errorf("%w: %s", ErrLeaseHeld, r.LeaseOwner)
			}
			r.LeaseUntil = now.Add(req.TTL)
			r.UpdatedAt = now
			return cloneRun(stored), nil
		}
		return s.claim(stored, req, now)
	case StatusWaiting, StatusBlocked:
		return nil, fmt.Errorf("%w: %s run requires resume", ErrInvalidTransition, r.Status)
	default:
		return nil, fmt.Errorf("%w: cannot lease %s run", ErrRunTerminal, r.Status)
	}
}

// Reap implements Store.
func (s *MemoryStore) Reap(_ context.Context) ([]Run, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.now()
	reaped := make([]Run, 0)
	for _, stored := range s.runs {
		r := &stored.run
		if r.Status != StatusRunning {
			continue
		}
		if r.LeaseOwner != "" && now.Before(r.LeaseUntil) {
			continue
		}

		r.LeaseOwner = ""
		r.LeaseUntil = time.Time{}
		if r.MaxAttempts > 0 && r.Attempts >= r.MaxAttempts {
			r.Status = StatusExpired
		} else {
			r.Status = StatusQueued
		}
		r.UpdatedAt = now
		reaped = append(reaped, *cloneRun(stored))
	}

	sort.Slice(reaped, func(i, j int) bool {
		return reaped[i].ID < reaped[j].ID
	})
	return reaped, nil
}

func (s *MemoryStore) claim(stored *storedRun, req LeaseRequest, now time.Time) (*Run, error) {
	r := &stored.run
	if r.MaxAttempts > 0 && r.Attempts >= r.MaxAttempts {
		r.Status = StatusExpired
		r.LeaseOwner = ""
		r.LeaseUntil = time.Time{}
		r.UpdatedAt = now
		return nil, fmt.Errorf("%w: %d/%d", ErrAttemptsExhausted, r.Attempts, r.MaxAttempts)
	}

	r.Status = StatusRunning
	r.Attempts++
	r.LeaseOwner = req.Owner
	r.LeaseUntil = now.Add(req.TTL)
	r.UpdatedAt = now
	return cloneRun(stored), nil
}

func (s *MemoryStore) lookup(tenantID, runID string) (*storedRun, error) {
	stored, ok := s.runs[runStorageKey(tenantID, runID)]
	if !ok {
		return nil, ErrRunNotFound
	}
	return stored, nil
}

func validateSnapshot(stored *storedRun, req ResumeRequest) error {
	if req.Rebase {
		return nil
	}
	r := &stored.run
	if req.CheckpointID != "" && req.CheckpointID != r.CheckpointID {
		return fmt.Errorf(
			"%w: run is at checkpoint %q, requested %q",
			ErrSnapshotChanged, r.CheckpointID, req.CheckpointID,
		)
	}
	if len(req.ArtifactRevisions) == 0 || r.CheckpointID == "" {
		return nil
	}

	var current *Checkpoint
	for i := range stored.checkpoints {
		if stored.checkpoints[i].ID == r.CheckpointID {
			current = &stored.checkpoints[i]
			break
		}
	}
	if current == nil {
		return fmt.Errorf("%w: checkpoint %q is missing", ErrSnapshotChanged, r.CheckpointID)
	}
	if !maps.Equal(current.ArtifactRevisions, req.ArtifactRevisions) {
		return fmt.Errorf("%w: artifact revisions differ", ErrSnapshotChanged)
	}
	return nil
}

func validateScope(tenantID, runID string) error {
	if tenantID == "" {
		return fmt.Errorf("%w: tenant id is required", ErrInvalidRequest)
	}
	if runID == "" {
		return fmt.Errorf("%w: run id is required", ErrInvalidRequest)
	}
	return nil
}

func validateJSON(field string, raw json.RawMessage) error {
	if len(raw) == 0 {
		return nil
	}
	if !json.Valid(raw) {
		return fmt.Errorf("%w: %s must be valid JSON", ErrInvalidRequest, field)
	}
	return nil
}

func createFingerprint(req *CreateRequest) [sha256.Size]byte {
	digest := sha256.New()
	writeFingerprintField(digest, []byte(req.WorkID))
	writeFingerprintField(digest, []byte(req.Kind))
	writeFingerprintField(digest, []byte(strconv.Itoa(req.MaxAttempts)))
	writeFingerprintField(digest, req.Input)
	writeFingerprintField(digest, req.State)

	var sum [sha256.Size]byte
	copy(sum[:], digest.Sum(nil))
	return sum
}

func writeFingerprintField(digest hash.Hash, field []byte) {
	_, _ = digest.Write(strconv.AppendInt(nil, int64(len(field)), 10))
	_, _ = digest.Write([]byte{':'})
	_, _ = digest.Write(field)
}

func runStorageKey(tenantID, runID string) string {
	return tenantID + "\x00" + runID
}

func idempotencyStorageKey(tenantID, key string) string {
	return tenantID + "\x00" + key
}

func randomID(prefix string) (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", fmt.Errorf("generate %s id: %w", prefix, err)
	}
	return prefix + hex.EncodeToString(raw[:]), nil
}

func cloneRun(stored *storedRun) *Run {
	out := stored.run
	out.Input = cloneRaw(stored.run.Input)
	out.State = cloneRaw(stored.run.State)
	return &out
}

func cloneEvent(ev *Event) Event {
	out := *ev
	out.Payload = cloneRaw(out.Payload)
	return out
}

func cloneCheckpoint(cp *Checkpoint) Checkpoint {
	out := *cp
	out.State = cloneRaw(out.State)
	out.ArtifactRevisions = maps.Clone(out.ArtifactRevisions)
	return out
}

func cloneRaw(raw json.RawMessage) json.RawMessage {
	if raw == nil {
		return nil
	}
	return append(json.RawMessage(nil), raw...)
}
