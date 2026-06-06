// Package pack defines the Thoth Domain Pack contract.
//
// A Domain Pack is a directory of declarative files (manifest, personas,
// tools, blueprints, evals) that bundles everything needed to deploy a
// Thoth agent for a specific vertical — Discord moderation, Brazilian legal
// automation, customer support, marketing research, sales, etc.
//
// Packs are pure data on disk. The loader in this package is the only
// source of truth for the schema. Thoth apps (thoth-agentd, thoth-cli)
// compose loaded packs with their provider/transport layers.
package pack

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/aleconstancio/thoth/go-libs/maat"
	"github.com/aleconstancio/thoth/go-libs/persona"
	"gopkg.in/yaml.v3"
)

// Manifest is the top-level descriptor of a pack. A single pack.yaml
// file is the entry point; it points to persona/tool/blueprint/eval files
// by relative path.
type Manifest struct {
	ID          string       `yaml:"id" json:"id"`
	Version     string       `yaml:"version" json:"version"`
	Domain      string       `yaml:"domain" json:"domain"`
	Description string       `yaml:"description" json:"description"`
	Maintainer  string       `yaml:"maintainer" json:"maintainer"`
	Personas    []FileRef    `yaml:"personas,omitempty" json:"personas,omitempty"`
	Tools       []FileRef    `yaml:"tools,omitempty" json:"tools,omitempty"`
	Blueprints  []FileRef    `yaml:"blueprints,omitempty" json:"blueprints,omitempty"`
	Prompts     []FileRef    `yaml:"prompts,omitempty" json:"prompts,omitempty"`
	Evals       []FileRef    `yaml:"evals,omitempty" json:"evals,omitempty"`
}

// FileRef points to a file inside the pack directory.
type FileRef struct {
	File    string `yaml:"file" json:"file"`
	Default bool   `yaml:"default,omitempty" json:"default,omitempty"`
}

// Persona groups a core identity with one or more overlays.
type Persona struct {
	CoreIdentityProfile persona.CoreIdentityProfile
	Overlays            []persona.PersonaOverlay
}

// Tool is the declarative spec for a tool the agent can call.
// Concrete transport (built-in handler, MCP client) is wired at composition time.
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
	Name    string
	Path    string
	Fixtures []Fixture
}

// Fixture is one row of a pack eval JSONL.
type Fixture struct {
	Input  string         `json:"input"`
	Expect map[string]any `json:"expect"`
}

// Pack is the in-memory representation of a fully loaded pack.
type Pack struct {
	Root       string
	Manifest   Manifest
	Personas   []Persona
	Tools      []Tool
	Blueprints []*maat.Blueprint
	Prompts    []Prompt
	Evals      []Eval
}

// DefaultPersona returns the persona marked default in the manifest, or
// nil if none is declared. The loader guarantees at most one default.
func (p *Pack) DefaultPersona() *Persona {
	for _, ref := range p.Manifest.Personas {
		if ref.Default {
			for i := range p.Personas {
				if p.Personas[i].CoreIdentityProfile.ID != "" {
					return &p.Personas[i]
				}
			}
		}
	}
	return nil
}

// DefaultBlueprint returns the blueprint marked default, or nil.
func (p *Pack) DefaultBlueprint() *maat.Blueprint {
	for _, ref := range p.Manifest.Blueprints {
		if ref.Default {
			for _, bp := range p.Blueprints {
				if bp.Name != "" {
					return bp
				}
			}
		}
	}
	return nil
}

// LoadFromDir reads a pack from a directory containing pack.yaml.
// It loads every persona, tool, blueprint, prompt, and eval referenced
// in the manifest. It returns a structured *Error on any failure.
func LoadFromDir(_ context.Context, root string) (*Pack, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, &Error{Op: "LoadFromDir", Msg: "resolve root path", Err: err, Path: root}
	}

	manifestPath := filepath.Join(abs, "pack.yaml")
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return nil, &Error{Op: "LoadFromDir", Msg: "read pack.yaml", Err: err, Path: manifestPath}
	}

	var m Manifest
	if err := yaml.Unmarshal(data, &m); err != nil {
		return nil, &Error{Op: "LoadFromDir", Msg: "parse pack.yaml", Err: err, Path: manifestPath}
	}
	if err := validateManifest(&m); err != nil {
		return nil, err
	}

	p := &Pack{Root: abs, Manifest: m}

	for i, ref := range m.Personas {
		personaPath := filepath.Join(abs, ref.File)
		ps, err := loadPersona(personaPath)
		if err != nil {
			return nil, &Error{Op: "LoadFromDir", Msg: fmt.Sprintf("persona[%d]", i), Err: err, Path: personaPath}
		}
		p.Personas = append(p.Personas, ps)
	}

	for i, ref := range m.Tools {
		toolPath := filepath.Join(abs, ref.File)
		tool, err := loadTool(toolPath)
		if err != nil {
			return nil, &Error{Op: "LoadFromDir", Msg: fmt.Sprintf("tool[%d]", i), Err: err, Path: toolPath}
		}
		p.Tools = append(p.Tools, tool)
	}

	for i, ref := range m.Blueprints {
		bpPath := filepath.Join(abs, ref.File)
		bp, err := maat.BlueprintFromYAML(bpPath)
		if err != nil {
			return nil, &Error{Op: "LoadFromDir", Msg: fmt.Sprintf("blueprint[%d]", i), Err: err, Path: bpPath}
		}
		p.Blueprints = append(p.Blueprints, bp)
	}

	for _, ref := range m.Prompts {
		promptPath := filepath.Join(abs, ref.File)
		content, err := os.ReadFile(promptPath)
		if err != nil {
			return nil, &Error{Op: "LoadFromDir", Msg: "read prompt", Err: err, Path: promptPath}
		}
		p.Prompts = append(p.Prompts, Prompt{
			Name:    filepath.Base(promptPath),
			Path:    promptPath,
			Content: string(content),
		})
	}

	for i, ref := range m.Evals {
		evalPath := filepath.Join(abs, ref.File)
		e, err := loadEval(evalPath)
		if err != nil {
			return nil, &Error{Op: "LoadFromDir", Msg: fmt.Sprintf("eval[%d]", i), Err: err, Path: evalPath}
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
		return &Error{Op: "validateManifest", Msg: "id is required"}
	}
	if m.Version == "" {
		return &Error{Op: "validateManifest", Msg: "version is required"}
	}
	if m.Domain == "" {
		return &Error{Op: "validateManifest", Msg: "domain is required"}
	}
	if m.Maintainer == "" {
		return &Error{Op: "validateManifest", Msg: "maintainer is required"}
	}
	defaultCount := 0
	for _, ref := range m.Personas {
		if ref.Default {
			defaultCount++
		}
	}
	if defaultCount > 1 {
		return &Error{Op: "validateManifest", Msg: fmt.Sprintf("at most one persona may be marked default, got %d", defaultCount)}
	}
	defaultCount = 0
	for _, ref := range m.Blueprints {
		if ref.Default {
			defaultCount++
		}
	}
	if defaultCount > 1 {
		return &Error{Op: "validateManifest", Msg: fmt.Sprintf("at most one blueprint may be marked default, got %d", defaultCount)}
	}
	return nil
}
