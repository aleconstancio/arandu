package flow

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/aleconstancio/arandu"
	"github.com/aleconstancio/arandu/guard"
	"github.com/aleconstancio/arandu/run"
	"github.com/aleconstancio/arandu/tool"
)

// NodeFunc executes one graph step and returns the next node ID ("" = terminal).
type NodeFunc[S any] func(ctx context.Context, state *S, emit func(arandu.Event)) (nextNode string, err error)

// GraphOption configures a Graph.
type GraphOption func(*graphConfig)

type graphConfig struct {
	maxSteps     int
	maxCostMicro int64
	runStore     run.Store
	runID        string
	observer     arandu.Observer
	tokenVault   guard.TokenVault
}

// WithTokenVault configures an encrypted TokenVault (e.g. AESGCMTokenVault) for cross-pod HITL PII sealing.
func WithTokenVault(v guard.TokenVault) GraphOption {
	return func(c *graphConfig) { c.tokenVault = v }
}

// WithMaxSteps bounds the maximum node transitions per execution (default 50).
func WithMaxSteps(n int) GraphOption {
	return func(c *graphConfig) {
		if n > 0 {
			c.maxSteps = n
		}
	}
}

// WithMaxCostMicroCents bounds total micro-cent cost allowed before aborting.
func WithMaxCostMicroCents(maxMicro int64) GraphOption {
	return func(c *graphConfig) { c.maxCostMicro = maxMicro }
}

// WithRunStore persists durable checkpoints and HITL approvals to store for runID.
func WithRunStore(store run.Store, runID string) GraphOption {
	return func(c *graphConfig) {
		c.runStore = store
		c.runID = runID
	}
}

// WithObserver registers an arandu.Observer receiving every emitted Event.
func WithObserver(obs arandu.Observer) GraphOption {
	return func(c *graphConfig) { c.observer = obs }
}

// Graph is a deterministic control-flow state machine with probabilistic nodes.
type Graph[S any] struct {
	name  string
	entry string
	nodes map[string]NodeFunc[S]
	cfg   graphConfig
}

// NewGraph creates a Graph with the given name and options.
func NewGraph[S any](name string, opts ...GraphOption) *Graph[S] {
	cfg := graphConfig{maxSteps: 50}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	return &Graph[S]{
		name:  name,
		nodes: make(map[string]NodeFunc[S]),
		cfg:   cfg,
	}
}

// AddNode registers a node handler under id.
func (g *Graph[S]) AddNode(id string, fn NodeFunc[S]) *Graph[S] {
	g.nodes[id] = fn
	if g.entry == "" {
		g.entry = id
	}
	return g
}

// SetEntry sets the initial node ID.
func (g *Graph[S]) SetEntry(id string) *Graph[S] {
	g.entry = id
	return g
}

type checkpointEnvelope[S any] struct {
	NextNode      string            `json:"next_node"`
	Steps         int               `json:"steps"`
	CostMicro     int64             `json:"cost_micro,omitempty"`
	State         S                 `json:"state"`
	PendingCallID string            `json:"pending_call_id,omitempty"`
	ApprovalID    string            `json:"approval_id,omitempty"`
	SuspendedTurn *tool.ResumeState `json:"suspended_turn,omitempty"`
}

// ExecResult captures the final state and execution metrics of Graph.Execute.
type ExecResult[S any] struct {
	State      S
	Steps      int
	LastNode   string
	Suspended  bool
	ApprovalID string
}

// Execute runs the graph from its entry node until a node returns "" or an error/HITL occurs.
func (g *Graph[S]) Execute(ctx context.Context, scope arandu.Scope, initial S) (ExecResult[S], error) {
	return g.executeFrom(ctx, scope, g.entry, 0, 0, initial)
}

// Resume loads the latest durable checkpoint from runStore and resumes from its NextNode.
func (g *Graph[S]) Resume(ctx context.Context, scope arandu.Scope) (ExecResult[S], error) {
	if g.cfg.runStore == nil || g.cfg.runID == "" {
		return ExecResult[S]{}, fmt.Errorf("%w: run store and runID required to resume", arandu.ErrValidation)
	}
	cp, err := g.cfg.runStore.LatestCheckpoint(ctx, scope.TenantID, g.cfg.runID)
	if err != nil {
		return ExecResult[S]{}, err
	}
	var env checkpointEnvelope[S]
	if err := json.Unmarshal(cp.State, &env); err != nil {
		return ExecResult[S]{}, fmt.Errorf("flow: decode checkpoint: %w", err)
	}
	node := env.NextNode
	if node == "" {
		node = g.entry
	}
	if env.PendingCallID != "" {
		r, getErr := g.cfg.runStore.Get(ctx, scope.TenantID, g.cfg.runID)
		if getErr != nil {
			return ExecResult[S]{}, getErr
		}
		if r.Status == run.StatusBlocked {
			return ExecResult[S]{Suspended: true, ApprovalID: env.ApprovalID}, arandu.ErrApprovalRequired
		}
		if r.Status == run.StatusCanceled {
			return ExecResult[S]{}, arandu.ErrInvalidState
		}
		approved := true
		rejectReason := ""
		if env.ApprovalID != "" {
			if ap, apErr := g.lookupApproval(ctx, scope.TenantID, g.cfg.runID, env.ApprovalID); apErr == nil {
				switch ap.Status {
				case run.ApprovalPending:
					return ExecResult[S]{Suspended: true, ApprovalID: env.ApprovalID}, arandu.ErrApprovalRequired
				case run.ApprovalRejected:
					approved = false
					rejectReason = ap.Note
				case run.ApprovalApproved:
					approved = true
				}
			}
		}
		if env.SuspendedTurn != nil {
			rs := *env.SuspendedTurn
			rs.Approved = approved
			rs.RejectReason = rejectReason
			ctx = withResumeState(ctx, rs)
		} else if approved {
			ctx = withApprovedCalls(ctx, env.PendingCallID)
		}
	}
	return g.executeFrom(ctx, scope, node, env.Steps, env.CostMicro, env.State)
}

func (g *Graph[S]) lookupApproval(ctx context.Context, tenantID, runID, approvalID string) (run.Approval, error) {
	list, err := g.cfg.runStore.ListApprovals(ctx, tenantID, runID)
	if err != nil {
		return run.Approval{}, err
	}
	for i := range list {
		if list[i].ID == approvalID {
			return list[i], nil
		}
	}
	return run.Approval{}, arandu.ErrNotFound
}

type costTrackerCtxKey struct{}

type costTracker struct {
	total int64
	store run.Store
	tid   string
	runID string
}

func withCostTracker(ctx context.Context, ct *costTracker) context.Context {
	return context.WithValue(ctx, costTrackerCtxKey{}, ct)
}

func recordStepUsage(ctx context.Context, usage arandu.Usage) {
	if ctx == nil || (usage.CostMicroCents <= 0 && usage.TotalTokens <= 0) {
		return
	}
	if ct, ok := ctx.Value(costTrackerCtxKey{}).(*costTracker); ok && ct != nil {
		ct.total += usage.CostMicroCents
		if ct.store != nil && ct.runID != "" && ct.tid != "" {
			_ = ct.store.AddUsage(ctx, ct.tid, ct.runID, usage)
		}
	}
}

func (g *Graph[S]) executeFrom(ctx context.Context, scope arandu.Scope, curNode string, startStep int, startCost int64, state S) (ExecResult[S], error) {
	if curNode == "" {
		return ExecResult[S]{State: state, Steps: startStep}, nil
	}
	ct := &costTracker{
		total: startCost,
		store: g.cfg.runStore,
		tid:   scope.TenantID,
		runID: g.cfg.runID,
	}
	ctx = withCostTracker(arandu.WithScope(ctx, scope), ct)
	var costMicro int64

	var seq int64
	emit := func(ev arandu.Event) {
		seq++
		ev.Seq = seq
		ev.RunID = g.cfg.runID
		if ev.Timestamp.IsZero() {
			ev.Timestamp = time.Now().UTC()
		}
		if g.cfg.observer != nil {
			g.cfg.observer.Emit(ctx, ev)
		}
		if g.cfg.runStore != nil && g.cfg.runID != "" && scope.TenantID != "" {
			_, _ = g.cfg.runStore.AppendEvent(ctx, scope.TenantID, &run.Event{
				RunID:   g.cfg.runID,
				Type:    string(ev.Type),
				Payload: ev.Payload,
			})
		}
	}

	emitTyped(emit, arandu.EventRunStarted, map[string]string{"graph": g.name, "entry": curNode})

	steps := startStep
	lastNode := curNode

	for curNode != "" {
		if ctx.Err() != nil {
			return ExecResult[S]{State: state, Steps: steps, LastNode: lastNode}, ctx.Err()
		}
		if steps >= g.cfg.maxSteps {
			return ExecResult[S]{State: state, Steps: steps, LastNode: lastNode}, arandu.ErrBudgetExceeded
		}
		if g.cfg.maxCostMicro > 0 {
			if ct.total > g.cfg.maxCostMicro {
				return ExecResult[S]{State: state, Steps: steps, LastNode: lastNode}, arandu.ErrBudgetExceeded
			}
			if g.cfg.runStore != nil && g.cfg.runID != "" {
				if r, err := g.cfg.runStore.Get(ctx, scope.TenantID, g.cfg.runID); err == nil && r.CostMicroCents > g.cfg.maxCostMicro {
					return ExecResult[S]{State: state, Steps: steps, LastNode: lastNode}, arandu.ErrBudgetExceeded
				}
			}
		}

		fn, ok := g.nodes[curNode]
		if !ok {
			return ExecResult[S]{State: state, Steps: steps, LastNode: lastNode}, fmt.Errorf("flow: unknown node %q: %w", curNode, arandu.ErrNotFound)
		}

		lastNode = curNode
		start := time.Now()
		emitTyped(emit, arandu.EventStepStarted, arandu.StepPayload{NodeID: curNode, Status: "running"})

		nextNode, err := fn(ctx, &state, emit)
		durMs := time.Since(start).Milliseconds()
		costMicro = ct.total

		var apErr *tool.ApprovalRequiredError
		if errors.As(err, &apErr) {
			return g.suspendForApproval(ctx, scope, curNode, steps, costMicro, state, apErr, emit)
		}
		if err != nil {
			emitTyped(emit, arandu.EventStepFinished, arandu.StepPayload{NodeID: curNode, Status: "failed", DurationMs: durMs})
			emitTyped(emit, arandu.EventError, arandu.ErrorPayload{Code: "step_failed", Message: err.Error()})
			return ExecResult[S]{State: state, Steps: steps, LastNode: lastNode}, err
		}

		steps++
		emitTyped(emit, arandu.EventStepFinished, arandu.StepPayload{NodeID: curNode, Status: "done", DurationMs: durMs})

		if g.cfg.runStore != nil && g.cfg.runID != "" && scope.TenantID != "" {
			if cpErr := g.saveCheckpoint(ctx, scope.TenantID, nextNode, steps, costMicro, state); cpErr != nil {
				return ExecResult[S]{State: state, Steps: steps, LastNode: lastNode}, cpErr
			}
		}

		curNode = nextNode
	}

	emitTyped(emit, arandu.EventDone, arandu.DonePayload{RunID: g.cfg.runID})
	return ExecResult[S]{State: state, Steps: steps, LastNode: lastNode}, nil
}

func (g *Graph[S]) saveCheckpoint(ctx context.Context, tenantID, nextNode string, steps int, costMicro int64, state S) error {
	return g.saveCheckpointWithApproval(ctx, tenantID, nextNode, steps, costMicro, state, "", "", nil)
}

func (g *Graph[S]) saveCheckpointWithApproval(ctx context.Context, tenantID, nextNode string, steps int, costMicro int64, state S, pendingCallID, approvalID string, suspended *tool.ResumeState) error {
	raw, err := json.Marshal(checkpointEnvelope[S]{
		NextNode:      nextNode,
		Steps:         steps,
		CostMicro:     costMicro,
		State:         state,
		PendingCallID: pendingCallID,
		ApprovalID:    approvalID,
		SuspendedTurn: suspended,
	})
	if err != nil {
		return fmt.Errorf("flow: marshal checkpoint: %w", err)
	}
	_, err = g.cfg.runStore.SaveCheckpoint(ctx, tenantID, &run.Checkpoint{
		RunID: g.cfg.runID,
		State: raw,
	})
	return err
}

func emitTyped(emit func(arandu.Event), evType arandu.EventType, payload any) {
	ev, err := arandu.NewEvent(evType, payload)
	if err != nil {
		return
	}
	emit(ev)
}
