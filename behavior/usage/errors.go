package usage

import "errors"

var (
	// ErrInvalidRecord reports a usage record with a missing identifier, a
	// negative token or cost value, or an unusable timestamp.
	ErrInvalidRecord = errors.New("usage: invalid record")

	// ErrInvalidRate reports a model rate with a missing model or a negative
	// price.
	ErrInvalidRate = errors.New("usage: invalid model rate")

	// ErrInvalidQuery reports an aggregation query with an invalid scope,
	// time window or grouping.
	ErrInvalidQuery = errors.New("usage: invalid query")

	// ErrInvalidFilter reports a store filter with a missing tenant or an
	// inverted time window.
	ErrInvalidFilter = errors.New("usage: invalid filter")

	// ErrInvalidBudget reports a budget with a negative limit or an invalid
	// warning threshold.
	ErrInvalidBudget = errors.New("usage: invalid budget")

	// ErrInvalidAmount reports a provider-reported USD amount that is negative,
	// NaN or infinite.
	ErrInvalidAmount = errors.New("usage: invalid USD amount")

	// ErrRecordConflict reports a duplicate run/attempt/event key carrying a
	// different usage payload. The original record is never overwritten.
	ErrRecordConflict = errors.New("usage: conflicting usage record")

	// ErrOverflow reports integer arithmetic that would not fit in int64.
	ErrOverflow = errors.New("usage: integer overflow")

	// ErrNoStore reports an Aggregator constructed without a Store.
	ErrNoStore = errors.New("usage: store is required")

	// ErrInvalidPeriod reports a period that is not a valid half-open window or
	// a timestamp outside the supported range.
	ErrInvalidPeriod = errors.New("usage: invalid period")

	// ErrQuotaExceeded is a convenience sentinel for quota hooks. The package
	// never returns it on its own.
	ErrQuotaExceeded = errors.New("usage: quota exceeded")
)
