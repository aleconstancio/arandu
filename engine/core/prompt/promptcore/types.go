// Package promptcore defines the shared types used by the prompt engine
// and its sub-packages. This package exists to break import cycles:
// sub-packages import promptcore for types, root prompt imports
// sub-packages for implementations.
package promptcore

import (
	"context"
	"fmt"
	"time"

	"github.com/aleconstancio/arandu/v2/engine/core/errors"
)

// ContextItem is the atomic unit of context — a raw fragment of information
// with token accounting and relevance scoring.
type ContextItem struct {
	ID         string            `json:"id" yaml:"id"`
	Content    string            `json:"content" yaml:"content"`
	Metadata   map[string]string `json:"metadata,omitempty" yaml:"metadata,omitempty"`
	Relevance  float64           `json:"relevance" yaml:"relevance"`
	TokenCount int               `json:"token_count" yaml:"token_count"`
	// Legal metadata
	SourceType    string    `json:"source_type,omitempty" yaml:"source_type,omitempty"`
	SourceVersion string    `json:"source_version,omitempty" yaml:"source_version,omitempty"`
	TribunalCode  string    `json:"tribunal_code,omitempty" yaml:"tribunal_code,omitempty"`
	PublishedAt   time.Time `json:"published_at,omitempty" yaml:"published_at,omitempty"`
	ExpiresAt     time.Time `json:"expires_at,omitempty" yaml:"expires_at,omitempty"`
}

// BudgetReport summarizes token consumption across the assembly pipeline.
type BudgetReport struct {
	Total     int `json:"total"`
	Used      int `json:"used"`
	Remaining int `json:"remaining"`
}

// GateStatus represents the outcome of a pre-flight compliance check.
type GateStatus string

const (
	GatePass   GateStatus = "pass"
	GateBlock  GateStatus = "block"
	GateModify GateStatus = "modify"
)

// GateResult is the outcome of a single gate check.
type GateResult struct {
	Status   GateStatus `json:"status"`
	GateName string     `json:"gate_name"`
	Reason   string     `json:"reason,omitempty"`
}

// GroundingResult is the validation report for post-flight output verification.
type GroundingResult struct {
	Valid           bool     `json:"valid"`
	AnchorsFound    []string `json:"anchors_found"`
	AnchorsVerified []string `json:"anchors_verified"`
	AnchorsMissing  []string `json:"anchors_missing"`
	Error           string   `json:"error,omitempty"`
	FabricatedCount int      `json:"fabricated_count,omitempty"`
	StaleCitations  []string `json:"stale_citations,omitempty"`
}

// AssembledContext is the final "grounding envelope" delivered to the LLM.
// Combines the rendered prompt with validation metadata.
type AssembledContext struct {
	Preamble       string                   `json:"preamble"`
	Prompt         string                   `json:"prompt"`
	TokenUsage     map[string]int           `json:"token_usage"`
	Truncated      []string                 `json:"truncated"`
	BudgetReport   BudgetReport             `json:"budget_report"`
	GateResults    []GateResult             `json:"gate_results"`
	Blocked        bool                     `json:"blocked"`
	AuditID        string                   `json:"audit_id"`
	AssembledAt    time.Time                `json:"assembled_at"`
	AllocatedItems map[string][]ContextItem `json:"allocated_items,omitempty"`
}

// ContextWindow is the immutable token budget envelope.
type ContextWindow struct {
	ModelLimit      int // Absolute token limit of the LLM (e.g., 128000)
	ResponseReserve int // Safety buffer for expected LLM response
	ExternalTokens  int // Tokens consumed by non-Maat parts of the prompt
	PreambleTokens  int // Measured tokens for the Preamble block
}

// AssemblyBudget returns the remaining space for context layers.
func (w ContextWindow) AssemblyBudget() int {
	budget := w.ModelLimit - w.ResponseReserve - w.ExternalTokens - w.PreambleTokens
	if budget < 0 {
		return 0
	}
	return budget
}

// WithPreamble returns a copy with the measured preamble tokens accounted for.
func (w ContextWindow) WithPreamble(tokens int) ContextWindow {
	w.PreambleTokens = tokens
	return w
}

// Preamble defines base system instructions and cognitive identity.
type Preamble struct {
	Role         string   `json:"role" yaml:"role"`
	Audience     string   `json:"audience" yaml:"audience"`
	Style        string   `json:"style" yaml:"style"`
	Instructions []string `json:"instructions" yaml:"instructions"`
	Constraints  []string `json:"constraints" yaml:"constraints"`
}

// GroundingRule defines post-flight validation rules for LLM output.
type GroundingRule struct {
	RequiredAnchors []string        `json:"required_anchors" yaml:"required_anchors"`
	AnchorFormat    string          `json:"anchor_format" yaml:"anchor_format"`
	MinAnchors      int             `json:"min_anchors" yaml:"min_anchors"`
	Strict          bool            `json:"strict" yaml:"strict"`
	MaxFabricated   int             `json:"max_fabricated,omitempty" yaml:"max_fabricated,omitempty"`
	FreshnessWindow time.Duration   `json:"freshness_window,omitempty" yaml:"freshness_window,omitempty"`
}

// Layer defines a named tier of context with budgeting and retrieval rules.
type Layer struct {
	Name        string    `json:"name" yaml:"name"`
	Priority    int       `json:"priority" yaml:"priority"`
	MaxTokens   int       `json:"max_tokens" yaml:"max_tokens"`
	MinTokens   int       `json:"min_tokens" yaml:"min_tokens"`
	Usage       string    `json:"usage" yaml:"usage"`
	IsKnowledge bool      `json:"is_knowledge" yaml:"is_knowledge"`
	Retriever   Retriever `json:"-" yaml:"-"` // Set programmatically, not serialized
}

// Validate checks that the layer configuration is internally consistent.
func (l Layer) Validate() error {
	if l.Priority < 0 || l.Priority > 100 {
		return errors.E("Validate", fmt.Sprintf("layer %q priority %d out of range [0, 100]", l.Name, l.Priority), nil)
	}
	if l.MaxTokens <= 0 {
		return errors.E("Validate", fmt.Sprintf("layer %q max_tokens must be > 0, got %d", l.Name, l.MaxTokens), nil)
	}
	if l.MinTokens < 0 {
		return errors.E("Validate", fmt.Sprintf("layer %q min_tokens must be >= 0, got %d", l.Name, l.MinTokens), nil)
	}
	if l.MinTokens > l.MaxTokens {
		return errors.E("Validate", fmt.Sprintf("layer %q min_tokens (%d) > max_tokens (%d)", l.Name, l.MinTokens, l.MaxTokens), nil)
	}
	return nil
}

// ComplianceProfile defines compliance requirements for a blueprint.
type ComplianceProfile struct {
	LGPDCompliant   bool   `json:"lgpd_compliant" yaml:"lgpd_compliant"`
	OABCompliant    bool   `json:"oab_compliant" yaml:"oab_compliant"`
	DataRetention   string `json:"data_retention" yaml:"data_retention"`
	ConsentRequired bool   `json:"consent_required" yaml:"consent_required"`
	DPOContact      string `json:"dpo_contact,omitempty" yaml:"dpo_contact,omitempty"`
}

// DataLineageConfig defines data lineage tracking preferences.
type DataLineageConfig struct {
	TrackRetrieval bool   `json:"track_retrieval" yaml:"track_retrieval"`
	TrackBudgeting bool   `json:"track_budgeting" yaml:"track_budgeting"`
	TrackGating    bool   `json:"track_gating" yaml:"track_gating"`
	TrackRendering bool   `json:"track_rendering" yaml:"track_rendering"`
	ExportFormat   string `json:"export_format" yaml:"export_format"`
}

// AuditPolicy defines audit logging preferences.
type AuditPolicy struct {
	LogAllAssemblies bool     `json:"log_all_assemblies" yaml:"log_all_assemblies"`
	LogGateResults   bool     `json:"log_gate_results" yaml:"log_gate_results"`
	LogGrounding     bool     `json:"log_grounding" yaml:"log_grounding"`
	RetentionDays    int      `json:"retention_days" yaml:"retention_days"`
	ExportTo         []string `json:"export_to,omitempty" yaml:"export_to,omitempty"`
}

// Validate checks that the audit policy is internally consistent.
func (ap AuditPolicy) Validate() error {
	if ap.RetentionDays < 0 {
		return errors.E("Validate", fmt.Sprintf("audit_policy retention_days must be >= 0, got %d", ap.RetentionDays), nil)
	}
	return nil
}

// Blueprint is the declarative "DNA" of a context strategy.
// It defines layers, gates, grounding, and rendering preferences.
type Blueprint struct {
	Name         string             `json:"name" yaml:"name"`
	Preamble     Preamble           `json:"preamble" yaml:"preamble"`
	Layers       []Layer            `json:"layers" yaml:"layers"`
	Gates        []Gate             `json:"-" yaml:"-"` // Set programmatically
	Grounding    *GroundingRule     `json:"grounding,omitempty" yaml:"grounding,omitempty"`
	RendererName string             `json:"renderer" yaml:"renderer"`
	PartitionKey string             `json:"partition_key,omitempty" yaml:"partition_key,omitempty"`
	Compliance   *ComplianceProfile `json:"compliance,omitempty" yaml:"compliance,omitempty"`
	DataLineage  *DataLineageConfig `json:"data_lineage,omitempty" yaml:"data_lineage,omitempty"`
	AuditPolicy  *AuditPolicy       `json:"audit_policy,omitempty" yaml:"audit_policy,omitempty"`
}

// Validate checks that all layers and the blueprint itself are valid.
func (b Blueprint) Validate() error {
	if b.Name == "" {
		return fmt.Errorf("prompt: blueprint name must not be empty")
	}
	seen := make(map[string]bool, len(b.Layers))
	for i, layer := range b.Layers {
		if err := layer.Validate(); err != nil {
			return fmt.Errorf("prompt: blueprint %q layer[%d]: %w", b.Name, i, err)
		}
		if seen[layer.Name] {
			return fmt.Errorf("prompt: blueprint %q has duplicate layer name %q", b.Name, layer.Name)
		}
		seen[layer.Name] = true
	}
	if b.AuditPolicy != nil {
		if err := b.AuditPolicy.Validate(); err != nil {
			return fmt.Errorf("prompt: blueprint %q: %w", b.Name, err)
		}
	}
	return nil
}

// Retriever is the interface for all context retrieval backends.
type Retriever interface {
	Retrieve(ctx context.Context, params map[string]string, budgetHint int) ([]ContextItem, error)
}

// Gate is the interface for pre-flight compliance checks.
type Gate interface {
	Name() string
	Check(ctx context.Context, items map[string][]ContextItem) (GateResult, error)
}

// Renderer produces the final string output from allocated items.
type Renderer interface {
	RenderPreamble(preamble Preamble, groundingInstructions string) string
	RenderContext(items map[string][]ContextItem, layers []Layer, tokenUsage map[string]int, truncated []string, report *BudgetReport) string
}

// IsBlocked returns true if the context assembly was blocked by a gate.
func (a *AssembledContext) IsBlocked() bool { return a.Blocked }

// IsValid returns true if the grounding validation passed.
func (g *GroundingResult) IsValid() bool { return g.Valid }

// Anchors returns the anchors that were found in the output.
func (g *GroundingResult) Anchors() []string { return g.AnchorsFound }

// MissingAnchors returns the anchors that were required but not found.
func (g *GroundingResult) MissingAnchors() []string { return g.AnchorsMissing }

// ContainsStr checks if a string slice contains a value.
func ContainsStr(s []string, val string) bool {
	for _, v := range s {
		if v == val {
			return true
		}
	}
	return false
}
