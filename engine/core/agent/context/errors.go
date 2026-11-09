package context

import "errors"

var (
	// ErrInvalidUsage reports a usage report with negative or inconsistent
	// token or cost values.
	ErrInvalidUsage = errors.New("context: invalid usage")
	// ErrInvalidBudget reports a budget the accountant cannot use.
	ErrInvalidBudget = errors.New("context: invalid budget")
	// ErrInvalidPolicy reports an invalid compaction policy.
	ErrInvalidPolicy = errors.New("context: invalid compaction policy")
	// ErrInvalidSegment reports a context segment with an unknown kind or
	// negative token count.
	ErrInvalidSegment = errors.New("context: invalid segment")
	// ErrUsageUnavailable reports that a provider does not expose usage. It is
	// an expected condition, not a provider failure: Observe keeps accounting
	// with the context breakdown and marks the snapshot as unavailable.
	ErrUsageUnavailable = errors.New("context: provider usage unavailable")
	// ErrUsageSource reports a provider usage source failure. Errors returned by
	// a UsageSource are wrapped with it; errors.Is unwraps the cause.
	ErrUsageSource = errors.New("context: provider usage source")
)
