package variants

import "maps"

// Comparison is a descriptive, baseline-relative view of a variant group.
//
// The first variant in group order is the baseline. Each difference list
// contains one entry for every later variant whose value differs from the
// baseline. The comparison never selects a winner, scores variants, or merges
// outputs.
type Comparison struct {
	GroupID           string             `json:"group_id"`
	TenantID          string             `json:"tenant_id"`
	WorkspaceID       string             `json:"workspace_id,omitempty"`
	BaselineVariantID string             `json:"baseline_variant_id,omitempty"`
	Variants          []VariantSnapshot  `json:"variants"`
	StatusDifferences []StatusDifference `json:"status_differences,omitempty"`
	ModelDifferences  []ModelDifference  `json:"model_differences,omitempty"`
	PromptDifferences []PromptDifference `json:"prompt_differences,omitempty"`
	CostDifferences   []CostDifference   `json:"cost_differences,omitempty"`
	OutputDifferences []OutputDifference `json:"output_differences,omitempty"`
}

// VariantSnapshot is the comparable projection of one variant.
type VariantSnapshot struct {
	ID        string            `json:"id"`
	RunID     string            `json:"run_id"`
	Label     string            `json:"label"`
	Status    Status            `json:"status"`
	Provider  string            `json:"provider,omitempty"`
	Model     string            `json:"model"`
	Prompt    PromptRef         `json:"prompt"`
	CostCents int64             `json:"cost_cents"`
	Outputs   map[string]string `json:"outputs,omitempty"`
	Error     string            `json:"error,omitempty"`
}

// StatusDifference reports a variant whose lifecycle status differs from the
// baseline's.
type StatusDifference struct {
	VariantID      string `json:"variant_id"`
	Status         Status `json:"status"`
	BaselineStatus Status `json:"baseline_status"`
}

// ModelDifference reports a variant whose provider or model differs from the
// baseline's.
type ModelDifference struct {
	VariantID        string `json:"variant_id"`
	Provider         string `json:"provider,omitempty"`
	Model            string `json:"model"`
	BaselineProvider string `json:"baseline_provider,omitempty"`
	BaselineModel    string `json:"baseline_model"`
}

// PromptDifference reports a variant whose prompt reference differs from the
// baseline's.
type PromptDifference struct {
	VariantID      string    `json:"variant_id"`
	Prompt         PromptRef `json:"prompt"`
	BaselinePrompt PromptRef `json:"baseline_prompt"`
}

// CostDifference reports a variant whose reported cost differs from the
// baseline's.
type CostDifference struct {
	VariantID         string `json:"variant_id"`
	CostCents         int64  `json:"cost_cents"`
	BaselineCostCents int64  `json:"baseline_cost_cents"`
}

// OutputDifference reports a variant whose output references differ from the
// baseline's. The maps contain artifact references only.
type OutputDifference struct {
	VariantID       string            `json:"variant_id"`
	Outputs         map[string]string `json:"outputs,omitempty"`
	BaselineOutputs map[string]string `json:"baseline_outputs,omitempty"`
}

// Compare builds a baseline-relative comparison. Variants are evaluated in the
// supplied order; the first element is the baseline. With fewer than two
// variants the result has no differences.
func Compare(groupID string, variants []Variant) *Comparison {
	comparison := &Comparison{
		GroupID:  groupID,
		Variants: make([]VariantSnapshot, 0, len(variants)),
	}
	if len(variants) == 0 {
		return comparison
	}

	baseline := &variants[0]
	comparison.BaselineVariantID = baseline.ID
	for i := range variants {
		variant := &variants[i]
		comparison.Variants = append(comparison.Variants, VariantSnapshot{
			ID:        variant.ID,
			RunID:     variant.RunID,
			Label:     variant.Label,
			Status:    variant.Status,
			Provider:  variant.Provider,
			Model:     variant.Model,
			Prompt:    variant.Prompt,
			CostCents: variant.CostCents,
			Outputs:   cloneOutputs(variant.Outputs),
			Error:     variant.Error,
		})
		if i == 0 {
			continue
		}

		if variant.Status != baseline.Status {
			comparison.StatusDifferences = append(comparison.StatusDifferences, StatusDifference{
				VariantID:      variant.ID,
				Status:         variant.Status,
				BaselineStatus: baseline.Status,
			})
		}
		if variant.Provider != baseline.Provider || variant.Model != baseline.Model {
			comparison.ModelDifferences = append(comparison.ModelDifferences, ModelDifference{
				VariantID:        variant.ID,
				Provider:         variant.Provider,
				Model:            variant.Model,
				BaselineProvider: baseline.Provider,
				BaselineModel:    baseline.Model,
			})
		}
		if variant.Prompt != baseline.Prompt {
			comparison.PromptDifferences = append(comparison.PromptDifferences, PromptDifference{
				VariantID:      variant.ID,
				Prompt:         variant.Prompt,
				BaselinePrompt: baseline.Prompt,
			})
		}
		if variant.CostCents != baseline.CostCents {
			comparison.CostDifferences = append(comparison.CostDifferences, CostDifference{
				VariantID:         variant.ID,
				CostCents:         variant.CostCents,
				BaselineCostCents: baseline.CostCents,
			})
		}
		if !maps.Equal(variant.Outputs, baseline.Outputs) {
			comparison.OutputDifferences = append(comparison.OutputDifferences, OutputDifference{
				VariantID:       variant.ID,
				Outputs:         cloneOutputs(variant.Outputs),
				BaselineOutputs: cloneOutputs(baseline.Outputs),
			})
		}
	}
	return comparison
}
