package prompt

import (
	"testing"
)

func TestPreFlightValidatorNilContext(t *testing.T) {
	v := NewPreFlightValidator(PreFlightConfig{})
	err := v.Validate(nil, Blueprint{Name: "test"})
	if err == nil {
		t.Fatal("expected error for nil context")
	}
}

func TestPreFlightValidatorBlockedContext(t *testing.T) {
	v := NewPreFlightValidator(PreFlightConfig{})
	err := v.Validate(&AssembledContext{Blocked: true}, Blueprint{Name: "test"})
	if err != ErrPreFlightSecurityBlocked {
		t.Errorf("expected ErrPreFlightSecurityBlocked, got %v", err)
	}
}

func TestPreFlightValidatorRequiredLayerMissing(t *testing.T) {
	v := NewPreFlightValidator(PreFlightConfig{
		RequiredLayers: []string{"legal_doctrine"},
	})

	ctx := &AssembledContext{
		TokenUsage: map[string]int{
			"other_layer": 100,
		},
		BudgetReport: BudgetReport{Total: 1000, Used: 100, Remaining: 900},
	}

	bp := Blueprint{
		Name: "test",
		Layers: []Layer{
			{Name: "legal_doctrine", Priority: 100, MaxTokens: 5000},
		},
	}

	err := v.Validate(ctx, bp)
	if err != ErrPreFlightMissingTrigger {
		t.Errorf("expected ErrPreFlightMissingTrigger, got %v", err)
	}
}

func TestPreFlightValidatorRequiredLayerZeroTokens(t *testing.T) {
	v := NewPreFlightValidator(PreFlightConfig{
		RequiredLayers: []string{"docs"},
	})

	ctx := &AssembledContext{
		TokenUsage: map[string]int{
			"docs": 0,
		},
		BudgetReport: BudgetReport{Total: 1000, Used: 0, Remaining: 1000},
	}

	bp := Blueprint{
		Name: "test",
		Layers: []Layer{
			{Name: "docs", Priority: 100, MaxTokens: 5000},
		},
	}

	err := v.Validate(ctx, bp)
	if err != ErrPreFlightMissingTrigger {
		t.Errorf("expected ErrPreFlightMissingTrigger for zero tokens, got %v", err)
	}
}

func TestPreFlightValidatorRequiredLayerTruncated(t *testing.T) {
	v := NewPreFlightValidator(PreFlightConfig{
		RequiredLayers: []string{"docs"},
	})

	ctx := &AssembledContext{
		TokenUsage: map[string]int{
			"docs": 500,
		},
		Truncated:    []string{"docs"},
		BudgetReport: BudgetReport{Total: 1000, Used: 500, Remaining: 500},
	}

	bp := Blueprint{
		Name: "test",
		Layers: []Layer{
			{Name: "docs", Priority: 100, MaxTokens: 5000},
		},
	}

	err := v.Validate(ctx, bp)
	if err != ErrPreFlightMissingTrigger {
		t.Errorf("expected ErrPreFlightMissingTrigger for truncated layer, got %v", err)
	}
}

func TestPreFlightValidatorNegativeBudget(t *testing.T) {
	v := NewPreFlightValidator(PreFlightConfig{})

	ctx := &AssembledContext{
		BudgetReport: BudgetReport{Total: 1000, Used: 1500, Remaining: -500},
	}

	err := v.Validate(ctx, Blueprint{Name: "test"})
	if err != ErrPreFlightBudgetAdequacy {
		t.Errorf("expected ErrPreFlightBudgetAdequacy, got %v", err)
	}
}

func TestPreFlightValidatorHappyPath(t *testing.T) {
	v := NewPreFlightValidator(PreFlightConfig{
		RequiredLayers: []string{"docs"},
	})

	ctx := &AssembledContext{
		Blocked: false,
		TokenUsage: map[string]int{
			"docs": 500,
		},
		BudgetReport: BudgetReport{Total: 1000, Used: 500, Remaining: 500},
	}

	bp := Blueprint{
		Name: "test",
		Layers: []Layer{
			{Name: "docs", Priority: 100, MaxTokens: 5000},
		},
	}

	err := v.Validate(ctx, bp)
	if err != nil {
		t.Errorf("expected no error for valid context, got %v", err)
	}
}

func TestPreFlightValidatorHappyPathNoRequiredLayers(t *testing.T) {
	v := NewPreFlightValidator(PreFlightConfig{})

	ctx := &AssembledContext{
		Blocked:      false,
		BudgetReport: BudgetReport{Total: 1000, Used: 200, Remaining: 800},
	}

	err := v.Validate(ctx, Blueprint{Name: "test"})
	if err != nil {
		t.Errorf("expected no error with no required layers, got %v", err)
	}
}
