package arandu

import (
	"context"
	"errors"
)

// Scope identifies tenant, workspace, agent, and actor boundaries.
// Every persisted store, memory query, run, and tool guard enforces TenantID.
type Scope struct {
	TenantID string `json:"tenant_id"`
	SpaceID  string `json:"space_id,omitempty"`
	AgentID  string `json:"agent_id,omitempty"`
	ActorID  string `json:"actor_id,omitempty"`
}

// Validate checks that Scope carries at least a non-empty TenantID.
func (s Scope) Validate() error {
	if s.TenantID == "" {
		return errors.New("arandu: scope tenant_id is required")
	}
	return nil
}

type scopeCtxKey struct{}

// WithScope attaches an immutable Scope to ctx so downstream retrievers,
// tool guards, and stores enforce tenant isolation uniformly.
func WithScope(ctx context.Context, s Scope) context.Context {
	return context.WithValue(ctx, scopeCtxKey{}, s)
}

// ScopeFrom extracts the Scope attached via WithScope.
func ScopeFrom(ctx context.Context) (Scope, bool) {
	if ctx == nil {
		return Scope{}, false
	}
	s, ok := ctx.Value(scopeCtxKey{}).(Scope)
	return s, ok && s.TenantID != ""
}
