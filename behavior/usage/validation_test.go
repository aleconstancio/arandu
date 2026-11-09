package usage

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestUsageRecordValidation(t *testing.T) {
	valid := testRecord("evt", "tenant-a", "run-1", "m", fixedNow, Tokens{InputTokens: 1})
	if err := valid.Validate(); err != nil {
		t.Fatalf("valid record: %v", err)
	}

	tests := []struct {
		name   string
		mutate func(*UsageRecord)
	}{
		{"missing event", func(r *UsageRecord) { r.EventID = "" }},
		{"missing tenant", func(r *UsageRecord) { r.TenantID = "" }},
		{"missing run", func(r *UsageRecord) { r.RunID = "" }},
		{"missing model", func(r *UsageRecord) { r.Model = "" }},
		{"NUL in identifier", func(r *UsageRecord) { r.EventID = "evt\x00" }},
		{"negative attempt", func(r *UsageRecord) { r.Attempt = -1 }},
		{"zero timestamp", func(r *UsageRecord) { r.At = time.Time{} }},
		{"negative input tokens", func(r *UsageRecord) { r.Tokens.InputTokens = -1 }},
		{"negative output tokens", func(r *UsageRecord) { r.Tokens.OutputTokens = -1 }},
		{"negative reasoning tokens", func(r *UsageRecord) { r.Tokens.ReasoningTokens = -1 }},
		{"negative cache read", func(r *UsageRecord) { r.Tokens.CacheReadTokens = -1 }},
		{"negative cache write", func(r *UsageRecord) { r.Tokens.CacheWriteTokens = -1 }},
		{"negative cost", func(r *UsageRecord) { r.CostMicroCents = -1 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			record := valid
			tt.mutate(&record)
			if err := record.Validate(); !errors.Is(err, ErrInvalidRecord) {
				t.Fatalf("Validate error = %v, want ErrInvalidRecord", err)
			}
		})
	}

	var nilRecord *UsageRecord
	if err := nilRecord.Validate(); !errors.Is(err, ErrInvalidRecord) {
		t.Errorf("nil record error = %v, want ErrInvalidRecord", err)
	}
}

func TestFilterAndQueryValidation(t *testing.T) {
	if err := (&Filter{TenantID: "tenant-a"}).Validate(); err != nil {
		t.Fatalf("valid filter: %v", err)
	}
	if err := (&Filter{}).Validate(); !errors.Is(err, ErrInvalidFilter) {
		t.Errorf("missing tenant error = %v, want ErrInvalidFilter", err)
	}
	inverted := Filter{
		TenantID: "tenant-a",
		From:     fixedNow,
		To:       fixedNow.Add(-time.Minute),
	}
	if err := inverted.Validate(); !errors.Is(err, ErrInvalidFilter) {
		t.Errorf("inverted filter error = %v, want ErrInvalidFilter", err)
	}

	valid := &Query{Filter: Filter{TenantID: "tenant-a"}}
	if err := valid.Validate(); err != nil {
		t.Fatalf("valid query: %v", err)
	}

	tests := []struct {
		name  string
		query *Query
	}{
		{"missing tenant", &Query{}},
		{"unknown dimension", &Query{Filter: Filter{TenantID: "tenant-a"}, GroupBy: []Dimension{"workspace"}}},
		{"duplicate dimension", &Query{Filter: Filter{TenantID: "tenant-a"}, GroupBy: []Dimension{DimensionRun, DimensionRun}}},
		{"period without bucket", &Query{Filter: Filter{TenantID: "tenant-a"}, GroupBy: []Dimension{DimensionPeriod}}},
		{"bucket without period", &Query{Filter: Filter{TenantID: "tenant-a"}, Bucket: GranularityDay}},
		{"unknown bucket", &Query{Filter: Filter{TenantID: "tenant-a"}, GroupBy: []Dimension{DimensionPeriod}, Bucket: "quarter"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.query.Validate(); !errors.Is(err, ErrInvalidQuery) {
				t.Fatalf("Validate error = %v, want ErrInvalidQuery", err)
			}
		})
	}

	var nilQuery *Query
	if err := nilQuery.Validate(); !errors.Is(err, ErrInvalidQuery) {
		t.Errorf("nil query error = %v, want ErrInvalidQuery", err)
	}
}

func TestAggregatorConstructionAndNilInputs(t *testing.T) {
	if _, err := NewAggregator(nil); !errors.Is(err, ErrNoStore) {
		t.Fatalf("NewAggregator(nil) error = %v, want ErrNoStore", err)
	}

	aggregator := newTestAggregator(t)
	if err := aggregator.RegisterRate(nil); !errors.Is(err, ErrInvalidRate) {
		t.Errorf("RegisterRate(nil) error = %v, want ErrInvalidRate", err)
	}
	if _, err := aggregator.Record(context.Background(), nil); !errors.Is(err, ErrInvalidRecord) {
		t.Errorf("Record(nil) error = %v, want ErrInvalidRecord", err)
	}
	if _, err := aggregator.Aggregate(context.Background(), nil); !errors.Is(err, ErrInvalidQuery) {
		t.Errorf("Aggregate(nil) error = %v, want ErrInvalidQuery", err)
	}
}

func TestMemoryStoreFillsTimestamp(t *testing.T) {
	store := NewMemoryStore(WithStoreClock(func() time.Time { return fixedNow }))
	record := testRecord("evt", "tenant-a", "run-1", "m", time.Time{}, Tokens{InputTokens: 1})
	stored, created, err := store.Append(context.Background(), &record)
	if err != nil {
		t.Fatalf("Append: %v", err)
	}
	if !created {
		t.Fatal("record was not created")
	}
	if !stored.At.Equal(fixedNow) {
		t.Errorf("timestamp = %s, want %s", stored.At, fixedNow)
	}

	if _, err := store.Records(context.Background(), &Filter{}); !errors.Is(err, ErrInvalidFilter) {
		t.Errorf("Records with empty filter error = %v, want ErrInvalidFilter", err)
	}
}
