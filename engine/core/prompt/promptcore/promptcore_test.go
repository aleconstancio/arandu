package promptcore

import (
	"testing"
)

func TestContextWindow_AssemblyBudget(t *testing.T) {
	w := ContextWindow{
		ModelLimit:      128000,
		ResponseReserve: 4096,
		ExternalTokens:  2048,
		PreambleTokens:  512,
	}

	budget := w.AssemblyBudget()
	expected := 128000 - 4096 - 2048 - 512
	if budget != expected {
		t.Errorf("expected %d, got %d", expected, budget)
	}
}

func TestContextWindow_AssemblyBudget_NegativeFloor(t *testing.T) {
	w := ContextWindow{
		ModelLimit:      100,
		ResponseReserve: 200,
	}

	budget := w.AssemblyBudget()
	if budget != 0 {
		t.Errorf("expected 0 for negative result, got %d", budget)
	}
}

func TestContextWindow_WithPreamble(t *testing.T) {
	w := ContextWindow{ModelLimit: 1000, ResponseReserve: 100}
	w2 := w.WithPreamble(200)

	if w.PreambleTokens != 0 {
		t.Error("WithPreamble should not mutate original")
	}
	if w2.PreambleTokens != 200 {
		t.Errorf("expected preamble 200, got %d", w2.PreambleTokens)
	}
}

func TestLayer_Validate_Valid(t *testing.T) {
	l := Layer{Name: "test", Priority: 50, MaxTokens: 1000, MinTokens: 100}
	if err := l.Validate(); err != nil {
		t.Errorf("expected valid layer, got %v", err)
	}
}

func TestLayer_Validate_NegativePriority(t *testing.T) {
	l := Layer{Name: "test", Priority: -1, MaxTokens: 1000}
	if err := l.Validate(); err == nil {
		t.Error("expected error for negative priority")
	}
}

func TestLayer_Validate_PriorityTooHigh(t *testing.T) {
	l := Layer{Name: "test", Priority: 101, MaxTokens: 1000}
	if err := l.Validate(); err == nil {
		t.Error("expected error for priority > 100")
	}
}

func TestLayer_Validate_ZeroMaxTokens(t *testing.T) {
	l := Layer{Name: "test", Priority: 50, MaxTokens: 0}
	if err := l.Validate(); err == nil {
		t.Error("expected error for zero max_tokens")
	}
}

func TestLayer_Validate_MinGreaterThanMax(t *testing.T) {
	l := Layer{Name: "test", Priority: 50, MaxTokens: 100, MinTokens: 200}
	if err := l.Validate(); err == nil {
		t.Error("expected error for min > max")
	}
}

func TestLayer_Validate_NegativeMinTokens(t *testing.T) {
	l := Layer{Name: "test", Priority: 50, MaxTokens: 100, MinTokens: -1}
	if err := l.Validate(); err == nil {
		t.Error("expected error for negative min_tokens")
	}
}

func TestBlueprint_Validate_EmptyName(t *testing.T) {
	b := Blueprint{}
	if err := b.Validate(); err == nil {
		t.Error("expected error for empty blueprint name")
	}
}

func TestBlueprint_Validate_DuplicateLayers(t *testing.T) {
	b := Blueprint{
		Name: "test",
		Layers: []Layer{
			{Name: "a", Priority: 1, MaxTokens: 100},
			{Name: "a", Priority: 2, MaxTokens: 200},
		},
	}
	if err := b.Validate(); err == nil {
		t.Error("expected error for duplicate layer names")
	}
}

func TestBlueprint_Validate_InvalidLayer(t *testing.T) {
	b := Blueprint{
		Name: "test",
		Layers: []Layer{
			{Name: "bad", Priority: -1, MaxTokens: 100},
		},
	}
	if err := b.Validate(); err == nil {
		t.Error("expected error for invalid layer")
	}
}

func TestBlueprint_Validate_ValidAuditPolicy(t *testing.T) {
	b := Blueprint{
		Name:        "test",
		Layers:      []Layer{{Name: "a", Priority: 1, MaxTokens: 100}},
		AuditPolicy: &AuditPolicy{RetentionDays: 30},
	}
	if err := b.Validate(); err != nil {
		t.Errorf("expected valid, got %v", err)
	}
}

func TestBlueprint_Validate_InvalidAuditPolicy(t *testing.T) {
	b := Blueprint{
		Name:        "test",
		Layers:      []Layer{{Name: "a", Priority: 1, MaxTokens: 100}},
		AuditPolicy: &AuditPolicy{RetentionDays: -1},
	}
	if err := b.Validate(); err == nil {
		t.Error("expected error for invalid audit policy")
	}
}

func TestAuditPolicy_Validate(t *testing.T) {
	ap := AuditPolicy{RetentionDays: -1}
	if err := ap.Validate(); err == nil {
		t.Error("expected error for negative retention")
	}

	ap2 := AuditPolicy{RetentionDays: 0}
	if err := ap2.Validate(); err != nil {
		t.Errorf("expected valid, got %v", err)
	}
}

func TestContainsStr(t *testing.T) {
	if !ContainsStr([]string{"a", "b", "c"}, "b") {
		t.Error("expected ContainsStr to find 'b'")
	}
	if ContainsStr([]string{"a", "b"}, "c") {
		t.Error("expected ContainsStr to not find 'c'")
	}
	if ContainsStr(nil, "a") {
		t.Error("expected ContainsStr(nil) to return false")
	}
}

func TestAssembledContext_IsBlocked(t *testing.T) {
	a := &AssembledContext{Blocked: true}
	if !a.IsBlocked() {
		t.Error("expected IsBlocked to return true")
	}
	a.Blocked = false
	if a.IsBlocked() {
		t.Error("expected IsBlocked to return false")
	}
}

func TestGroundingResult_IsValid(t *testing.T) {
	g := &GroundingResult{Valid: true}
	if !g.IsValid() {
		t.Error("expected IsValid to return true")
	}
}

func TestGroundingResult_Anchors(t *testing.T) {
	g := &GroundingResult{AnchorsFound: []string{"a", "b"}}
	if len(g.Anchors()) != 2 {
		t.Errorf("expected 2 anchors, got %d", len(g.Anchors()))
	}
}

func TestGroundingResult_MissingAnchors(t *testing.T) {
	g := &GroundingResult{AnchorsMissing: []string{"x"}}
	if len(g.MissingAnchors()) != 1 {
		t.Errorf("expected 1 missing anchor, got %d", len(g.MissingAnchors()))
	}
}
