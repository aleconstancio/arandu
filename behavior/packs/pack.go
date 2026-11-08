package packs

import (
	"fmt"
	"strings"
)

// Pack is a versioned bundle of prompts registered at one scope.
type Pack struct {
	ID          string   `json:"id"`
	Version     Version  `json:"version"`
	Scope       Scope    `json:"scope"`
	Owner       string   `json:"owner,omitempty"`
	Description string   `json:"description,omitempty"`
	Prompts     []Prompt `json:"prompts"`
}

// Prompt is one versioned prompt template.
type Prompt struct {
	ID           string     `json:"id"`
	Version      Version    `json:"version"`
	Description  string     `json:"description,omitempty"`
	Content      string     `json:"content"`
	OutputSchema *SchemaRef `json:"output_schema,omitempty"`
}

// SchemaRef points to a structured output schema by ID and version. It is a
// reference only; this package never loads, parses, or executes the schema.
type SchemaRef struct {
	ID      string  `json:"id"`
	Version Version `json:"version"`
}

// Override replaces one whole prompt at a scope without registering a pack.
// Fields that are omitted are not inherited from the pack prompt being
// replaced; in particular, OutputSchema must be repeated to keep it.
type Override struct {
	PromptID     string     `json:"prompt_id"`
	Version      Version    `json:"version"`
	Scope        Scope      `json:"scope"`
	Owner        string     `json:"owner,omitempty"`
	Description  string     `json:"description,omitempty"`
	Content      string     `json:"content"`
	OutputSchema *SchemaRef `json:"output_schema,omitempty"`
}

// Resolution is the prompt selected by the registry for a request.
type Resolution struct {
	Prompt      Prompt  `json:"prompt"`
	PackID      string  `json:"pack_id,omitempty"`
	PackVersion Version `json:"pack_version,omitempty"`
	Scope       Scope   `json:"scope"`
	Owner       string  `json:"owner,omitempty"`
	Overridden  bool    `json:"overridden"`
}

// Validate reports whether the pack is well formed.
func (p *Pack) Validate() error {
	if p.ID == "" {
		return fmt.Errorf("%w: id is required", ErrInvalidPack)
	}
	if err := p.Version.Validate(); err != nil {
		return fmt.Errorf("%w: pack %s: %w", ErrInvalidPack, p.ID, err)
	}
	if err := validateScopeOwner(p.Scope, p.Owner); err != nil {
		return fmt.Errorf("%w: pack %s: %w", ErrInvalidPack, p.ID, err)
	}
	if len(p.Prompts) == 0 {
		return fmt.Errorf("%w: pack %s has no prompts", ErrInvalidPack, p.ID)
	}

	type promptKey struct {
		id      string
		version Version
	}
	seen := make(map[promptKey]struct{}, len(p.Prompts))
	for i, prompt := range p.Prompts {
		if err := prompt.Validate(); err != nil {
			return fmt.Errorf("%w: pack %s prompt[%d]: %w", ErrInvalidPack, p.ID, i, err)
		}
		key := promptKey{id: prompt.ID, version: prompt.Version}
		if _, ok := seen[key]; ok {
			return fmt.Errorf("%w: pack %s repeats prompt %s@%s", ErrInvalidPack, p.ID, prompt.ID, prompt.Version)
		}
		seen[key] = struct{}{}
	}

	return nil
}

// Validate reports whether the prompt is well formed.
func (p Prompt) Validate() error {
	if p.ID == "" {
		return fmt.Errorf("%w: prompt id is required", ErrInvalidPrompt)
	}
	if err := p.Version.Validate(); err != nil {
		return fmt.Errorf("%w: prompt %s: %w", ErrInvalidPrompt, p.ID, err)
	}
	if strings.TrimSpace(p.Content) == "" {
		return fmt.Errorf("%w: prompt %s has empty content", ErrInvalidPrompt, p.ID)
	}
	if _, err := ExtractPlaceholders(p.Content); err != nil {
		return fmt.Errorf("%w: prompt %s: %w", ErrInvalidPrompt, p.ID, err)
	}
	if err := p.OutputSchema.validate(); err != nil {
		return fmt.Errorf("%w: prompt %s: %w", ErrInvalidPrompt, p.ID, err)
	}
	return nil
}

// Placeholders returns the unique placeholder names in the prompt content, in
// order of first appearance.
func (p Prompt) Placeholders() ([]string, error) {
	return ExtractPlaceholders(p.Content)
}

// Validate reports whether the override is well formed.
func (o *Override) Validate() error {
	if o.PromptID == "" {
		return fmt.Errorf("%w: prompt id is required", ErrInvalidOverride)
	}
	if err := o.Version.Validate(); err != nil {
		return fmt.Errorf("%w: prompt %s: %w", ErrInvalidOverride, o.PromptID, err)
	}
	if o.Scope == ScopeBuiltin {
		return fmt.Errorf("%w: builtin prompts cannot be overridden in place", ErrInvalidOverride)
	}
	if err := validateScopeOwner(o.Scope, o.Owner); err != nil {
		return fmt.Errorf("%w: prompt %s: %w", ErrInvalidOverride, o.PromptID, err)
	}
	if strings.TrimSpace(o.Content) == "" {
		return fmt.Errorf("%w: prompt %s has empty content", ErrInvalidOverride, o.PromptID)
	}
	if _, err := ExtractPlaceholders(o.Content); err != nil {
		return fmt.Errorf("%w: prompt %s: %w", ErrInvalidOverride, o.PromptID, err)
	}
	if err := o.OutputSchema.validate(); err != nil {
		return fmt.Errorf("%w: prompt %s: %w", ErrInvalidOverride, o.PromptID, err)
	}
	return nil
}

func (s *SchemaRef) validate() error {
	if s == nil {
		return nil
	}
	if s.ID == "" {
		return fmt.Errorf("%w: id is required", ErrInvalidSchema)
	}
	if err := s.Version.Validate(); err != nil {
		return fmt.Errorf("%w: %s: %w", ErrInvalidSchema, s.ID, err)
	}
	return nil
}

func cloneSchemaRef(s *SchemaRef) *SchemaRef {
	if s == nil {
		return nil
	}
	clone := *s
	return &clone
}

func validateScopeOwner(scope Scope, owner string) error {
	if !scope.Valid() {
		return fmt.Errorf("%w: unknown scope %q", ErrInvalidScope, scope)
	}
	switch scope {
	case ScopeBuiltin, ScopeGlobal:
		if owner != "" {
			return fmt.Errorf("%w: %s scope must not have an owner", ErrInvalidScope, scope)
		}
	case ScopeTenant, ScopeWorkspace:
		if owner == "" {
			return fmt.Errorf("%w: %s scope requires an owner", ErrInvalidScope, scope)
		}
	}
	return nil
}
