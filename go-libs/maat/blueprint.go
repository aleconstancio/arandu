package maat

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/aleconstancio/thoth/go-libs/util/errors"
	"gopkg.in/yaml.v3"
)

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
		return fmt.Errorf("maat: blueprint name must not be empty")
	}
	seen := make(map[string]bool, len(b.Layers))
	for i, layer := range b.Layers {
		if err := layer.Validate(); err != nil {
			return fmt.Errorf("maat: blueprint %q layer[%d]: %w", b.Name, i, err)
		}
		if seen[layer.Name] {
			return fmt.Errorf("maat: blueprint %q has duplicate layer name %q", b.Name, layer.Name)
		}
		seen[layer.Name] = true
	}
	if b.AuditPolicy != nil {
		if err := b.AuditPolicy.Validate(); err != nil {
			return fmt.Errorf("maat: blueprint %q: %w", b.Name, err)
		}
	}
	return nil
}

// blueprintYAML is the serializable YAML structure for a Blueprint.
// Layers reference retrievers by name rather than by interface.
type blueprintYAML struct {
	Name        string              `yaml:"name"`
	Preamble    Preamble            `yaml:"preamble"`
	Layers      []layerYAML         `yaml:"layers"`
	Renderer    string              `yaml:"renderer"`
	Grounding   *GroundingRule      `yaml:"grounding,omitempty"`
	Compliance  *ComplianceProfile  `yaml:"compliance,omitempty"`
	DataLineage *DataLineageConfig  `yaml:"data_lineage,omitempty"`
	AuditPolicy *AuditPolicy        `yaml:"audit_policy,omitempty"`
}

type layerYAML struct {
	Name        string `yaml:"name"`
	Priority    int    `yaml:"priority"`
	MaxTokens   int    `yaml:"max_tokens"`
	MinTokens   int    `yaml:"min_tokens"`
	Usage       string `yaml:"usage"`
	IsKnowledge bool   `yaml:"is_knowledge"`
	// Query and table are resolved at assembly time by a retriever factory.
	Query       string `yaml:"query"`
	SourceTable string `yaml:"source_table"`
}

// BlueprintFromYAML loads a Blueprint skeleton from a YAML file.
// Retrievers must be attached programmatically after loading.
func BlueprintFromYAML(path string) (*Blueprint, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, errors.E("BlueprintFromYAML", "resolve path", err)
	}

	data, err := os.ReadFile(absPath)
	if err != nil {
		return nil, errors.E("BlueprintFromYAML", "read blueprint", err)
	}

	var raw blueprintYAML
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, errors.E("BlueprintFromYAML", "parse YAML", err)
	}

	bp := &Blueprint{
		Name:         raw.Name,
		Preamble:     raw.Preamble,
		RendererName: raw.Renderer,
		Grounding:    raw.Grounding,
		Compliance:   raw.Compliance,
		DataLineage:  raw.DataLineage,
		AuditPolicy:  raw.AuditPolicy,
	}

	for _, ly := range raw.Layers {
		bp.Layers = append(bp.Layers, Layer{
			Name:        ly.Name,
			Priority:    ly.Priority,
			MaxTokens:   ly.MaxTokens,
			MinTokens:   ly.MinTokens,
			Usage:       ly.Usage,
			IsKnowledge: ly.IsKnowledge,
			// Retriever is nil — must be set by the caller.
		})
	}

	if err := bp.Validate(); err != nil {
		return nil, err
	}

	return bp, nil
}
