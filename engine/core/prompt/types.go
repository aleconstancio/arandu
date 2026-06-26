// Package prompt is a context engineering engine for assembling budgeted,
// grounded LLM prompts from relational data.
package prompt

import (
	"context"
	"time"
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

// --- Core Interfaces ---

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

// TokenCounter counts tokens in a string for a given model.
type TokenCounter interface {
	Count(text string) int
}

// Compile-time interface compliance checks.
var (
	_ Retriever     = (*StaticRetriever)(nil)
	_ Retriever     = (*PostgresRetriever)(nil)
	_ Retriever     = (*HibridoSearchRetriever)(nil)
	_ Retriever     = (*MemoryRetriever)(nil)
	_ Gate          = (*RegexGate)(nil)
	_ OutputGate    = (*OutputGateFunc)(nil)
	_ Renderer      = (*XMLRenderer)(nil)
	_ TokenCounter  = (*SimpleTokenCounter)(nil)
	_ TokenCounter  = (*TiktokenCounter)(nil)
)

// IsBlocked returns true if the context assembly was blocked by a gate.
func (a *AssembledContext) IsBlocked() bool { return a.Blocked }

// IsValid returns true if the grounding validation passed.
func (g *GroundingResult) IsValid() bool { return g.Valid }

// Anchors returns the anchors that were found in the output.
func (g *GroundingResult) Anchors() []string { return g.AnchorsFound }

// MissingAnchors returns the anchors that were required but not found.
func (g *GroundingResult) MissingAnchors() []string { return g.AnchorsMissing }
