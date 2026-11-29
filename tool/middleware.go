package tool

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/aleconstancio/arandu"
	"github.com/aleconstancio/arandu/internal/jsonx"
)

type approvedCallsCtxKey struct{}

// ApprovedCall binds human authorization to a specific tool call ID, name, and arguments hash,
// and is consumed once on execution to prevent replay across rounds.
type ApprovedCall struct {
	CallID   string
	ToolName string
	ArgsHash string
}

type approvalTracker struct {
	mu       sync.Mutex
	specific map[string]ApprovedCall // keyed by CallID
	legacy   map[string]bool         // legacy CallID-only approvals
	consumed map[string]bool
}

func newApprovalTracker(specific []ApprovedCall, legacyIDs map[string]bool) *approvalTracker {
	sp := make(map[string]ApprovedCall, len(specific))
	for _, a := range specific {
		sp[a.CallID] = a
	}
	lg := make(map[string]bool, len(legacyIDs))
	for id, ok := range legacyIDs {
		if ok {
			lg[id] = true
		}
	}
	return &approvalTracker{
		specific: sp,
		legacy:   lg,
		consumed: make(map[string]bool),
	}
}

func (t *approvalTracker) consume(call arandu.ToolCall) bool {
	if t == nil || call.ID == "" {
		return false
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.consumed[call.ID] {
		return false
	}
	if sp, ok := t.specific[call.ID]; ok {
		if sp.ToolName != "" && sp.ToolName != call.Name {
			return false
		}
		if sp.ArgsHash != "" && sp.ArgsHash != hashArgs(call.Arguments) {
			return false
		}
		t.consumed[call.ID] = true
		return true
	}
	if t.legacy[call.ID] {
		t.consumed[call.ID] = true
		return true
	}
	return false
}

func hashArgs(args json.RawMessage) string {
	sum := sha256.Sum256(args)
	return hex.EncodeToString(sum[:])
}

type liveTrustCtxKey struct{}

// withLiveTrust attaches a pointer to the Runner's live session trust so GateMiddleware
// always observes taint acquired earlier in the same turn or batch.
func withLiveTrust(ctx context.Context, trust *arandu.TrustLevel) context.Context {
	return context.WithValue(ctx, liveTrustCtxKey{}, trust)
}

func liveTrustFrom(ctx context.Context) (arandu.TrustLevel, bool) {
	if ctx == nil {
		return 0, false
	}
	p, ok := ctx.Value(liveTrustCtxKey{}).(*arandu.TrustLevel)
	if !ok || p == nil {
		return 0, false
	}
	return *p, true
}

// withApprovalTracker attaches the single-use approval tracker to ctx.
func withApprovalTracker(ctx context.Context, tr *approvalTracker) context.Context {
	return context.WithValue(ctx, approvedCallsCtxKey{}, tr)
}

func consumeCallApproval(ctx context.Context, call arandu.ToolCall) bool {
	if ctx == nil || call.ID == "" {
		return false
	}
	tr, _ := ctx.Value(approvedCallsCtxKey{}).(*approvalTracker)
	return tr.consume(call)
}

// Executor executes a single tool call.
type Executor interface {
	Execute(ctx context.Context, call arandu.ToolCall) (arandu.ToolResult, error)
}

// ExecutorFunc adapts a function to Executor.
type ExecutorFunc func(ctx context.Context, call arandu.ToolCall) (arandu.ToolResult, error)

// Execute invokes the underlying function.
func (f ExecutorFunc) Execute(ctx context.Context, call arandu.ToolCall) (arandu.ToolResult, error) {
	return f(ctx, call)
}

// Middleware wraps an Executor with cross-cutting guards, spills, or telemetry.
type Middleware func(next Executor) Executor

// SpillStore persists oversized raw tool outputs as Tier 0 EvidenceRef pointers.
type SpillStore interface {
	PutEvidence(ctx context.Context, scope arandu.Scope, sourceURI, content string, trust arandu.TrustLevel) (refID string, err error)
}

// SpillMiddleware intercepts oversized outputs and spills raw bytes to SpillStore.
func SpillMiddleware(store SpillStore, maxBytes int) Middleware {
	if maxBytes <= 0 {
		maxBytes = DefaultMaxInlineBytes
	}
	return func(next Executor) Executor {
		return ExecutorFunc(func(ctx context.Context, call arandu.ToolCall) (arandu.ToolResult, error) {
			res, err := next.Execute(ctx, call)
			if err != nil || store == nil || len(res.Output) <= maxBytes {
				return res, err
			}
			scope, ok := arandu.ScopeFrom(ctx)
			if !ok {
				return res, nil
			}
			trust := res.Trust
			if trust == 0 {
				trust = arandu.TrustUntrustedExternal
			}
			refID, spillErr := store.PutEvidence(ctx, scope, "tool://"+call.Name+"/"+call.ID, string(res.Output), trust)
			if spillErr != nil {
				return res, nil
			}
			preview := truncateUTF8(string(res.Output), 256)
			res.SpillRef = refID
			res.Output = jsonx.MarshalOrError(map[string]any{
				"spilled": true,
				"ref_id":  refID,
				"bytes":   len(res.Output),
				"preview": preview,
			})
			return res, nil
		})
	}
}

func truncateUTF8(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	cut := maxBytes
	for cut > 0 && (s[cut]&0xc0) == 0x80 {
		cut--
	}
	return s[:cut] + "..."
}

// GateMiddleware enforces an arandu.Gate before executing any tool call.
func GateMiddleware(reg *Registry, gate arandu.Gate, trustFn func() arandu.TrustLevel) Middleware {
	return func(next Executor) Executor {
		return ExecutorFunc(func(ctx context.Context, call arandu.ToolCall) (arandu.ToolResult, error) {
			if gate == nil || consumeCallApproval(ctx, call) {
				return next.Execute(ctx, call)
			}
			scope, _ := arandu.ScopeFrom(ctx)
			var def *arandu.ToolDefinition
			if reg != nil {
				if t, err := reg.Get(call.Name); err == nil {
					d := t.Definition()
					def = &d
				}
			}
			trust := arandu.TrustUserAssertion
			if trustFn != nil {
				trust = trustFn()
			}
			if live, ok := liveTrustFrom(ctx); ok && live != 0 {
				if trust == 0 {
					trust = live
				} else {
					trust = arandu.MinTrust(trust, live)
				}
			}
			dec, err := gate.Evaluate(ctx, arandu.GateRequest{
				Scope:        scope,
				SessionTrust: trust,
				Action:       "tool.execute",
				Tool:         def,
				Call:         &call,
			})
			if err != nil {
				return arandu.ToolResult{}, err
			}
			switch dec.Kind {
			case arandu.DecisionRequireHuman:
				return arandu.ToolResult{}, &ApprovalRequiredError{
					Call:     call,
					Decision: dec,
				}
			case arandu.DecisionBlock:
				out, _ := json.Marshal(map[string]string{"blocked": dec.Reason})
				return arandu.ToolResult{
					CallID:  call.ID,
					Name:    call.Name,
					Output:  out,
					IsError: true,
				}, fmt.Errorf("%w: %s", arandu.ErrBlocked, dec.Reason)
			default:
				return next.Execute(ctx, call)
			}
		})
	}
}

// ApprovalRequiredError signals that a tool call suspended awaiting human authorization,
// carrying the exact turn state needed to resume without re-invoking the LLM.
type ApprovalRequiredError struct {
	Call           arandu.ToolCall
	Decision       arandu.GateDecision
	Messages       []arandu.Message
	RemainingCalls []arandu.ToolCall
	SessionTrust   arandu.TrustLevel
	Usage          arandu.Usage
}

func (e *ApprovalRequiredError) Error() string {
	return fmt.Sprintf("%v: %s (%s)", arandu.ErrApprovalRequired, e.Call.Name, e.Decision.Reason)
}

func (e *ApprovalRequiredError) Unwrap() error { return arandu.ErrApprovalRequired }
