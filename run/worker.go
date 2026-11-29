package run

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/aleconstancio/arandu"
)

// HandlerFunc executes a leased durable run. Returning arandu.ErrApprovalRequired
// leaves the run cleanly in StatusBlocked for asynchronous human resumption.
type HandlerFunc func(ctx context.Context, r *Run) error

// WorkerOption configures a Worker.
type WorkerOption func(*Worker)

// WithWorkerID sets the lease owner identifier for this worker instance.
func WithWorkerID(id string) WorkerOption {
	return func(w *Worker) {
		if id != "" {
			w.workerID = id
		}
	}
}

// WithWorkerConcurrency sets the maximum number of concurrent runs executed by this worker.
func WithWorkerConcurrency(n int) WorkerOption {
	return func(w *Worker) {
		if n > 0 {
			w.concurrency = n
		}
	}
}

// WithWorkerPollInterval sets how often the worker polls for queued runs per tenant.
func WithWorkerPollInterval(d time.Duration) WorkerOption {
	return func(w *Worker) {
		if d > 0 {
			w.pollInterval = d
		}
	}
}

// WithWorkerLeaseTTL sets the lease duration and automatic heartbeat interval (TTL/3).
func WithWorkerLeaseTTL(ttl time.Duration) WorkerOption {
	return func(w *Worker) {
		if ttl > 0 {
			w.leaseTTL = ttl
		}
	}
}

// WithWorkerTenants configures the tenant IDs served by this worker under FORCE RLS.
func WithWorkerTenants(tenantIDs ...string) WorkerOption {
	return func(w *Worker) {
		w.tenants = append(w.tenants, tenantIDs...)
	}
}

// WithWorkerLogger sets a custom logger for worker lifecycle events.
func WithWorkerLogger(l *slog.Logger) WorkerOption {
	return func(w *Worker) {
		if l != nil {
			w.logger = l
		}
	}
}

// Worker claims queued runs across configured tenants using durable Leases,
// renews heartbeats while executing, reaps expired tenant leases, and shuts down gracefully.
type Worker struct {
	store        Store
	handlers     map[string]HandlerFunc
	mu           sync.RWMutex
	tenants      []string
	workerID     string
	concurrency  int
	pollInterval time.Duration
	leaseTTL     time.Duration
	logger       *slog.Logger
}

// NewWorker creates a Worker backed by store.
func NewWorker(store Store, opts ...WorkerOption) *Worker {
	id, err := randomID("wrk_")
	if err != nil {
		id = "wrk_default"
	}
	w := &Worker{
		store:        store,
		handlers:     make(map[string]HandlerFunc),
		workerID:     id,
		concurrency:  4,
		pollInterval: 250 * time.Millisecond,
		leaseTTL:     30 * time.Second,
		logger:       slog.Default().With("component", "run-worker", "worker_id", id),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(w)
		}
	}
	return w
}

// Register binds a Run.Kind to fn.
func (w *Worker) Register(kind string, fn HandlerFunc) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.handlers[kind] = fn
}

// Run polls and executes queued runs until ctx is canceled, then waits for in-flight runs to finish.
func (w *Worker) Run(ctx context.Context) error {
	if w.store == nil {
		return fmt.Errorf("%w: run store is required", ErrInvalidRequest)
	}
	sem := make(chan struct{}, w.concurrency)
	var wg sync.WaitGroup

	ticker := time.NewTicker(w.pollInterval)
	defer ticker.Stop()

	reapTicker := time.NewTicker(w.leaseTTL)
	defer reapTicker.Stop()

	for {
		w.drainQueued(ctx, sem, &wg)
		select {
		case <-ctx.Done():
			wg.Wait()
			return nil
		case <-reapTicker.C:
			w.reapTenants(ctx)
		case <-ticker.C:
		}
	}
}

// ProcessOne executes a single queued run if available for tenantID (useful for deterministic tests).
func (w *Worker) ProcessOne(ctx context.Context, tenantID string) (bool, error) {
	runs, err := w.store.List(ctx, &ListOptions{
		TenantID: tenantID,
		Statuses: []Status{StatusQueued},
		Limit:    1,
	})
	if err != nil || len(runs) == 0 {
		return false, err
	}
	leased, err := w.store.Lease(ctx, tenantID, runs[0].ID, LeaseRequest{
		Owner: w.workerID,
		TTL:   w.leaseTTL,
	})
	if err != nil {
		return false, err
	}
	return true, w.executeLeased(ctx, leased)
}

func (w *Worker) drainQueued(ctx context.Context, sem chan struct{}, wg *sync.WaitGroup) {
	w.mu.RLock()
	tenants := append([]string(nil), w.tenants...)
	w.mu.RUnlock()

	for _, tid := range tenants {
		if ctx.Err() != nil {
			return
		}
		runs, err := w.store.List(ctx, &ListOptions{
			TenantID: tid,
			Statuses: []Status{StatusQueued},
			Limit:    w.concurrency,
		})
		if err != nil {
			continue
		}
		for i := range runs {
			select {
			case sem <- struct{}{}:
			case <-ctx.Done():
				return
			}
			leased, leaseErr := w.store.Lease(ctx, tid, runs[i].ID, LeaseRequest{
				Owner: w.workerID,
				TTL:   w.leaseTTL,
			})
			if leaseErr != nil {
				<-sem
				continue
			}
			wg.Add(1)
			go func(r *Run) {
				defer wg.Done()
				defer func() { <-sem }()
				if execErr := w.executeLeased(ctx, r); execErr != nil && w.logger != nil {
					w.logger.Warn("run execution failed", "tenant_id", r.TenantID, "run_id", r.ID, "error", execErr)
				}
			}(leased)
		}
	}
}

func (w *Worker) executeLeased(ctx context.Context, r *Run) error {
	w.mu.RLock()
	handler := w.handlers[r.Kind]
	w.mu.RUnlock()
	if handler == nil {
		_, _ = w.store.Transition(ctx, r.TenantID, r.ID, StatusFailed)
		return fmt.Errorf("run: no handler registered for kind %q", r.Kind)
	}

	hbCtx, stopHB := context.WithCancel(ctx)
	defer stopHB()
	go w.heartbeat(hbCtx, r.TenantID, r.ID)

	execErr := handler(ctx, r)
	stopHB()

	if errors.Is(execErr, arandu.ErrApprovalRequired) {
		if cur, getErr := w.store.Get(ctx, r.TenantID, r.ID); getErr == nil && cur.Status == StatusRunning {
			_, _ = w.store.Transition(ctx, r.TenantID, r.ID, StatusBlocked)
		}
		return nil
	}
	if execErr != nil {
		if cur, getErr := w.store.Get(ctx, r.TenantID, r.ID); getErr == nil && !cur.Status.Terminal() && cur.Status != StatusBlocked {
			_, _ = w.store.Transition(ctx, r.TenantID, r.ID, StatusFailed)
		}
		return execErr
	}
	if cur, getErr := w.store.Get(ctx, r.TenantID, r.ID); getErr == nil && !cur.Status.Terminal() && cur.Status != StatusBlocked {
		_, _ = w.store.Transition(ctx, r.TenantID, r.ID, StatusDone)
	}
	return nil
}

func (w *Worker) heartbeat(ctx context.Context, tenantID, runID string) {
	interval := w.leaseTTL / 3
	if interval <= 0 {
		interval = 5 * time.Second
	}
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if _, err := w.store.Lease(ctx, tenantID, runID, LeaseRequest{
				Owner: w.workerID,
				TTL:   w.leaseTTL,
			}); err != nil {
				return
			}
		}
	}
}

func (w *Worker) reapTenants(ctx context.Context) {
	w.mu.RLock()
	tenants := append([]string(nil), w.tenants...)
	w.mu.RUnlock()
	for _, tid := range tenants {
		if ctx.Err() != nil {
			return
		}
		_, _ = w.store.ReapTenant(ctx, tid)
	}
}
