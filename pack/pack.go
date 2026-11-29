package pack

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/aleconstancio/arandu/prompt"
)

// Manifest is the top-level descriptor of a Domain Pack. A single pack.yaml
// file is the entry point; it points to tool/blueprint/prompt/eval files
// and optional Compliance-as-Code Policy rules.
type Manifest struct {
	ID          string      `yaml:"id" json:"id"`
	Version     string      `yaml:"version" json:"version"`
	Domain      string      `yaml:"domain" json:"domain"`
	Description string      `yaml:"description" json:"description"`
	Maintainer  string      `yaml:"maintainer" json:"maintainer"`
	Policy      *PolicySpec `yaml:"policy,omitempty" json:"policy,omitempty"`
	Tools       []FileRef   `yaml:"tools,omitempty" json:"tools,omitempty"`
	Blueprints  []FileRef   `yaml:"blueprints,omitempty" json:"blueprints,omitempty"`
	Prompts     []FileRef   `yaml:"prompts,omitempty" json:"prompts,omitempty"`
	Evals       []FileRef   `yaml:"evals,omitempty" json:"evals,omitempty"`
}

// FileRef points to a file inside the pack directory.
type FileRef struct {
	File    string `yaml:"file" json:"file"`
	Default bool   `yaml:"default,omitempty" json:"default,omitempty"`
}

// Tool is the declarative spec for a tool the agent can call.
type Tool struct {
	Name        string         `yaml:"name" json:"name"`
	Description string         `yaml:"description" json:"description"`
	Type        string         `yaml:"type" json:"type"`
	BuiltIn     *BuiltInSpec   `yaml:"builtin,omitempty" json:"builtin,omitempty"`
	MCP         *MCPSpec       `yaml:"mcp,omitempty" json:"mcp,omitempty"`
	Params      map[string]any `yaml:"params,omitempty" json:"params,omitempty"`
}

// BuiltInSpec names a built-in handler registered in the consumer binary.
type BuiltInSpec struct {
	Handler string `yaml:"handler" json:"handler"`
}

// MCPSpec names an MCP server config to invoke.
type MCPSpec struct {
	Server string         `yaml:"server" json:"server"`
	Method string         `yaml:"method" json:"method"`
	Params map[string]any `yaml:"params,omitempty" json:"params,omitempty"`
}

// Prompt is a named markdown file shipped with the pack.
type Prompt struct {
	Name    string
	Path    string
	Content string
}

// Eval is a named fixture file (JSONL) shipped with the pack.
type Eval struct {
	Name     string
	Path     string
	Fixtures []Fixture
}

// Fixture is one row of a pack eval JSONL.
type Fixture struct {
	Input  string         `json:"input"`
	Expect map[string]any `json:"expect"`
}

// Pack is the in-memory representation of a fully loaded compliance pack.
type Pack struct {
	Root       string
	Manifest   Manifest
	Tools      []Tool
	Blueprints []*prompt.Blueprint
	Prompts    []Prompt
	Evals      []Eval
}

// DefaultBlueprint returns the blueprint marked default, or nil.
func (p *Pack) DefaultBlueprint() *prompt.Blueprint {
	for i, ref := range p.Manifest.Blueprints {
		if ref.Default && i < len(p.Blueprints) && p.Blueprints[i] != nil && p.Blueprints[i].Name != "" {
			return p.Blueprints[i]
		}
	}
	return nil
}

// LoadFromDir reads a pack from a directory containing pack.yaml.
func LoadFromDir(_ context.Context, root string) (*Pack, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("LoadFromDir: resolve %s: %w", root, err)
	}
	manifestPath := filepath.Join(abs, "pack.yaml")
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return nil, fmt.Errorf("LoadFromDir: read %s: %w", manifestPath, err)
	}
	var m Manifest
	if err := yaml.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("LoadFromDir: parse %s: %w", manifestPath, err)
	}
	if err := validateManifest(&m); err != nil {
		return nil, err
	}

	p := &Pack{
		Root:     abs,
		Manifest: m,
	}

	for i, ref := range m.Tools {
		toolPath, err := safePath(abs, ref.File)
		if err != nil {
			return nil, fmt.Errorf("LoadFromDir: tool[%d]: %w", i, err)
		}
		t, err := loadTool(toolPath)
		if err != nil {
			return nil, fmt.Errorf("LoadFromDir: %s: tool[%d]: %w", toolPath, i, err)
		}
		p.Tools = append(p.Tools, t)
	}

	for i, ref := range m.Blueprints {
		bpPath, err := safePath(abs, ref.File)
		if err != nil {
			return nil, fmt.Errorf("LoadFromDir: blueprint[%d]: %w", i, err)
		}
		bp, err := prompt.BlueprintFromYAML(bpPath)
		if err != nil {
			return nil, fmt.Errorf("LoadFromDir: %s: blueprint[%d]: %w", bpPath, i, err)
		}
		p.Blueprints = append(p.Blueprints, bp)
	}

	for i, ref := range m.Prompts {
		promptPath, err := safePath(abs, ref.File)
		if err != nil {
			return nil, fmt.Errorf("LoadFromDir: prompt[%d]: %w", i, err)
		}
		content, err := os.ReadFile(promptPath)
		if err != nil {
			return nil, fmt.Errorf("LoadFromDir: %s: read prompt: %w", promptPath, err)
		}
		p.Prompts = append(p.Prompts, Prompt{
			Name:    filepath.Base(promptPath),
			Path:    promptPath,
			Content: string(content),
		})
	}

	for i, ref := range m.Evals {
		evalPath, err := safePath(abs, ref.File)
		if err != nil {
			return nil, fmt.Errorf("LoadFromDir: eval[%d]: %w", i, err)
		}
		e, err := loadEval(evalPath)
		if err != nil {
			return nil, fmt.Errorf("LoadFromDir: %s: eval[%d]: %w", evalPath, i, err)
		}
		p.Evals = append(p.Evals, e)
	}

	if err := p.Validate(); err != nil {
		return nil, err
	}

	return p, nil
}

func validateManifest(m *Manifest) error {
	if m.ID == "" {
		return fmt.Errorf("validateManifest: id is required")
	}
	if m.Version == "" {
		return fmt.Errorf("validateManifest: version is required")
	}
	if m.Domain == "" {
		return fmt.Errorf("validateManifest: domain is required")
	}
	if m.Maintainer == "" {
		return fmt.Errorf("validateManifest: maintainer is required")
	}
	return nil
}

func safePath(root, rel string) (string, error) {
	if filepath.IsAbs(rel) {
		return "", fmt.Errorf("safePath: path %q must be relative", rel)
	}
	joined := filepath.Join(root, rel)
	clean := filepath.Clean(joined)
	if clean != root && !strings.HasPrefix(clean, root+string(filepath.Separator)) {
		return "", fmt.Errorf("safePath: path %q escapes pack root", rel)
	}
	return clean, nil
}
