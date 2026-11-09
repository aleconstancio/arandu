package context

import (
	stdcontext "context"
	"errors"
	"strings"
	"testing"
	"time"
)

func newTestAccountant(t *testing.T, cfg Config) *Accountant {
	t.Helper()
	cfg.Now = func() time.Time { return time.Unix(1_700_000_000, 0).UTC() }
	accountant, err := NewAccountant(cfg)
	if err != nil {
		t.Fatalf("NewAccountant() error: %v", err)
	}
	return accountant
}

func TestRecordContext(t *testing.T) {
	accountant := newTestAccountant(t, Config{
		RunID:    "run-1",
		TenantID: "tenant-1",
		Budget:   Budget{MaxTokens: 100},
	})
	segments := []Segment{
		{Kind: KindMessages, ID: "m1", Content: "hello", Tokens: 60},
		{Kind: KindToolOutput, ID: "t1", Content: "result", Tokens: 30},
	}

	snapshot, err := accountant.RecordContext(segments)
	if err != nil {
		t.Fatalf("RecordContext() error: %v", err)
	}

	if snapshot.ContextTokens != 90 || snapshot.Breakdown.Total() != 90 {
		t.Errorf("context tokens = %d, want 90", snapshot.ContextTokens)
	}
	if snapshot.UsedTokens != 90 {
		t.Errorf("used tokens = %d, want 90 without provider usage", snapshot.UsedTokens)
	}
	if snapshot.ContextHash != SnapshotHash(segments) {
		t.Errorf("hash = %q, want %q", snapshot.ContextHash, SnapshotHash(segments))
	}
	if snapshot.Status != StatusWarning {
		t.Errorf("status = %q, want warning", snapshot.Status)
	}
	if snapshot.UsageAvailable {
		t.Error("usage should be unavailable before a provider report")
	}
}

func TestRecordContextRejectsInvalidSegmentWithoutChangingState(t *testing.T) {
	accountant := newTestAccountant(t, Config{})
	first := []Segment{{Kind: KindMessages, ID: "m1", Content: "hello", Tokens: 10}}
	firstSnapshot, err := accountant.RecordContext(first)
	if err != nil {
		t.Fatalf("RecordContext() error: %v", err)
	}

	_, err = accountant.RecordContext([]Segment{{Kind: "audio", Tokens: 1}})
	if !errors.Is(err, ErrInvalidSegment) {
		t.Fatalf("RecordContext() error = %v, want ErrInvalidSegment", err)
	}

	got := accountant.Snapshot()
	if got.ContextHash != firstSnapshot.ContextHash || got.ContextTokens != 10 {
		t.Errorf("state changed after invalid context: %+v", got)
	}
}

func TestObserveMissingUsageFallsBackToContext(t *testing.T) {
	accountant := newTestAccountant(t, Config{Budget: Budget{MaxTokens: 100}})
	if _, err := accountant.RecordContext([]Segment{
		{Kind: KindRetrieved, ID: "r1", Content: "doc", Tokens: 90},
	}); err != nil {
		t.Fatalf("RecordContext() error: %v", err)
	}

	source := UsageSourceFunc(func(stdcontext.Context) (Usage, error) {
		return Usage{}, ErrUsageUnavailable
	})
	snapshot, err := accountant.Observe(stdcontext.Background(), source)
	if err != nil {
		t.Fatalf("Observe() error: %v", err)
	}

	if snapshot.UsageAvailable {
		t.Error("usage available = true, want false")
	}
	if snapshot.Usage.Total() != 0 {
		t.Errorf("usage total = %d, want 0", snapshot.Usage.Total())
	}
	if snapshot.UsedTokens != 90 || snapshot.Status != StatusWarning {
		t.Errorf("used = %d status = %q, want 90 and warning",
			snapshot.UsedTokens, snapshot.Status)
	}
}

func TestObserveMissingUsageClearsPreviousReport(t *testing.T) {
	accountant := newTestAccountant(t, Config{Budget: Budget{MaxTokens: 100}})
	if _, err := accountant.RecordUsage(Usage{TotalTokens: 99}); err != nil {
		t.Fatalf("RecordUsage() error: %v", err)
	}

	source := UsageSourceFunc(func(stdcontext.Context) (Usage, error) {
		return Usage{}, ErrUsageUnavailable
	})
	snapshot, err := accountant.Observe(stdcontext.Background(), source)
	if err != nil {
		t.Fatalf("Observe() error: %v", err)
	}

	if snapshot.UsageAvailable || snapshot.Usage.Total() != 0 {
		t.Errorf("usage = %+v available = %v, want cleared",
			snapshot.Usage, snapshot.UsageAvailable)
	}
	if snapshot.Status == StatusStop {
		t.Error("stale usage still drives the hard stop")
	}
}

func TestObserveProviderError(t *testing.T) {
	accountant := newTestAccountant(t, Config{})
	if _, err := accountant.RecordContext([]Segment{
		{Kind: KindMessages, ID: "m1", Content: "hello", Tokens: 50},
	}); err != nil {
		t.Fatalf("RecordContext() error: %v", err)
	}

	providerErr := errors.New("provider exploded")
	source := UsageSourceFunc(func(stdcontext.Context) (Usage, error) {
		return Usage{}, providerErr
	})
	snapshot, err := accountant.Observe(stdcontext.Background(), source)
	if !errors.Is(err, ErrUsageSource) {
		t.Fatalf("Observe() error = %v, want ErrUsageSource", err)
	}
	if !errors.Is(err, providerErr) {
		t.Fatalf("Observe() error = %v, want wrapped provider error", err)
	}
	if !strings.Contains(err.Error(), "provider exploded") {
		t.Errorf("error %q does not preserve provider detail", err)
	}
	if snapshot.UsageAvailable || snapshot.UsedTokens != 50 {
		t.Errorf("snapshot changed after provider error: %+v", snapshot)
	}
}

func TestObserveProviderErrorKeepsPreviousUsage(t *testing.T) {
	accountant := newTestAccountant(t, Config{Budget: Budget{MaxTokens: 100}})
	if _, err := accountant.RecordUsage(Usage{TotalTokens: 70}); err != nil {
		t.Fatalf("RecordUsage() error: %v", err)
	}

	source := UsageSourceFunc(func(stdcontext.Context) (Usage, error) {
		return Usage{}, errors.New("timeout")
	})
	snapshot, err := accountant.Observe(stdcontext.Background(), source)
	if !errors.Is(err, ErrUsageSource) {
		t.Fatalf("Observe() error = %v, want ErrUsageSource", err)
	}
	if !snapshot.UsageAvailable || snapshot.UsedTokens != 70 {
		t.Errorf("previous usage lost: %+v", snapshot)
	}
}

func TestObserveHonorsContextCancellation(t *testing.T) {
	accountant := newTestAccountant(t, Config{})
	ctx, cancel := stdcontext.WithCancel(stdcontext.Background())
	cancel()

	source := UsageSourceFunc(func(ctx stdcontext.Context) (Usage, error) {
		return Usage{}, ctx.Err()
	})
	if _, err := accountant.Observe(ctx, source); !errors.Is(err, stdcontext.Canceled) {
		t.Fatalf("Observe() error = %v, want context.Canceled", err)
	}
}

func TestObserveNilSource(t *testing.T) {
	accountant := newTestAccountant(t, Config{})
	if _, err := accountant.Observe(stdcontext.Background(), nil); !errors.Is(err, ErrUsageSource) {
		t.Fatalf("Observe() error = %v, want ErrUsageSource", err)
	}
}

func TestAccountantRejectsInvalidUsage(t *testing.T) {
	accountant := newTestAccountant(t, Config{})
	if _, err := accountant.RecordUsage(Usage{PromptTokens: -1}); !errors.Is(err, ErrInvalidUsage) {
		t.Fatalf("RecordUsage() error = %v, want ErrInvalidUsage", err)
	}
}

func TestCompactionPolicyDecision(t *testing.T) {
	accountant := newTestAccountant(t, Config{
		Budget: Budget{MaxTokens: 100},
		Compaction: CompactionPolicy{
			Enabled:      true,
			Strategy:     StrategyTruncate,
			TriggerRatio: 0.8,
			TargetRatio:  0.5,
			Preserve:     []Kind{KindSchemas},
			KeepRecent:   4,
		},
	})

	snapshot, err := accountant.RecordUsage(Usage{TotalTokens: 79})
	if err != nil {
		t.Fatalf("RecordUsage() error: %v", err)
	}
	if snapshot.Compaction.Required {
		t.Error("compaction required below trigger")
	}
	if snapshot.Compaction.TriggerTokens != 80 || snapshot.Compaction.TargetTokens != 50 {
		t.Errorf("trigger/target = %d/%d, want 80/50",
			snapshot.Compaction.TriggerTokens, snapshot.Compaction.TargetTokens)
	}

	snapshot, err = accountant.RecordUsage(Usage{TotalTokens: 80})
	if err != nil {
		t.Fatalf("RecordUsage() error: %v", err)
	}
	if !snapshot.Compaction.Required {
		t.Fatal("compaction not required at trigger")
	}
	if snapshot.Compaction.Strategy != StrategyTruncate {
		t.Errorf("strategy = %q, want %q", snapshot.Compaction.Strategy, StrategyTruncate)
	}
	if len(snapshot.Compaction.Preserve) != 1 || snapshot.Compaction.Preserve[0] != KindSchemas {
		t.Errorf("preserve = %+v, want [schemas]", snapshot.Compaction.Preserve)
	}
	if snapshot.Compaction.KeepRecent != 4 {
		t.Errorf("keep recent = %d, want 4", snapshot.Compaction.KeepRecent)
	}
}

func TestCompactionPolicyDisabled(t *testing.T) {
	accountant := newTestAccountant(t, Config{Budget: Budget{MaxTokens: 100}})

	snapshot, err := accountant.RecordUsage(Usage{TotalTokens: 100})
	if err != nil {
		t.Fatalf("RecordUsage() error: %v", err)
	}
	if snapshot.Status != StatusStop {
		t.Errorf("status = %q, want stop", snapshot.Status)
	}
	if snapshot.Compaction.Required {
		t.Error("disabled policy required compaction")
	}
}

func TestCompactionPolicyDefaults(t *testing.T) {
	policy := CompactionPolicy{Enabled: true}
	normalized, err := policy.normalize()
	if err != nil {
		t.Fatalf("normalize() error: %v", err)
	}
	if normalized.Strategy != StrategySummarize {
		t.Errorf("strategy = %q, want summarize", normalized.Strategy)
	}
	if normalized.TriggerRatio != DefaultCompactionTrigger {
		t.Errorf("trigger = %v, want %v", normalized.TriggerRatio, DefaultCompactionTrigger)
	}
	if normalized.TargetRatio != DefaultCompactionTarget {
		t.Errorf("target = %v, want %v", normalized.TargetRatio, DefaultCompactionTarget)
	}
}

func TestCompactionPolicyValidation(t *testing.T) {
	tests := []struct {
		name   string
		policy CompactionPolicy
	}{
		{name: "unknown strategy", policy: CompactionPolicy{Enabled: true, Strategy: "merge"}},
		{name: "zero trigger", policy: CompactionPolicy{Enabled: true, TriggerRatio: -0.1}},
		{name: "trigger over one", policy: CompactionPolicy{Enabled: true, TriggerRatio: 1.1}},
		{name: "target above trigger", policy: CompactionPolicy{
			Enabled: true, TriggerRatio: 0.5, TargetRatio: 0.6,
		}},
		{name: "negative keep recent", policy: CompactionPolicy{Enabled: true, KeepRecent: -1}},
		{name: "unknown preserve", policy: CompactionPolicy{
			Enabled: true, Preserve: []Kind{"audio"},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := NewAccountant(Config{Compaction: tt.policy}); !errors.Is(err, ErrInvalidPolicy) {
				t.Fatalf("NewAccountant() error = %v, want ErrInvalidPolicy", err)
			}
		})
	}
}

func TestHooksReceiveRunAndTenantSnapshots(t *testing.T) {
	var runSnapshots, tenantSnapshots []Snapshot
	accountant := newTestAccountant(t, Config{
		RunID:    "run-1",
		TenantID: "tenant-1",
		Budget:   Budget{MaxTokens: 100},
		Hooks: Hooks{
			OnRun:    func(snapshot Snapshot) { runSnapshots = append(runSnapshots, snapshot) },
			OnTenant: func(snapshot Snapshot) { tenantSnapshots = append(tenantSnapshots, snapshot) },
		},
	})

	if _, err := accountant.RecordContext([]Segment{
		{Kind: KindMessages, ID: "m1", Content: "hello", Tokens: 10},
	}); err != nil {
		t.Fatalf("RecordContext() error: %v", err)
	}
	if _, err := accountant.RecordUsage(Usage{TotalTokens: 90, CostCents: 12}); err != nil {
		t.Fatalf("RecordUsage() error: %v", err)
	}

	if len(runSnapshots) != 2 || len(tenantSnapshots) != 2 {
		t.Fatalf("hook calls = %d run / %d tenant, want 2/2",
			len(runSnapshots), len(tenantSnapshots))
	}
	last := runSnapshots[len(runSnapshots)-1]
	if last.RunID != "run-1" || last.TenantID != "tenant-1" {
		t.Errorf("snapshot ids = %q/%q", last.RunID, last.TenantID)
	}
	if last.Usage.CostCents != 12 || last.Status != StatusWarning {
		t.Errorf("snapshot usage/status = %+v/%q", last.Usage, last.Status)
	}
}
