package pack

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Manifest is the top-level descriptor of a Probat Compliance Pack. A single
// pack.yaml file declares policy rules, action gates, prompts, and eval fixtures.
type Manifest struct {
	ID          string      `yaml:"id" json:"id"`
	Version     string      `yaml:"version" json:"version"`
	Domain      string      `yaml:"domain" json:"domain"`
	Description string      `yaml:"description" json:"description"`
	Maintainer  string      `yaml:"maintainer" json:"maintainer"`
	Policy      *PolicySpec `yaml:"policy,omitempty" json:"policy,omitempty"`
	Prompts     []FileRef   `yaml:"prompts,omitempty" json:"prompts,omitempty"`
	Evals       []FileRef   `yaml:"evals,omitempty" json:"evals,omitempty"`
}

// FileRef points to a file inside the pack directory.
type FileRef struct {
	File    string `yaml:"file" json:"file"`
	Default bool   `yaml:"default,omitempty" json:"default,omitempty"`
}

// Prompt is a named markdown guideline file shipped with the pack.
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
	Root     string
	Manifest Manifest
	Prompts  []Prompt
	Evals    []Eval
}

// LoadFromDir reads a pack from a directory containing pack.yaml.
func LoadFromDir(_ context.Context, root string) (*Pack, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("LoadFromDir: resolve %s: %w", root, err)
	}
	manifestPath := filepath.Join(abs, "pack.yaml")
	// #nosec G304 -- caller explicitly passes the pack root directory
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

	for i, ref := range m.Prompts {
		promptPath, err := safePath(abs, ref.File)
		if err != nil {
			return nil, fmt.Errorf("LoadFromDir: prompt[%d]: %w", i, err)
		}
		// #nosec G304 -- path validated by safePath within pack root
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
