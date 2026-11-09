package context

import (
	stdcontext "context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// Hooks receive snapshots after every accounting change. They are synchronous:
// a slow hook delays the caller. Hooks must treat snapshots as absolute state,
// not deltas; OnTenant externalizes this run's contribution so a product-side
// sink can aggregate per tenant.
type Hooks struct {
	OnRun    func(Snapshot)
	OnTenant func(Snapshot)
}

// Config configures an Accountant.
type Config struct {
	// RunID and TenantID are copied into every snapshot and passed to hooks.
	RunID    string
	TenantID string
	// Budget declares token and cost limits. A zero budget only accounts.
	Budget Budget
	// Compaction declares when compaction is required. The zero value disables
	// the policy.
	Compaction CompactionPolicy
	// Hooks receive run and tenant snapshots. Both are optional.
	Hooks Hooks
	// Now supplies timestamps. A nil clock uses time.Now.
	Now func() time.Time
}

// Snapshot is the absolute accounting state of one run at one instant.
type Snapshot struct {
	RunID          string             `json:"run_id,omitempty"`
	TenantID       string             `json:"tenant_id,omitempty"`
	At             time.Time          `json:"at"`
	Usage          Usage              `json:"usage"`
	UsageAvailable bool               `json:"usage_available"`
	Breakdown      Breakdown          `json:"breakdown"`
	ContextTokens  int                `json:"context_tokens"`
	UsedTokens     int                `json:"used_tokens"`
	ContextHash    string             `json:"context_hash,omitempty"`
	Budget         Budget             `json:"budget"`
	Status         Status             `json:"status"`
	Warnings       []Warning          `json:"warnings,omitempty"`
	Compaction     CompactionDecision `json:"compaction"`
}

// Accountant tracks usage, context composition and budget state for one run.
// It is safe for concurrent use.
type Accountant struct {
	mu             sync.RWMutex
	runID          string
	tenantID       string
	budget         Budget
	policy         CompactionPolicy
	hooks          Hooks
	now            func() time.Time
	usage          Usage
	usageAvailable bool
	breakdown      Breakdown
	contextHash    string
}

// NewAccountant validates cfg and returns an accountant with empty state.
//
//nolint:gocritic // Config is a value object; NewAccountant copies it before use.
func NewAccountant(cfg Config) (*Accountant, error) {
	budget, err := cfg.Budget.normalize()
	if err != nil {
		return nil, err
	}
	policy, err := cfg.Compaction.normalize()
	if err != nil {
		return nil, err
	}
	now := cfg.Now
	if now == nil {
		now = time.Now
	}
	return &Accountant{
		runID:    cfg.RunID,
		tenantID: cfg.TenantID,
		budget:   budget,
		policy:   policy,
		hooks:    cfg.Hooks,
		now:      now,
	}, nil
}

// RecordUsage replaces the run's cumulative provider usage and returns the new
// snapshot. Monotonicity is the provider's contract; the accountant does not
// merge deltas.
func (a *Accountant) RecordUsage(usage Usage) (Snapshot, error) {
	normalized, err := usage.normalize()
	if err != nil {
		return a.Snapshot(), err
	}

	a.mu.Lock()
	a.usage = normalized
	a.usageAvailable = true
	snapshot := a.snapshotLocked()
	a.mu.Unlock()

	a.emit(&snapshot)
	return snapshot, nil
}

// RecordContext replaces the assembled context, recomputing its breakdown and
// snapshot hash. Token estimates come from the caller's tokenizer.
func (a *Accountant) RecordContext(segments []Segment) (Snapshot, error) {
	breakdown, err := BreakdownOf(segments)
	if err != nil {
		return a.Snapshot(), err
	}
	hash := SnapshotHash(segments)

	a.mu.Lock()
	a.breakdown = breakdown
	a.contextHash = hash
	snapshot := a.snapshotLocked()
	a.mu.Unlock()

	a.emit(&snapshot)
	return snapshot, nil
}

// Observe reads cumulative usage from a provider-backed source and records it.
//
// ErrUsageUnavailable is expected for providers without usage reporting: the
// snapshot is marked unavailable, usage is cleared and the accountant keeps
// accounting with the context breakdown. Any other source error is wrapped with
// ErrUsageSource and leaves state unchanged. Context cancellation is returned
// as the context error.
func (a *Accountant) Observe(ctx stdcontext.Context, source UsageSource) (Snapshot, error) {
	if source == nil {
		return a.Snapshot(), fmt.Errorf("%w: nil source", ErrUsageSource)
	}
	if err := ctx.Err(); err != nil {
		return a.Snapshot(), err
	}

	usage, err := source.Usage(ctx)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return a.Snapshot(), ctxErr
		}
		if errors.Is(err, ErrUsageUnavailable) {
			a.mu.Lock()
			a.usage = Usage{}
			a.usageAvailable = false
			snapshot := a.snapshotLocked()
			a.mu.Unlock()
			a.emit(&snapshot)
			return snapshot, nil
		}
		return a.Snapshot(), fmt.Errorf("%w: %w", ErrUsageSource, err)
	}
	return a.RecordUsage(usage)
}

// Snapshot returns the current accounting state.
func (a *Accountant) Snapshot() Snapshot {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.snapshotLocked()
}

func (a *Accountant) snapshotLocked() Snapshot {
	contextTokens := a.breakdown.Total()
	usedTokens := contextTokens
	if a.usageAvailable {
		usedTokens = a.usage.Total()
	}
	status, warnings := a.budget.evaluate(usedTokens, a.usageCost())

	budget := a.budget
	budget.WarnAt = append([]float64(nil), a.budget.WarnAt...)

	return Snapshot{
		RunID:          a.runID,
		TenantID:       a.tenantID,
		At:             a.now(),
		Usage:          a.usage,
		UsageAvailable: a.usageAvailable,
		Breakdown:      a.breakdown,
		ContextTokens:  contextTokens,
		UsedTokens:     usedTokens,
		ContextHash:    a.contextHash,
		Budget:         budget,
		Status:         status,
		Warnings:       warnings,
		Compaction:     a.policy.decide(usedTokens, a.budget.MaxTokens),
	}
}

func (a *Accountant) usageCost() int64 {
	if !a.usageAvailable {
		return 0
	}
	return a.usage.CostCents
}

func (a *Accountant) emit(snapshot *Snapshot) {
	if a.hooks.OnRun != nil {
		a.hooks.OnRun(*snapshot)
	}
	if a.hooks.OnTenant != nil {
		a.hooks.OnTenant(*snapshot)
	}
}
