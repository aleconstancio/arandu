package context

import (
	"errors"
	"testing"
)

func TestUsageNormalize(t *testing.T) {
	t.Run("derives total", func(t *testing.T) {
		usage, err := Usage{PromptTokens: 30, CompletionTokens: 12}.normalize()
		if err != nil {
			t.Fatalf("normalize() error: %v", err)
		}
		if usage.TotalTokens != 42 {
			t.Errorf("total = %d, want 42", usage.TotalTokens)
		}
	})

	t.Run("keeps explicit total", func(t *testing.T) {
		usage, err := Usage{PromptTokens: 30, CompletionTokens: 12, TotalTokens: 50}.normalize()
		if err != nil {
			t.Fatalf("normalize() error: %v", err)
		}
		if usage.TotalTokens != 50 {
			t.Errorf("total = %d, want 50", usage.TotalTokens)
		}
	})

	tests := []struct {
		name  string
		usage Usage
	}{
		{name: "negative prompt", usage: Usage{PromptTokens: -1}},
		{name: "negative completion", usage: Usage{CompletionTokens: -1}},
		{name: "negative total", usage: Usage{TotalTokens: -1}},
		{name: "negative cost", usage: Usage{CostCents: -1}},
		{name: "total below sum", usage: Usage{PromptTokens: 10, CompletionTokens: 5, TotalTokens: 12}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := tt.usage.normalize(); !errors.Is(err, ErrInvalidUsage) {
				t.Fatalf("normalize() error = %v, want ErrInvalidUsage", err)
			}
		})
	}
}

func TestUsageAdd(t *testing.T) {
	a := Usage{PromptTokens: 10, CompletionTokens: 2, CostCents: 3}
	b := Usage{PromptTokens: 5, CompletionTokens: 8, CostCents: 4}

	got := a.Add(b)

	if got.PromptTokens != 15 || got.CompletionTokens != 10 {
		t.Errorf("tokens = %d/%d, want 15/10", got.PromptTokens, got.CompletionTokens)
	}
	if got.Total() != 25 {
		t.Errorf("total = %d, want 25", got.Total())
	}
	if got.CostCents != 7 {
		t.Errorf("cost = %d, want 7", got.CostCents)
	}
}

func TestBreakdownOf(t *testing.T) {
	segments := []Segment{
		{Kind: KindMessages, ID: "m1", Content: "hello", Tokens: 10},
		{Kind: KindMessages, ID: "m2", Content: "world", Tokens: 5},
		{Kind: KindToolOutput, ID: "t1", Content: "ok", Tokens: 7},
		{Kind: KindSchemas, ID: "s1", Content: "{}", Tokens: 3},
		{Kind: KindSkills, ID: "k1", Content: "skill", Tokens: 2},
		{Kind: KindRetrieved, ID: "r1", Content: "doc", Tokens: 11},
	}

	breakdown, err := BreakdownOf(segments)
	if err != nil {
		t.Fatalf("BreakdownOf() error: %v", err)
	}

	if breakdown.Messages != 15 {
		t.Errorf("messages = %d, want 15", breakdown.Messages)
	}
	if breakdown.ToolOutput != 7 {
		t.Errorf("tool output = %d, want 7", breakdown.ToolOutput)
	}
	if breakdown.Schemas != 3 {
		t.Errorf("schemas = %d, want 3", breakdown.Schemas)
	}
	if breakdown.Skills != 2 {
		t.Errorf("skills = %d, want 2", breakdown.Skills)
	}
	if breakdown.Retrieved != 11 {
		t.Errorf("retrieved = %d, want 11", breakdown.Retrieved)
	}
	if breakdown.Total() != 38 {
		t.Errorf("total = %d, want 38", breakdown.Total())
	}

	sum := Breakdown{Messages: 15}.
		Add(Breakdown{ToolOutput: 7}).
		Add(Breakdown{Schemas: 3}).
		Add(Breakdown{Skills: 2}).
		Add(Breakdown{Retrieved: 11})
	if sum != breakdown {
		t.Errorf("Add() = %+v, want %+v", sum, breakdown)
	}
}

func TestBreakdownOfRejectsInvalidSegments(t *testing.T) {
	tests := []struct {
		name     string
		segments []Segment
	}{
		{
			name:     "unknown kind",
			segments: []Segment{{Kind: "audio", Tokens: 1}},
		},
		{
			name:     "negative tokens",
			segments: []Segment{{Kind: KindMessages, Tokens: -1}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := BreakdownOf(tt.segments); !errors.Is(err, ErrInvalidSegment) {
				t.Fatalf("BreakdownOf() error = %v, want ErrInvalidSegment", err)
			}
		})
	}
}

func TestSnapshotHash(t *testing.T) {
	segments := []Segment{
		{Kind: KindMessages, ID: "m1", Content: "hello", Tokens: 10},
		{Kind: KindRetrieved, ID: "r1", Content: "doc", Tokens: 20},
	}

	hash := SnapshotHash(segments)
	if hash == "" {
		t.Fatal("hash is empty")
	}
	if got := SnapshotHash(nil); got == "" {
		t.Fatal("empty context hash is empty")
	}

	reordered := []Segment{segments[1], segments[0]}
	if got := SnapshotHash(reordered); got != hash {
		t.Errorf("order changed hash: %q != %q", got, hash)
	}

	changed := []Segment{segments[0], {Kind: KindRetrieved, ID: "r1", Content: "other", Tokens: 20}}
	if got := SnapshotHash(changed); got == hash {
		t.Error("content change did not change hash")
	}

	reidentified := []Segment{segments[0], {Kind: KindRetrieved, ID: "r2", Content: "doc", Tokens: 20}}
	if got := SnapshotHash(reidentified); got == hash {
		t.Error("id change did not change hash")
	}

	rekinded := []Segment{segments[0], {Kind: KindSkills, ID: "r1", Content: "doc", Tokens: 20}}
	if got := SnapshotHash(rekinded); got == hash {
		t.Error("kind change did not change hash")
	}

	// Length-prefixed encoding must not let field boundaries collide.
	left := []Segment{{Kind: KindMessages, ID: "a", Content: "bc"}}
	right := []Segment{{Kind: KindMessages, ID: "ab", Content: "c"}}
	if SnapshotHash(left) == SnapshotHash(right) {
		t.Error("field boundary collision")
	}
}

func TestBudgetThresholds(t *testing.T) {
	tests := []struct {
		name         string
		tokens       int
		wantStatus   Status
		wantWarnings int
	}{
		{name: "below first threshold", tokens: 49, wantStatus: StatusOK, wantWarnings: 0},
		{name: "first threshold", tokens: 50, wantStatus: StatusWarning, wantWarnings: 1},
		{name: "between thresholds", tokens: 79, wantStatus: StatusWarning, wantWarnings: 1},
		{name: "second threshold", tokens: 80, wantStatus: StatusWarning, wantWarnings: 2},
		{name: "below hard stop", tokens: 99, wantStatus: StatusWarning, wantWarnings: 2},
		{name: "hard stop", tokens: 100, wantStatus: StatusStop, wantWarnings: 2},
		{name: "above hard stop", tokens: 101, wantStatus: StatusStop, wantWarnings: 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			accountant := newTestAccountant(t, Config{
				Budget: Budget{MaxTokens: 100, WarnAt: []float64{0.5, 0.8}},
			})
			snapshot, err := accountant.RecordUsage(Usage{TotalTokens: tt.tokens})
			if err != nil {
				t.Fatalf("RecordUsage() error: %v", err)
			}
			if snapshot.Status != tt.wantStatus {
				t.Errorf("status = %q, want %q", snapshot.Status, tt.wantStatus)
			}
			if len(snapshot.Warnings) != tt.wantWarnings {
				t.Errorf("warnings = %d, want %d", len(snapshot.Warnings), tt.wantWarnings)
			}
		})
	}
}

func TestBudgetDefaultWarning(t *testing.T) {
	accountant := newTestAccountant(t, Config{Budget: Budget{MaxTokens: 100}})

	snapshot, err := accountant.RecordUsage(Usage{TotalTokens: 80})
	if err != nil {
		t.Fatalf("RecordUsage() error: %v", err)
	}
	if snapshot.Status != StatusWarning {
		t.Fatalf("status = %q, want warning", snapshot.Status)
	}
	if len(snapshot.Warnings) != 1 || snapshot.Warnings[0].Threshold != DefaultWarnAt {
		t.Fatalf("warnings = %+v, want one at %v", snapshot.Warnings, DefaultWarnAt)
	}
}

func TestBudgetCostHardStop(t *testing.T) {
	accountant := newTestAccountant(t, Config{
		Budget: Budget{MaxCostCents: 100, WarnAt: []float64{0.5}},
	})

	snapshot, err := accountant.RecordUsage(Usage{TotalTokens: 1, CostCents: 50})
	if err != nil {
		t.Fatalf("RecordUsage() error: %v", err)
	}
	if snapshot.Status != StatusWarning {
		t.Errorf("status = %q, want warning", snapshot.Status)
	}
	if len(snapshot.Warnings) != 1 || snapshot.Warnings[0].Kind != WarningCost {
		t.Errorf("warnings = %+v, want one cost warning", snapshot.Warnings)
	}

	snapshot, err = accountant.RecordUsage(Usage{TotalTokens: 1, CostCents: 100})
	if err != nil {
		t.Fatalf("RecordUsage() error: %v", err)
	}
	if snapshot.Status != StatusStop {
		t.Errorf("status = %q, want stop", snapshot.Status)
	}
}

func TestBudgetUnbounded(t *testing.T) {
	accountant := newTestAccountant(t, Config{})

	snapshot, err := accountant.RecordUsage(Usage{TotalTokens: 1_000_000})
	if err != nil {
		t.Fatalf("RecordUsage() error: %v", err)
	}
	if snapshot.Status != StatusOK || len(snapshot.Warnings) != 0 {
		t.Errorf("status = %q warnings = %+v, want ok with no warnings",
			snapshot.Status, snapshot.Warnings)
	}
}

func TestBudgetValidation(t *testing.T) {
	tests := []struct {
		name   string
		budget Budget
	}{
		{name: "negative tokens", budget: Budget{MaxTokens: -1}},
		{name: "negative cost", budget: Budget{MaxCostCents: -1}},
		{name: "zero threshold", budget: Budget{MaxTokens: 100, WarnAt: []float64{0}}},
		{name: "negative threshold", budget: Budget{MaxTokens: 100, WarnAt: []float64{-0.5}}},
		{name: "over one", budget: Budget{MaxTokens: 100, WarnAt: []float64{1.1}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := NewAccountant(Config{Budget: tt.budget}); !errors.Is(err, ErrInvalidBudget) {
				t.Fatalf("NewAccountant() error = %v, want ErrInvalidBudget", err)
			}
		})
	}
}
