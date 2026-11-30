package probat

import (
	"context"
	"errors"
)

// Scope identifies tenant, workspace, actor, and delegation boundaries.
// Every persisted store, evidence query, approval, and guard enforces TenantID.
type Scope struct {
	TenantID    string `json:"tenant_id"`
	SpaceID     string `json:"space_id,omitempty"`
	ActorID     string `json:"actor_id,omitempty"`
	AgentID     string `json:"agent_id,omitempty"`
	DelegatedBy string `json:"delegated_by,omitempty"`
	MandateID   string `json:"mandate_id,omitempty"`
}

// Validate checks that Scope carries at least a non-empty TenantID.
func (s Scope) Validate() error {
	if s.TenantID == "" {
		return errors.New("probat: scope tenant_id is required")
	}
	return nil
}

type scopeCtxKey struct{}

// WithScope attaches an immutable Scope to ctx so downstream guards and stores
// enforce tenant isolation uniformly.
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
