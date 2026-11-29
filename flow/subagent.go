package flow

import (
	"context"
	"fmt"
	"time"

	"github.com/aleconstancio/arandu"
)

// Baton is an ephemeral, single-turn handoff token passed to an isolated subagent
// without mutating the parent conversation history.
type Baton struct {
	ID            string
	Scope         arandu.Scope
	RunID         string
	OwnerAgentID  string
	CarryClaimIDs []string
	Summary       string
	OpenQuestions []string
	NextAction    string
	ExpiresAt     time.Time
}

// SubagentFunc executes a bounded task using an ephemeral Baton handoff.
type SubagentFunc func(ctx context.Context, baton *Baton) (summary string, err error)

// RunSubagent runs fn in an isolated child context carrying scope and baton metadata.
func RunSubagent(
	ctx context.Context,
	scope arandu.Scope,
	baton Baton,
	fn SubagentFunc,
) (string, error) {
	if fn == nil {
		return "", fmt.Errorf("%w: subagent function is required", arandu.ErrValidation)
	}
	baton.Scope = scope
	if baton.ExpiresAt.IsZero() {
		baton.ExpiresAt = time.Now().UTC().Add(5 * time.Minute)
	}
	return fn(arandu.WithScope(ctx, scope), &baton)
}
