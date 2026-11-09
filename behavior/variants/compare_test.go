package variants_test

import (
	"context"
	"maps"
	"testing"

	"github.com/urupedev/arandu/v2/behavior/variants"
)

func TestCompareStructuredDifferences(t *testing.T) {
	store, _ := newTestStore(t)
	ctx := context.Background()

	first := variantRequest("openai", "run-1", "model-a")
	first.Provider = "provider-a"
	first.Prompt = variants.PromptRef{PackID: "pack", PromptID: "prompt", Version: "1.0.0"}
	second := variantRequest("anthropic", "run-2", "model-b")
	second.Provider = "provider-b"
	second.Prompt = variants.PromptRef{PackID: "pack", PromptID: "prompt", Version: "1.1.0"}
	third := variantRequest("baseline-again", "run-3", "model-a")
	third.Provider = "provider-a"
	third.Prompt = first.Prompt

	group, list := mustCreateGroup(t, store, []variants.VariantRequest{first, second, third})
	for i := range list {
		if _, err := store.StartVariant(ctx, scope(), list[i].ID); err != nil {
			t.Fatalf("start variant %d: %v", i, err)
		}
	}
	mustComplete(t, store, list[0].ID, variants.VariantOutcome{
		Status:    variants.StatusSucceeded,
		CostCents: 10,
		Outputs:   map[string]string{"main.go": "rev-a"},
	})
	mustComplete(t, store, list[1].ID, variants.VariantOutcome{
		Status:    variants.StatusSucceeded,
		CostCents: 25,
		Outputs:   map[string]string{"main.go": "rev-b"},
	})
	mustComplete(t, store, list[2].ID, variants.VariantOutcome{
		Status:    variants.StatusFailed,
		CostCents: 10,
		Outputs:   map[string]string{"main.go": "rev-c"},
		Error:     "validator rejected output",
	})

	comparison, err := store.Compare(ctx, scope(), group.ID)
	if err != nil {
		t.Fatalf("compare: %v", err)
	}
	if comparison.GroupID != group.ID || comparison.TenantID != tenantID || comparison.WorkspaceID != workspaceID {
		t.Fatalf("comparison scope = %+v", comparison)
	}
	if comparison.BaselineVariantID != list[0].ID {
		t.Fatalf("baseline = %q, want %q", comparison.BaselineVariantID, list[0].ID)
	}
	if len(comparison.Variants) != 3 {
		t.Fatalf("snapshots = %d, want 3", len(comparison.Variants))
	}
	if comparison.Variants[0].ID != list[0].ID || comparison.Variants[0].CostCents != 10 {
		t.Fatalf("baseline snapshot = %+v", comparison.Variants[0])
	}
	if comparison.Variants[2].Error != "validator rejected output" {
		t.Fatalf("failed snapshot error = %q", comparison.Variants[2].Error)
	}

	if len(comparison.StatusDifferences) != 1 {
		t.Fatalf("status differences = %d, want 1: %+v", len(comparison.StatusDifferences), comparison.StatusDifferences)
	}
	statusDiff := comparison.StatusDifferences[0]
	if statusDiff.VariantID != list[2].ID ||
		statusDiff.Status != variants.StatusFailed ||
		statusDiff.BaselineStatus != variants.StatusSucceeded {
		t.Fatalf("status difference = %+v", statusDiff)
	}

	if len(comparison.ModelDifferences) != 1 {
		t.Fatalf("model differences = %d, want 1: %+v", len(comparison.ModelDifferences), comparison.ModelDifferences)
	}
	modelDiff := comparison.ModelDifferences[0]
	if modelDiff.VariantID != list[1].ID ||
		modelDiff.Provider != "provider-b" || modelDiff.Model != "model-b" ||
		modelDiff.BaselineProvider != "provider-a" || modelDiff.BaselineModel != "model-a" {
		t.Fatalf("model difference = %+v", modelDiff)
	}

	if len(comparison.PromptDifferences) != 1 {
		t.Fatalf("prompt differences = %d, want 1: %+v", len(comparison.PromptDifferences), comparison.PromptDifferences)
	}
	if comparison.PromptDifferences[0].VariantID != list[1].ID ||
		comparison.PromptDifferences[0].Prompt.Version != "1.1.0" ||
		comparison.PromptDifferences[0].BaselinePrompt.Version != "1.0.0" {
		t.Fatalf("prompt difference = %+v", comparison.PromptDifferences[0])
	}

	if len(comparison.CostDifferences) != 1 {
		t.Fatalf("cost differences = %d, want 1: %+v", len(comparison.CostDifferences), comparison.CostDifferences)
	}
	if comparison.CostDifferences[0].VariantID != list[1].ID ||
		comparison.CostDifferences[0].CostCents != 25 ||
		comparison.CostDifferences[0].BaselineCostCents != 10 {
		t.Fatalf("cost difference = %+v", comparison.CostDifferences[0])
	}

	if len(comparison.OutputDifferences) != 2 {
		t.Fatalf("output differences = %d, want 2: %+v", len(comparison.OutputDifferences), comparison.OutputDifferences)
	}
	if comparison.OutputDifferences[0].VariantID != list[1].ID ||
		comparison.OutputDifferences[0].Outputs["main.go"] != "rev-b" ||
		comparison.OutputDifferences[0].BaselineOutputs["main.go"] != "rev-a" {
		t.Fatalf("first output difference = %+v", comparison.OutputDifferences[0])
	}
	if comparison.OutputDifferences[1].VariantID != list[2].ID {
		t.Fatalf("second output difference = %+v", comparison.OutputDifferences[1])
	}

	current, err := store.ListVariants(ctx, scope(), group.ID)
	if err != nil {
		t.Fatalf("list current variants: %v", err)
	}
	direct := variants.Compare(group.ID, current)
	if direct.BaselineVariantID != comparison.BaselineVariantID ||
		len(direct.StatusDifferences) != len(comparison.StatusDifferences) ||
		len(direct.ModelDifferences) != len(comparison.ModelDifferences) ||
		len(direct.PromptDifferences) != len(comparison.PromptDifferences) ||
		len(direct.CostDifferences) != len(comparison.CostDifferences) ||
		len(direct.OutputDifferences) != len(comparison.OutputDifferences) {
		t.Fatalf("direct compare differs from store compare: %+v vs %+v", direct, comparison)
	}

	// Comparison must not rewrite variant outputs and returns copies.
	stored, err := store.GetVariant(ctx, scope(), list[0].ID)
	if err != nil {
		t.Fatalf("get variant: %v", err)
	}
	if !maps.Equal(stored.Outputs, map[string]string{"main.go": "rev-a"}) {
		t.Fatalf("compare changed variant outputs: %+v", stored.Outputs)
	}
	comparison.OutputDifferences[0].Outputs["main.go"] = "mutated"
	stored, err = store.GetVariant(ctx, scope(), list[1].ID)
	if err != nil {
		t.Fatalf("get second variant: %v", err)
	}
	if stored.Outputs["main.go"] != "rev-b" {
		t.Fatalf("comparison shares output map with store: %+v", stored.Outputs)
	}
}

func TestCompareIdenticalVariants(t *testing.T) {
	store, _ := newTestStore(t)
	ctx := context.Background()

	group, list := mustCreateGroup(t, store, []variants.VariantRequest{
		variantRequest("one", "run-1", "model-a"),
		variantRequest("two", "run-2", "model-a"),
	})
	for i := range list {
		mustComplete(t, store, list[i].ID, variants.VariantOutcome{
			Status:    variants.StatusSucceeded,
			CostCents: 5,
			Outputs:   map[string]string{"main.go": "rev-a"},
		})
	}

	comparison, err := store.Compare(ctx, scope(), group.ID)
	if err != nil {
		t.Fatalf("compare: %v", err)
	}
	if len(comparison.StatusDifferences) != 0 ||
		len(comparison.ModelDifferences) != 0 ||
		len(comparison.PromptDifferences) != 0 ||
		len(comparison.CostDifferences) != 0 ||
		len(comparison.OutputDifferences) != 0 {
		t.Fatalf("identical variants produced differences: %+v", comparison)
	}

	empty := variants.Compare("missing", nil)
	if empty.GroupID != "missing" || len(empty.Variants) != 0 || empty.BaselineVariantID != "" {
		t.Fatalf("empty compare = %+v", empty)
	}
}
