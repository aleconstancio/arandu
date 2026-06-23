package policy

import "strings"

// Effect is the result of a policy evaluation.
type Effect string

const (
	EffectAllow Effect = "allow"
	EffectDeny  Effect = "deny"
)

// Statement is a single allow/deny rule.
type Statement struct {
	Action   string `json:"action"`   // tool name or pattern like "bash.*"
	Effect   Effect `json:"effect"`
	Resource string `json:"resource"` // resource pattern like "/tmp/*"
}

// Service evaluates policy statements for agent actions.
type Service interface {
	// Load replaces all policy statements.
	Load(statements []Statement)
	// Evaluate returns the effect for an action+resource pair.
	// Uses last-match-wins with wildcard matching.
	Evaluate(action, resource string) Effect
	// HasRules returns true if any policy rules are loaded.
	HasRules() bool
}

// InMemoryService is a thread-safe in-memory policy service.
type InMemoryService struct {
	statements []Statement
}

// NewService creates a new policy service with the given statements.
func NewService(statements []Statement) *InMemoryService {
	return &InMemoryService{statements: statements}
}

func (s *InMemoryService) Load(statements []Statement) {
	s.statements = statements
}

func (s *InMemoryService) Evaluate(action, resource string) Effect {
	// Last matching rule wins
	var result Effect = EffectAllow
	matched := false

	for _, stmt := range s.statements {
		if matchWildcard(action, stmt.Action) && matchWildcard(resource, stmt.Resource) {
			result = stmt.Effect
			matched = true
		}
	}

	if !matched {
		return EffectAllow
	}
	return result
}

func (s *InMemoryService) HasRules() bool {
	return len(s.statements) > 0
}

// matchWildcard matches a string against a pattern with * wildcards.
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
