package goal

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"
	"time"
)

// Engine owns goal state for every run. It is safe for concurrent use. All
// state lives in the engine, not in a caller's request context, so a client
// disconnect cannot cancel a goal or lose its progress.
type Engine struct {
	mu      sync.Mutex
	now     func() time.Time
	auditor Auditor
	gates   []Gate
	goals   map[string]*record
}

type record struct {
	goal     Goal
	inflight bool
	epoch    uint64
}

// Option configures an Engine.
type Option func(*Engine)

// WithAuditor injects the verdict source. Step fails with ErrNoAuditor when no
// auditor is configured.
func WithAuditor(a Auditor) Option {
	return func(e *Engine) {
		if a != nil {
			e.auditor = a
		}
	}
}

// WithGates injects deterministic gates. Nil gates are ignored.
func WithGates(gates ...Gate) Option {
	return func(e *Engine) {
		for _, gate := range gates {
			if gate != nil {
				e.gates = append(e.gates, gate)
			}
		}
	}
}

// WithClock injects the time source used for quiet windows and timestamps. A
// nil clock is ignored.
func WithClock(now func() time.Time) Option {
	return func(e *Engine) {
		if now != nil {
			e.now = now
		}
	}
}

// NewEngine creates an empty goal engine.
func NewEngine(opts ...Option) *Engine {
	e := &Engine{
		now:   time.Now,
		goals: make(map[string]*record),
	}
	for _, opt := range opts {
		opt(e)
	}
	if e.now == nil {
		e.now = time.Now
	}
	return e
}

// Start creates the goal for a run. A run may have only one goal, so starting
// a second goal for the same run returns ErrGoalExists.
func (e *Engine) Start(_ context.Context, req *StartRequest) (*Goal, error) {
	if err := validateStart(req); err != nil {
		return nil, err
	}
	id, err := randomID("goal_")
	if err != nil {
		return nil, err
	}

	now := e.now()
	g := Goal{
		ID:           id,
		TenantID:     req.TenantID,
		RunID:        req.RunID,
		Objective:    cloneObjective(req.Objective),
		Status:       StatusActive,
		Budget:       req.Budget,
		Policy:       normalizePolicy(req.Policy),
		CreatedAt:    now,
		UpdatedAt:    now,
		LastActivity: now,
	}

	key := req.RunID
	e.mu.Lock()
	defer e.mu.Unlock()

	if _, ok := e.goals[key]; ok {
		return nil, fmt.Errorf("%w: %s", ErrGoalExists, req.RunID)
	}
	e.goals[key] = &record{goal: g}
	return cloneGoal(&g), nil
}

// Get returns the goal for a run.
func (e *Engine) Get(_ context.Context, tenantID, runID string) (*Goal, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	rec, err := e.lookup(tenantID, runID)
	if err != nil {
		return nil, err
	}
	return cloneGoal(&rec.goal), nil
}

// Pause stops the goal loop without terminating it. Pausing a paused goal is a
// no-op; pausing a terminal goal returns ErrGoalTerminal.
func (e *Engine) Pause(_ context.Context, tenantID, runID string) (*Goal, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	rec, err := e.lookup(tenantID, runID)
	if err != nil {
		return nil, err
	}
	g := &rec.goal
	if g.Status == StatusPaused {
		return cloneGoal(g), nil
	}
	if g.Status.Terminal() {
		return nil, fmt.Errorf("%w: goal is %s", ErrGoalTerminal, g.Status)
	}

	now := e.now()
	g.Status = StatusPaused
	g.UpdatedAt = now
	rec.epoch++
	return cloneGoal(g), nil
}

// Resume returns a paused or blocked goal to active. Resuming a terminal goal
// returns ErrGoalTerminal. A resume also clears any pending gate approval.
func (e *Engine) Resume(_ context.Context, tenantID, runID string) (*Goal, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	rec, err := e.lookup(tenantID, runID)
	if err != nil {
		return nil, err
	}
	g := &rec.goal
	if g.Status.Terminal() {
		return nil, fmt.Errorf("%w: goal is %s", ErrGoalTerminal, g.Status)
	}
	if g.Status == StatusActive && !g.AwaitingApproval {
		return cloneGoal(g), nil
	}

	now := e.now()
	g.Status = StatusActive
	g.AwaitingApproval = false
	g.GateDecision = ""
	g.LastReason = ""
	g.LastActivity = now
	g.UpdatedAt = now
	rec.epoch++
	return cloneGoal(g), nil
}

// Stop ends the goal. A stop wins over an audit already in flight. Stopping a
// stopped goal is a no-op; stopping another terminal goal returns
// ErrGoalTerminal.
func (e *Engine) Stop(_ context.Context, tenantID, runID string) (*Goal, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	rec, err := e.lookup(tenantID, runID)
	if err != nil {
		return nil, err
	}
	g := &rec.goal
	if g.Status == StatusStopped {
		return cloneGoal(g), nil
	}
	if g.Status.Terminal() {
		return nil, fmt.Errorf("%w: goal is %s", ErrGoalTerminal, g.Status)
	}

	now := e.now()
	g.Status = StatusStopped
	g.StopReason = "stopped by user"
	g.AwaitingApproval = false
	g.GateDecision = ""
	g.UpdatedAt = now
	rec.epoch++
	return cloneGoal(g), nil
}

// RecordUsage adds consumed tokens and cost to the goal and applies the token
// and cost budget as a hard stop. Reporting usage is not a step: it does not
// invoke the auditor. Terminal goals return ErrGoalTerminal.
func (e *Engine) RecordUsage(_ context.Context, tenantID, runID string, usage Usage) (*Goal, error) {
	if usage.Tokens < 0 || usage.CostCents < 0 {
		return nil, fmt.Errorf("%w: usage must not be negative", ErrInvalidRequest)
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	rec, err := e.lookup(tenantID, runID)
	if err != nil {
		return nil, err
	}
	g := &rec.goal
	if g.Status.Terminal() {
		return nil, fmt.Errorf("%w: goal is %s", ErrGoalTerminal, g.Status)
	}

	now := e.now()
	g.TokensUsed += usage.Tokens
	g.CostCents += usage.CostCents
	g.UpdatedAt = now
	if g.Status != StatusPaused {
		g.LastActivity = now
	}
	if reason := budgetReason(g.Budget, g.TokensUsed, g.CostCents); reason != "" {
		g.Status = StatusExhausted
		g.StopReason = reason
	}
	return cloneGoal(g), nil
}

// Step audits the goal once and applies the verdict, gates and stop rules.
//
// The auditor runs only after Policy.QuietWindow has elapsed since the last
// reported activity. Step returns ActionWait with ReadyAt while the window is
// open. A paused goal returns ActionPaused. A terminal goal is a no-op and
// returns its terminal action. If a gate vetoes the step, Goal.AwaitingApproval
// is set and Step will not advance the goal until Resume is called.
//
// The auditor is called with a context detached from the caller's cancellation,
// so a disconnected client cannot abort the audit.
func (e *Engine) Step(ctx context.Context, tenantID, runID string) (StepResult, error) {
	e.mu.Lock()
	rec, err := e.lookup(tenantID, runID)
	if err != nil {
		e.mu.Unlock()
		return StepResult{}, err
	}
	g := &rec.goal

	if g.Status.Terminal() {
		result := stepResult(rec, actionForStatus(g.Status))
		e.mu.Unlock()
		return result, nil
	}
	if g.Status == StatusPaused {
		result := stepResult(rec, ActionPaused)
		e.mu.Unlock()
		return result, nil
	}
	if g.AwaitingApproval {
		result := stepResult(rec, pendingAction(g))
		e.mu.Unlock()
		return result, nil
	}
	if rec.inflight {
		result := stepResult(rec, actionForStatus(g.Status))
		e.mu.Unlock()
		return result, ErrGoalBusy
	}
	if e.auditor == nil {
		result := stepResult(rec, actionForStatus(g.Status))
		e.mu.Unlock()
		return result, ErrNoAuditor
	}

	now := e.now()
	if readyAt := g.LastActivity.Add(g.Policy.QuietWindow); now.Before(readyAt) {
		result := stepResult(rec, ActionWait)
		result.ReadyAt = readyAt
		e.mu.Unlock()
		return result, nil
	}
	if reason := budgetReason(g.Budget, g.TokensUsed, g.CostCents); reason != "" {
		g.Status = StatusExhausted
		g.StopReason = reason
		g.UpdatedAt = now
		result := stepResult(rec, ActionExhausted)
		e.mu.Unlock()
		return result, nil
	}

	rec.inflight = true
	epoch := rec.epoch
	snapshot := cloneGoal(g)
	e.mu.Unlock()

	auditCtx := context.WithoutCancel(ctx)
	verdict, auditErr := e.auditor.Audit(auditCtx, snapshot)
	if auditErr != nil {
		auditErr = fmt.Errorf("audit goal %s: %w", snapshot.ID, auditErr)
	}
	decision, gateReason := GateAllow, ""
	if auditErr == nil && verdict.Valid() {
		decision, gateReason = e.reviewGates(auditCtx, snapshot, verdict)
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	rec.inflight = false
	g = &rec.goal

	if rec.epoch != epoch || g.Status.Terminal() || g.Status == StatusPaused || g.AwaitingApproval {
		return stepResult(rec, pendingAction(g)), nil
	}

	now = e.now()
	if auditErr == nil && !verdict.Valid() {
		auditErr = fmt.Errorf("%w: %q", ErrInvalidVerdict, verdict)
	}
	if auditErr != nil {
		if g.Policy.StopOnError {
			g.Status = StatusFailed
			g.StopReason = auditErr.Error()
			g.UpdatedAt = now
			return stepResult(rec, ActionFailed), auditErr
		}
		return stepResult(rec, ActionError), auditErr
	}

	g.LastVerdict = verdict
	g.UpdatedAt = now
	g.LastActivity = now

	if decision == GateBlock || decision == GateAsk {
		g.Status = StatusBlocked
		g.AwaitingApproval = true
		g.GateDecision = decision
		g.LastReason = gateReason
		action := ActionBlocked
		if decision == GateAsk {
			action = ActionAsk
		}
		return stepResult(rec, action), nil
	}

	g.GateDecision = ""
	switch verdict {
	case VerdictDone:
		g.Status = StatusDone
		g.StopReason = ""
		return stepResult(rec, ActionDone), nil

	case VerdictContinue:
		if limit := g.Budget.MaxContinuations; limit > 0 && g.Continuations >= limit {
			g.Status = StatusExhausted
			g.StopReason = "continuation budget exhausted"
			return stepResult(rec, ActionExhausted), nil
		}
		g.Continuations++
		g.ConsecutiveBlocked = 0
		g.Status = StatusActive
		return stepResult(rec, ActionContinue), nil

	case VerdictBlocked:
		g.ConsecutiveBlocked++
		if g.ConsecutiveBlocked >= g.Policy.MaxBlocked {
			g.Status = StatusStopped
			g.StopReason = "blocked limit reached"
			return stepResult(rec, ActionStopped), nil
		}
		g.Status = StatusBlocked
		return stepResult(rec, ActionBlocked), nil
	}

	// A valid verdict is handled above; this keeps the switch exhaustive for
	// future verdicts without silently claiming success.
	g.Status = StatusBlocked
	g.StopReason = "unhandled verdict"
	return stepResult(rec, ActionBlocked), nil
}

func (e *Engine) lookup(tenantID, runID string) (*record, error) {
	if tenantID == "" || runID == "" {
		return nil, fmt.Errorf("%w: tenant and run ids are required", ErrInvalidRequest)
	}
	rec, ok := e.goals[runID]
	if !ok || rec.goal.TenantID != tenantID {
		return nil, fmt.Errorf("%w: %s", ErrGoalNotFound, runID)
	}
	return rec, nil
}

func (e *Engine) reviewGates(ctx context.Context, g *Goal, verdict Verdict) (decision GateDecision, reason string) {
	decision = GateAllow
	reasons := make([]string, 0, len(e.gates))
	for _, gate := range e.gates {
		result := gate.Review(ctx, g, verdict)
		switch result.Decision {
		case "", GateAllow:
		case GateAsk:
			if decision != GateBlock {
				decision = GateAsk
			}
			if result.Reason != "" {
				reasons = append(reasons, result.Reason)
			}
		case GateBlock:
			decision = GateBlock
			if result.Reason != "" {
				reasons = append(reasons, result.Reason)
			}
		default:
			// A gate that cannot state a valid decision fails closed.
			decision = GateBlock
			reasons = append(reasons, "invalid gate decision "+string(result.Decision))
		}
	}
	return decision, strings.Join(reasons, "; ")
}

func validateStart(req *StartRequest) error {
	if req == nil {
		return fmt.Errorf("%w: request is required", ErrInvalidRequest)
	}
	if req.TenantID == "" {
		return fmt.Errorf("%w: tenant id is required", ErrInvalidRequest)
	}
	if req.RunID == "" {
		return fmt.Errorf("%w: run id is required", ErrInvalidRequest)
	}
	if strings.TrimSpace(req.Objective.Statement) == "" {
		return fmt.Errorf("%w: objective statement is required", ErrInvalidRequest)
	}
	if req.Budget.MaxTokens < 0 || req.Budget.MaxCostCents < 0 || req.Budget.MaxContinuations < 0 {
		return fmt.Errorf("%w: budget values must not be negative", ErrInvalidRequest)
	}
	if req.Policy.QuietWindow < 0 || req.Policy.MaxBlocked < 0 {
		return fmt.Errorf("%w: policy values must not be negative", ErrInvalidRequest)
	}
	return nil
}

func normalizePolicy(p Policy) Policy {
	if p.MaxBlocked <= 0 {
		p.MaxBlocked = DefaultMaxBlocked
	}
	return p
}

func budgetReason(b Budget, tokens, cost int64) string {
	if b.MaxTokens > 0 && tokens >= b.MaxTokens {
		return "token budget exhausted"
	}
	if b.MaxCostCents > 0 && cost >= b.MaxCostCents {
		return "cost budget exhausted"
	}
	return ""
}

func stepResult(rec *record, action Action) StepResult {
	return StepResult{Goal: cloneGoal(&rec.goal), Action: action}
}

func actionForStatus(s Status) Action {
	switch s {
	case StatusDone:
		return ActionDone
	case StatusStopped:
		return ActionStopped
	case StatusFailed:
		return ActionFailed
	case StatusExhausted:
		return ActionExhausted
	case StatusPaused:
		return ActionPaused
	case StatusBlocked:
		return ActionBlocked
	case StatusActive:
		return ActionContinue
	default:
		return ActionWait
	}
}

func pendingAction(g *Goal) Action {
	if g.AwaitingApproval {
		if g.GateDecision == GateAsk {
			return ActionAsk
		}
		return ActionBlocked
	}
	return actionForStatus(g.Status)
}

func cloneGoal(g *Goal) *Goal {
	out := *g
	out.Objective = cloneObjective(g.Objective)
	return &out
}

func cloneObjective(in Objective) Objective {
	out := in
	out.Acceptance = append([]string(nil), in.Acceptance...)
	return out
}

func randomID(prefix string) (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", fmt.Errorf("generate %s id: %w", prefix, err)
	}
	return prefix + hex.EncodeToString(raw[:]), nil
}
