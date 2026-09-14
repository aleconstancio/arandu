package prompt

import (
	"os"
	"path/filepath"

	"github.com/urupedev/arandu/v2/engine/core/errors"
	"github.com/urupedev/arandu/v2/engine/core/prompt/promptcore"
	"gopkg.in/yaml.v3"
)

// Re-export Blueprint from promptcore.
type Blueprint = promptcore.Blueprint

// blueprintYAML is the serializable YAML structure for a Blueprint.
// Layers reference retrievers by name rather than by interface.
type blueprintYAML struct {
	Name        string                        `yaml:"name"`
	Preamble    promptcore.Preamble           `yaml:"preamble"`
	Layers      []layerYAML                   `yaml:"layers"`
	Renderer    string                        `yaml:"renderer"`
	Grounding   *promptcore.GroundingRule     `yaml:"grounding,omitempty"`
	Compliance  *promptcore.ComplianceProfile `yaml:"compliance,omitempty"`
	DataLineage *promptcore.DataLineageConfig `yaml:"data_lineage,omitempty"`
	AuditPolicy *promptcore.AuditPolicy       `yaml:"audit_policy,omitempty"`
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
		bp.Layers = append(bp.Layers, promptcore.Layer{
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
