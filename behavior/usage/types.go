package usage

import (
	"fmt"
	"strings"
	"time"
)

// Tokens is the token accounting of one provider call.
//
// The buckets are independent. An adapter normalizes provider reports so a
// token is counted in exactly one bucket: providers that include reasoning
// tokens in output, or cached tokens in input, must split the report instead of
// setting both fields. Aggregation never derives one bucket from another.
type Tokens struct {
	InputTokens      int64 `json:"input_tokens"`
	OutputTokens     int64 `json:"output_tokens"`
	ReasoningTokens  int64 `json:"reasoning_tokens,omitempty"`
	CacheReadTokens  int64 `json:"cache_read_tokens,omitempty"`
	CacheWriteTokens int64 `json:"cache_write_tokens,omitempty"`
}

// Validate reports whether every token bucket is non-negative.
func (t Tokens) Validate() error {
	buckets := []struct {
		name  string
		value int64
	}{
		{"input", t.InputTokens},
		{"output", t.OutputTokens},
		{"reasoning", t.ReasoningTokens},
		{"cache read", t.CacheReadTokens},
		{"cache write", t.CacheWriteTokens},
	}
	for _, bucket := range buckets {
		if bucket.value < 0 {
			return fmt.Errorf("%w: negative %s tokens", ErrInvalidRecord, bucket.name)
		}
	}
	return nil
}

// Total returns the sum of every bucket and reports overflow.
func (t Tokens) Total() (int64, error) {
	total := t.InputTokens
	for _, value := range []int64{
		t.OutputTokens,
		t.ReasoningTokens,
		t.CacheReadTokens,
		t.CacheWriteTokens,
	} {
		next, err := addInt64(total, value)
		if err != nil {
			return 0, fmt.Errorf("%w: token total", ErrOverflow)
		}
		total = next
	}
	return total, nil
}

// Add returns the element-wise sum of two token counts. Any overflow is an
// error rather than a wrapped value.
func (t Tokens) Add(other Tokens) (Tokens, error) {
	var sum Tokens
	var err error
	if sum.InputTokens, err = addTokens("input", t.InputTokens, other.InputTokens); err != nil {
		return Tokens{}, err
	}
	if sum.OutputTokens, err = addTokens("output", t.OutputTokens, other.OutputTokens); err != nil {
		return Tokens{}, err
	}
	if sum.ReasoningTokens, err = addTokens("reasoning", t.ReasoningTokens, other.ReasoningTokens); err != nil {
		return Tokens{}, err
	}
	if sum.CacheReadTokens, err = addTokens("cache read", t.CacheReadTokens, other.CacheReadTokens); err != nil {
		return Tokens{}, err
	}
	if sum.CacheWriteTokens, err = addTokens("cache write", t.CacheWriteTokens, other.CacheWriteTokens); err != nil {
		return Tokens{}, err
	}
	return sum, nil
}

func addTokens(name string, left, right int64) (int64, error) {
	value, err := addInt64(left, right)
	if err != nil {
		return 0, fmt.Errorf("%w: %s tokens", ErrOverflow, name)
	}
	return value, nil
}

// UsageRecord is one provider usage report. EventID is the idempotency key
// within a tenant, run and attempt, so a retried event never double counts.
//
// Cost is expressed in integer micro-cents. CostReported distinguishes a cost
// supplied by the provider, including a genuine zero, from a value the
// Aggregator may compute from a registered ModelRate.
type UsageRecord struct {
	EventID        string    `json:"event_id"`
	TenantID       string    `json:"tenant_id"`
	RunID          string    `json:"run_id"`
	Attempt        int       `json:"attempt"`
	Provider       string    `json:"provider,omitempty"`
	Model          string    `json:"model"`
	At             time.Time `json:"at"`
	Tokens         Tokens    `json:"tokens"`
	CostMicroCents int64     `json:"cost_micro_cents"`
	CostReported   bool      `json:"cost_reported,omitempty"`
}

// Validate reports whether the record can be stored. At must already be set;
// the Aggregator and MemoryStore fill a zero timestamp from their clock before
// validating.
func (r *UsageRecord) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: record is required", ErrInvalidRecord)
	}
	for _, identifier := range []struct {
		name     string
		value    string
		required bool
	}{
		{"event id", r.EventID, true},
		{"tenant id", r.TenantID, true},
		{"run id", r.RunID, true},
		{"provider", r.Provider, false},
		{"model", r.Model, true},
	} {
		if err := validateIdentifier(identifier.name, identifier.value, identifier.required); err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidRecord, err)
		}
	}
	if r.Attempt < 0 {
		return fmt.Errorf("%w: attempt cannot be negative", ErrInvalidRecord)
	}
	if r.At.IsZero() {
		return fmt.Errorf("%w: timestamp is required", ErrInvalidRecord)
	}
	if err := r.Tokens.Validate(); err != nil {
		return err
	}
	if r.CostMicroCents < 0 {
		return fmt.Errorf("%w: cost cannot be negative", ErrInvalidRecord)
	}
	return nil
}

// Filter selects usage records for one tenant. From is inclusive and To is
// exclusive; a zero bound leaves that side open. RunID, when set, restricts the
// result to one run.
type Filter struct {
	TenantID string    `json:"tenant_id"`
	RunID    string    `json:"run_id,omitempty"`
	Model    string    `json:"model,omitempty"`
	From     time.Time `json:"from,omitempty"`
	To       time.Time `json:"to,omitempty"`
}

// Validate reports whether the filter is usable.
func (f *Filter) Validate() error {
	if f == nil {
		return fmt.Errorf("%w: filter is required", ErrInvalidFilter)
	}
	if err := validateIdentifier("tenant id", f.TenantID, true); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidFilter, err)
	}
	if f.RunID != "" {
		if err := validateIdentifier("run id", f.RunID, false); err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidFilter, err)
		}
	}
	if f.Model != "" {
		if err := validateIdentifier("model", f.Model, false); err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidFilter, err)
		}
	}
	if !f.From.IsZero() && !f.To.IsZero() && f.To.Before(f.From) {
		return fmt.Errorf("%w: to is before from", ErrInvalidFilter)
	}
	return nil
}

func (f *Filter) matches(record *UsageRecord) bool {
	if record.TenantID != f.TenantID {
		return false
	}
	if f.RunID != "" && record.RunID != f.RunID {
		return false
	}
	if f.Model != "" && record.Model != f.Model {
		return false
	}
	if !f.From.IsZero() && record.At.Before(f.From) {
		return false
	}
	if !f.To.IsZero() && !record.At.Before(f.To) {
		return false
	}
	return true
}

func validateIdentifier(name, value string, required bool) error {
	if required && value == "" {
		return fmt.Errorf("%s is required", name)
	}
	if strings.ContainsRune(value, 0) {
		return fmt.Errorf("%s contains a NUL byte", name)
	}
	return nil
}
