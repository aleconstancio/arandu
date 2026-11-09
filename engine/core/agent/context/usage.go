package context

import (
	stdcontext "context"
	"fmt"
)

// Usage is the token and cost usage reported by a provider for one run.
//
// TotalTokens may be omitted by an adapter. Normalization derives it from
// PromptTokens plus CompletionTokens when it is zero, and rejects a total that
// is smaller than that sum. CostCents is part of usage because the runtime
// budgets and aggregates cost as well as tokens.
type Usage struct {
	PromptTokens     int   `json:"prompt_tokens"`
	CompletionTokens int   `json:"completion_tokens"`
	TotalTokens      int   `json:"total_tokens"`
	CostCents        int64 `json:"cost_cents,omitempty"`
}

// Total returns the effective total token count.
func (u Usage) Total() int {
	if u.TotalTokens > 0 {
		return u.TotalTokens
	}
	return u.PromptTokens + u.CompletionTokens
}

// Add returns the sum of two usage reports. The total is re-derived so callers
// can accumulate per-call reports that omit TotalTokens.
func (u Usage) Add(other Usage) Usage {
	prompt := u.PromptTokens + other.PromptTokens
	completion := u.CompletionTokens + other.CompletionTokens
	return Usage{
		PromptTokens:     prompt,
		CompletionTokens: completion,
		TotalTokens:      u.Total() + other.Total(),
		CostCents:        u.CostCents + other.CostCents,
	}
}

func (u Usage) normalize() (Usage, error) {
	if u.PromptTokens < 0 || u.CompletionTokens < 0 || u.TotalTokens < 0 {
		return Usage{}, fmt.Errorf("%w: negative token count", ErrInvalidUsage)
	}
	if u.CostCents < 0 {
		return Usage{}, fmt.Errorf("%w: negative cost", ErrInvalidUsage)
	}

	sum := u.PromptTokens + u.CompletionTokens
	if u.TotalTokens == 0 {
		u.TotalTokens = sum
	} else if u.TotalTokens < sum {
		return Usage{}, fmt.Errorf("%w: total %d below prompt+completion %d",
			ErrInvalidUsage, u.TotalTokens, sum)
	}
	return u, nil
}

// UsageSource reports provider-side usage for one run. An adapter binds the
// source to a run, model or provider instance; the interface stays neutral so
// provider packages do not leak into accounting. Usage is cumulative for the
// run, not a delta.
//
// Sources that cannot report usage return ErrUsageUnavailable. The accountant
// never calls the network itself; transports belong to the adapter.
type UsageSource interface {
	Usage(ctx stdcontext.Context) (Usage, error)
}

// UsageSourceFunc adapts a function to UsageSource.
type UsageSourceFunc func(ctx stdcontext.Context) (Usage, error)

// Usage calls f.
func (f UsageSourceFunc) Usage(ctx stdcontext.Context) (Usage, error) {
	return f(ctx)
}
