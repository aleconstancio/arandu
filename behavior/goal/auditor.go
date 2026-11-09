package goal

import "context"

// Auditor judges whether a goal should continue, is done or is blocked. It
// receives a snapshot and must not mutate engine state. Implementations may
// call an LLM; the engine itself never does, so tests inject fakes.
type Auditor interface {
	Audit(ctx context.Context, g *Goal) (Verdict, error)
}

// AuditorFunc adapts a function to Auditor.
type AuditorFunc func(ctx context.Context, g *Goal) (Verdict, error)

// Audit implements Auditor.
func (f AuditorFunc) Audit(ctx context.Context, g *Goal) (Verdict, error) {
	if f == nil {
		return "", ErrNoAuditor
	}
	return f(ctx, g)
}
