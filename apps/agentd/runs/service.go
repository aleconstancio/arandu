package runs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"time"

	"github.com/urupedev/arandu/v2/behavior/run"
)

var (
	// ErrNotImplemented is returned for Runtime API operations whose contract
	// exists but whose execution semantics are not implemented yet.
	ErrNotImplemented = errors.New("runtime operation not implemented")

	// ErrTenantRequired is returned when a request has no authenticated tenant.
	ErrTenantRequired = errors.New("tenant is required")
)

// Runner executes one claimed run. Implementations must honor ctx cancellation
// and may publish progress through Task.Emit. They must not assume a specific
// provider; the API layer never calls an LLM directly.
type Runner interface {
	Run(ctx context.Context, task *Task) (Result, error)
}

// RunnerFunc adapts a function to Runner.
type RunnerFunc func(ctx context.Context, task *Task) (Result, error)

// Run implements Runner.
func (f RunnerFunc) Run(ctx context.Context, task *Task) (Result, error) {
	return f(ctx, task)
}

// Task is the input handed to a Runner after the service claims a lease.
type Task struct {
	// Run is the claimed run. Status is running and LeaseOwner is set.
	Run run.Run
	// Emit appends an event to the run log. It returns an error when the run
	// cannot accept events, for example after cancellation.
	Emit func(eventType string, payload any) error
}

// Result is what a Runner reports on success.
type Result struct {
	// State, when set, is saved as a checkpoint before the run is marked done.
	State json.RawMessage
	// SnapshotID identifies the work snapshot the checkpoint was taken against.
	SnapshotID string
	// CostCents is reported in the completion event.
	CostCents int64
}

// SteerRequest is the declared contract for mid-run steering. The endpoint
// currently answers 501 so clients can code against the shape.
type SteerRequest struct {
	Instruction string          `json:"instruction"`
	Payload     json.RawMessage `json:"payload,omitempty"`
}

// Option configures a Service.
type Option func(*Service)

// WithRunner injects the execution runner. A nil runner disables automatic
// execution; runs remain queued and can be claimed by another worker.
func WithRunner(r Runner) Option {
	return func(s *Service) {
		s.runner = r
	}
}

// WithLogger sets the service logger.
func WithLogger(logger *slog.Logger) Option {
	return func(s *Service) {
		if logger != nil {
			s.logger = logger
		}
	}
}

// WithLeaseTTL sets the worker lease duration. Values <= 0 are ignored.
func WithLeaseTTL(d time.Duration) Option {
	return func(s *Service) {
		if d > 0 {
			s.leaseTTL = d
		}
	}
}

// WithPollInterval sets how often an open SSE stream checks the store for new
// events. Values <= 0 are ignored.
func WithPollInterval(d time.Duration) Option {
	return func(s *Service) {
		if d > 0 {
			s.pollInterval = d
		}
	}
}

// WithHeartbeatInterval sets the SSE keepalive comment interval. A zero value
// disables heartbeats; negative values are ignored.
func WithHeartbeatInterval(d time.Duration) Option {
	return func(s *Service) {
		if d >= 0 {
			s.heartbeatInterval = d
		}
	}
}

// WithOwner sets the lease owner written by this service. Defaults to the
// process identity.
func WithOwner(owner string) Option {
	return func(s *Service) {
		if owner != "" {
			s.owner = owner
		}
	}
}

// checkpointLister is the optional consumer-side capability used for listing
// every checkpoint. Stores that do not implement it fall back to the latest
// checkpoint required by run.Store.
type checkpointLister interface {
	ListCheckpoints(ctx context.Context, tenantID, runID string) ([]run.Checkpoint, error)
}

// Service coordinates the run store, runner lifecycle and streaming settings.
type Service struct {
	store  run.Store
	runner Runner
	logger *slog.Logger

	owner             string
	leaseTTL          time.Duration
	pollInterval      time.Duration
	heartbeatInterval time.Duration

	baseCtx    context.Context
	baseCancel context.CancelFunc

	mu     sync.Mutex
	active map[string]*activeExecution
}

type activeExecution struct {
	cancel context.CancelFunc
}

// NewService creates a Runtime API service. A nil store falls back to an
// in-memory store so the API is usable in tests and local development.
func NewService(store run.Store, opts ...Option) *Service {
	if store == nil {
		store = run.NewMemoryStore()
	}
	baseCtx, baseCancel := context.WithCancel(context.Background())
	s := &Service{
		store:             store,
		logger:            slog.Default(),
		owner:             fmt.Sprintf("agentd-%d", os.Getpid()),
		leaseTTL:          30 * time.Second,
		pollInterval:      250 * time.Millisecond,
		heartbeatInterval: 15 * time.Second,
		baseCtx:           baseCtx,
		baseCancel:        baseCancel,
		active:            make(map[string]*activeExecution),
	}
	for _, opt := range opts {
		opt(s)
	}
	if s.logger == nil {
		s.logger = slog.Default()
	}
	return s
}

// Store returns the underlying run store.
func (s *Service) Store() run.Store { return s.store }

// PollInterval reports the SSE store poll interval.
func (s *Service) PollInterval() time.Duration { return s.pollInterval }

// HeartbeatInterval reports the SSE heartbeat interval.
func (s *Service) HeartbeatInterval() time.Duration { return s.heartbeatInterval }

// Close stops every in-flight runner started by this service.
func (s *Service) Close() {
	s.baseCancel()
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exec := range s.active {
		exec.cancel()
	}
	clear(s.active)
}

// Create stores a new run and, when a runner is configured, dispatches it.
// Idempotent replays are not dispatched again.
func (s *Service) Create(ctx context.Context, req *run.CreateRequest) (run.CreateResult, error) {
	if req == nil {
		return run.CreateResult{}, fmt.Errorf("%w: request is required", run.ErrInvalidRequest)
	}
	if req.TenantID == "" {
		return run.CreateResult{}, ErrTenantRequired
	}

	result, err := s.store.Create(ctx, req)
	if err != nil {
		return run.CreateResult{}, err
	}
	if !result.Created || result.Run == nil {
		return result, nil
	}

	_, _ = s.AppendEvent(context.WithoutCancel(ctx), req.TenantID, result.Run.ID, "run.created", map[string]any{
		"kind":    result.Run.Kind,
		"work_id": result.Run.WorkID,
	})
	s.dispatch(result.Run)
	return result, nil
}

// Get returns one run for the tenant.
func (s *Service) Get(ctx context.Context, tenantID, runID string) (*run.Run, error) {
	if tenantID == "" {
		return nil, ErrTenantRequired
	}
	return s.store.Get(ctx, tenantID, runID)
}

// List returns runs matching opts.
func (s *Service) List(ctx context.Context, opts *run.ListOptions) ([]run.Run, error) {
	if opts == nil {
		return nil, fmt.Errorf("%w: options are required", run.ErrInvalidRequest)
	}
	if opts.TenantID == "" {
		return nil, ErrTenantRequired
	}
	return s.store.List(ctx, opts)
}

// Events returns events after afterSequence.
func (s *Service) Events(ctx context.Context, tenantID, runID string, afterSequence int64) ([]run.RunEvent, error) {
	if tenantID == "" {
		return nil, ErrTenantRequired
	}
	return s.store.Events(ctx, tenantID, runID, afterSequence)
}

// AppendEvent appends an event and returns the stored copy.
func (s *Service) AppendEvent(
	ctx context.Context,
	tenantID, runID, eventType string,
	payload any,
) (run.RunEvent, error) {
	if tenantID == "" {
		return run.RunEvent{}, ErrTenantRequired
	}
	raw, err := marshalPayload(payload)
	if err != nil {
		return run.RunEvent{}, err
	}
	return s.store.AppendEvent(ctx, tenantID, &run.RunEvent{
		RunID:   runID,
		Type:    eventType,
		Payload: raw,
	})
}

// Cancel stops a run and its in-flight runner. Repeating cancel is a no-op.
func (s *Service) Cancel(ctx context.Context, tenantID, runID string) (*run.Run, error) {
	if tenantID == "" {
		return nil, ErrTenantRequired
	}
	before, err := s.store.Get(ctx, tenantID, runID)
	if err != nil {
		return nil, err
	}
	updated, err := s.store.Cancel(ctx, tenantID, runID)
	if err != nil {
		return nil, err
	}
	if before.Status != run.StatusCanceled {
		_, _ = s.AppendEvent(context.WithoutCancel(ctx), tenantID, runID, "run.canceled", map[string]any{
			"from": before.Status,
		})
		s.cancelActive(tenantID, runID)
	}
	return updated, nil
}

// Resume validates a paused run, returns it to queued and dispatches it.
func (s *Service) Resume(
	ctx context.Context,
	tenantID, runID string,
	req run.ResumeRequest,
) (*run.Run, error) {
	if tenantID == "" {
		return nil, ErrTenantRequired
	}
	before, err := s.store.Get(ctx, tenantID, runID)
	if err != nil {
		return nil, err
	}
	updated, err := s.store.Resume(ctx, tenantID, runID, req)
	if err != nil {
		return nil, err
	}
	if before.Status != run.StatusQueued {
		_, _ = s.AppendEvent(context.WithoutCancel(ctx), tenantID, runID, "run.resumed", map[string]any{
			"from":   before.Status,
			"rebase": req.Rebase,
		})
	}
	s.dispatch(updated)
	return updated, nil
}

// Checkpoints lists a run's checkpoints in save order.
func (s *Service) Checkpoints(ctx context.Context, tenantID, runID string) ([]run.Checkpoint, error) {
	if tenantID == "" {
		return nil, ErrTenantRequired
	}
	if _, err := s.store.Get(ctx, tenantID, runID); err != nil {
		return nil, err
	}
	if lister, ok := s.store.(checkpointLister); ok {
		checkpoints, err := lister.ListCheckpoints(ctx, tenantID, runID)
		if errors.Is(err, run.ErrCheckpointNotFound) {
			return []run.Checkpoint{}, nil
		}
		return checkpoints, err
	}
	latest, err := s.store.LatestCheckpoint(ctx, tenantID, runID)
	if errors.Is(err, run.ErrCheckpointNotFound) {
		return []run.Checkpoint{}, nil
	}
	if err != nil {
		return nil, err
	}
	return []run.Checkpoint{*latest}, nil
}

// Steer is the declared mid-run steering contract. It is not implemented yet.
func (s *Service) Steer(context.Context, string, string, SteerRequest) (*run.Run, error) {
	return nil, ErrNotImplemented
}

func (s *Service) dispatch(r *run.Run) {
	if s.runner == nil || r == nil {
		return
	}
	key := executionKey(r.TenantID, r.ID)
	s.mu.Lock()
	if _, ok := s.active[key]; ok {
		s.mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(s.baseCtx)
	exec := &activeExecution{cancel: cancel}
	s.active[key] = exec
	s.mu.Unlock()

	go s.execute(ctx, key, exec, r)
}

func (s *Service) execute(ctx context.Context, key string, exec *activeExecution, snapshot *run.Run) {
	defer s.finish(key, exec)

	leased, err := s.store.Lease(ctx, snapshot.TenantID, snapshot.ID, run.LeaseRequest{
		Owner: s.owner,
		TTL:   s.leaseTTL,
	})
	if err != nil {
		s.logger.Debug("run dispatch skipped", "run_id", snapshot.ID, "error", err)
		return
	}
	_, _ = s.AppendEvent(ctx, leased.TenantID, leased.ID, "run.started", map[string]any{
		"attempt": leased.Attempts,
		"owner":   s.owner,
	})

	task := &Task{
		Run: *leased,
		Emit: func(eventType string, payload any) error {
			_, emitErr := s.AppendEvent(ctx, leased.TenantID, leased.ID, eventType, payload)
			return emitErr
		},
	}
	result, runErr := s.runner.Run(ctx, task)

	finalCtx := context.WithoutCancel(ctx)
	if s.baseCtx.Err() != nil {
		return
	}

	current, getErr := s.store.Get(finalCtx, leased.TenantID, leased.ID)
	if getErr != nil {
		s.logger.Warn("run finalize lookup failed", "run_id", leased.ID, "error", getErr)
		return
	}
	if current.Status.Terminal() {
		return
	}

	if runErr != nil {
		_, _ = s.AppendEvent(finalCtx, leased.TenantID, leased.ID, "run.failed", map[string]any{
			"error": runErr.Error(),
		})
		if _, err := s.store.Transition(finalCtx, leased.TenantID, leased.ID, run.StatusFailed); err != nil {
			s.logger.Warn("run failed transition failed", "run_id", leased.ID, "error", err)
		}
		return
	}

	if len(result.State) > 0 || result.SnapshotID != "" {
		checkpoint, err := s.store.SaveCheckpoint(finalCtx, leased.TenantID, &run.Checkpoint{
			RunID:      leased.ID,
			SnapshotID: result.SnapshotID,
			State:      result.State,
		})
		if err != nil {
			s.logger.Warn("run checkpoint failed", "run_id", leased.ID, "error", err)
		} else {
			_, _ = s.AppendEvent(finalCtx, leased.TenantID, leased.ID, "run.checkpoint", map[string]any{
				"checkpoint_id": checkpoint.ID,
				"snapshot_id":   checkpoint.SnapshotID,
				"sequence":      checkpoint.Sequence,
			})
		}
	}

	if _, err := s.store.Transition(finalCtx, leased.TenantID, leased.ID, run.StatusDone); err != nil {
		s.logger.Warn("run done transition failed", "run_id", leased.ID, "error", err)
		return
	}
	_, _ = s.AppendEvent(finalCtx, leased.TenantID, leased.ID, "run.completed", map[string]any{
		"cost_cents": result.CostCents,
	})
}

func (s *Service) finish(key string, exec *activeExecution) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active[key] == exec {
		delete(s.active, key)
	}
}

func (s *Service) cancelActive(tenantID, runID string) {
	key := executionKey(tenantID, runID)
	s.mu.Lock()
	exec := s.active[key]
	if exec != nil {
		delete(s.active, key)
	}
	s.mu.Unlock()
	if exec != nil {
		exec.cancel()
	}
}

func executionKey(tenantID, runID string) string {
	return tenantID + "\x00" + runID
}

func marshalPayload(payload any) (json.RawMessage, error) {
	if payload == nil {
		return nil, nil
	}
	if raw, ok := payload.(json.RawMessage); ok {
		if len(raw) == 0 {
			return nil, nil
		}
		if !json.Valid(raw) {
			return nil, fmt.Errorf("%w: payload must be valid JSON", run.ErrInvalidEvent)
		}
		return append(json.RawMessage(nil), raw...), nil
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("encode event payload: %w", err)
	}
	return raw, nil
}
