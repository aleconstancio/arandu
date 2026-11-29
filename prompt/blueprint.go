package prompt

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"
)

// Preamble configures the system instruction header of a Blueprint.
type Preamble struct {
	Role         string   `json:"role" yaml:"role"`
	Audience     string   `json:"audience" yaml:"audience"`
	Style        string   `json:"style" yaml:"style"`
	Instructions []string `json:"instructions" yaml:"instructions"`
	Constraints  []string `json:"constraints" yaml:"constraints"`
}

// GroundingRule defines post-flight citation/anchor validation rules.
type GroundingRule struct {
	RequiredAnchors []string      `json:"required_anchors" yaml:"required_anchors"`
	AnchorFormat    string        `json:"anchor_format" yaml:"anchor_format"`
	MinAnchors      int           `json:"min_anchors" yaml:"min_anchors"`
	Strict          bool          `json:"strict" yaml:"strict"`
	MaxFabricated   int           `json:"max_fabricated,omitempty" yaml:"max_fabricated,omitempty"`
	FreshnessWindow time.Duration `json:"freshness_window,omitempty" yaml:"freshness_window,omitempty"`
}

// LayerConfig describes a prompt layer in a declarative Blueprint.
type LayerConfig struct {
	Name        string `yaml:"name" json:"name"`
	Priority    int    `yaml:"priority" json:"priority"`
	MaxTokens   int    `yaml:"max_tokens" json:"max_tokens"`
	MinTokens   int    `yaml:"min_tokens" json:"min_tokens"`
	Usage       string `yaml:"usage" json:"usage"`
	IsKnowledge bool   `yaml:"is_knowledge" json:"is_knowledge"`
	Query       string `yaml:"query" json:"query"`
	SourceTable string `yaml:"source_table" json:"source_table"`
}

// Blueprint defines a declarative context-assembly specification.
type Blueprint struct {
	Name      string         `yaml:"name" json:"name"`
	Preamble  Preamble       `yaml:"preamble" json:"preamble"`
	Layers    []LayerConfig  `yaml:"layers" json:"layers"`
	Renderer  string         `yaml:"renderer" json:"renderer"`
	Grounding *GroundingRule `yaml:"grounding,omitempty" json:"grounding,omitempty"`
}

// BlueprintFromYAML loads a Blueprint skeleton from a YAML file.
func BlueprintFromYAML(path string) (*Blueprint, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("prompt: resolve blueprint path: %w", err)
	}
	data, err := os.ReadFile(absPath)
	if err != nil {
		return nil, fmt.Errorf("prompt: read blueprint: %w", err)
	}
	var bp Blueprint
	if err := yaml.Unmarshal(data, &bp); err != nil {
		return nil, fmt.Errorf("prompt: parse blueprint: %w", err)
	}
	return &bp, nil
}
