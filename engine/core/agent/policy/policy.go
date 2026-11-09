package policy

import (
	"strings"
	"sync"
)

// Effect is the result of a policy evaluation.
type Effect string

const (
	// EffectAllow permits the action.
	EffectAllow Effect = "allow"
	// EffectAsk requires explicit human approval before the action runs.
	EffectAsk Effect = "ask"
	// EffectDeny blocks the action.
	EffectDeny Effect = "deny"
)

const (
	reasonNoMatch          = "no matching rule"
	reasonInvalidDecision  = "invalid decision fails closed"
	reasonInvalidEffect    = "invalid effect fails closed"
	reasonInvalidRule      = "invalid rule effect; human approval required"
	reasonNoAction         = "request has no tool or action"
	reasonNoRules          = "no policy rules configured"
	reasonClassifierFailed = "classifier unavailable; human approval required"
	reasonClassifierBad    = "classifier returned an invalid effect; human approval required"
	reasonHookFailed       = "permission hook unavailable; human approval required"
	reasonHookBad          = "permission hook returned an invalid decision; human approval required"
)

// Valid reports whether e is a known effect.
func (e Effect) Valid() bool {
	switch e {
	case EffectAllow, EffectAsk, EffectDeny:
		return true
	default:
		return false
	}
}

// Statement is a single allow/ask/deny rule.
//
// Tool, Action and Resource are wildcard patterns. An empty field matches any
// value. Action holds the operation or, for legacy policies, the tool name.
type Statement struct {
	Tool     string `json:"tool,omitempty"`   // tool pattern like "bash" or "write_*"
	Action   string `json:"action"`           // action pattern like "exec"
	Effect   Effect `json:"effect"`           // allow, ask or deny
	Resource string `json:"resource"`         // resource pattern like "/tmp/*"
	Reason   string `json:"reason,omitempty"` // audited explanation
}

// Service evaluates policy statements for agent actions.
//
// Evaluate keeps the legacy last-match-wins semantics. Implementations that
// also implement RequestEvaluator provide full tool/action/resource matching
// and deny > ask > allow precedence to Gate.
type Service interface {
	Load(statements []Statement)
	Evaluate(action, resource string) Effect
	HasRules() bool
}

// RequestEvaluator is an optional extension of Service for gate evaluation. It
// reports the winning effect together with its provenance so decisions can be
// audited without re-evaluating.
type RequestEvaluator interface {
	EvaluateRequest(req Request) Decision
}

// InMemoryService is a thread-safe in-memory policy service.
type InMemoryService struct {
	mu         sync.RWMutex
	statements []Statement
}

// NewService creates a new policy service with the given statements.
func NewService(statements []Statement) *InMemoryService {
	return &InMemoryService{statements: statements}
}

// Load replaces the service's statements.
func (s *InMemoryService) Load(statements []Statement) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.statements = statements
}

// Evaluate returns the last matching statement's effect, or allow when no
// statement matches. It is the legacy API; Gate uses EvaluateRequest.
func (s *InMemoryService) Evaluate(action, resource string) Effect {
	req := Request{Tool: action, Action: action, Resource: resource}

	s.mu.RLock()
	defer s.mu.RUnlock()

	result := EffectAllow
	matched := false

	for i := range s.statements {
		stmt := &s.statements[i]
		if stmt.matches(req) {
			result = stmt.Effect
			matched = true
		}
	}

	if !matched {
		return EffectAllow
	}
	return result
}

// EvaluateRequest applies deny > ask > allow precedence. A deny is terminal; an
// ask outranks an allow. Invalid rule effects fail closed to deny. When no
// statement matches the decision is a default allow, matching the legacy
// Service behavior.
func (s *InMemoryService) EvaluateRequest(req Request) Decision {
	req = req.normalized()

	s.mu.RLock()
	defer s.mu.RUnlock()

	var deny, ask, allow *Statement
	for i := range s.statements {
		stmt := &s.statements[i]
		if !stmt.matches(req) {
			continue
		}
		switch stmt.Effect {
		case EffectDeny:
			deny = stmt
		case EffectAsk:
			ask = stmt
		case EffectAllow:
			allow = stmt
		default:
			// Misconfigured rules fail closed.
			deny = stmt
		}
	}

	switch {
	case deny != nil:
		return statementDecision(EffectDeny, deny)
	case ask != nil:
		return statementDecision(EffectAsk, ask)
	case allow != nil:
		return statementDecision(EffectAllow, allow)
	default:
		return Decision{
			Effect:  EffectAllow,
			Reason:  reasonNoMatch,
			Source:  SourceDefault,
			Default: true,
		}
	}
}

// HasRules reports whether the service holds any statements.
func (s *InMemoryService) HasRules() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.statements) > 0
}

func statementDecision(effect Effect, stmt *Statement) Decision {
	return Decision{
		Effect:  effect,
		Reason:  stmt.Reason,
		Source:  SourceRule,
		Matched: true,
	}
}

func (s *Statement) matches(req Request) bool {
	return matchWildcard(req.Tool, s.Tool) &&
		matchWildcard(req.actionName(), s.Action) &&
		matchWildcard(req.Resource, s.Resource)
}

func matchWildcard(s, pattern string) bool {
	if pattern == "*" || pattern == "" {
		return true
	}
	if !strings.Contains(pattern, "*") {
		return s == pattern
	}

	parts := strings.Split(pattern, "*")
	idx := 0
	for _, part := range parts {
		if part == "" {
			continue
		}
		pos := strings.Index(s[idx:], part)
		if pos == -1 {
			return false
		}
		idx += pos + len(part)
	}
	return true
}

var (
	_ Service          = (*InMemoryService)(nil)
	_ RequestEvaluator = (*InMemoryService)(nil)
)
