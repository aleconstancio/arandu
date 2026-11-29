package pack

import (
	"fmt"
)

// Validate checks that the loaded Pack is internally consistent.
func (p *Pack) Validate() error {
	seenTool := make(map[string]bool)
	for _, t := range p.Tools {
		if seenTool[t.Name] {
			return fmt.Errorf("Pack.Validate: duplicate tool name %q", t.Name)
		}
		seenTool[t.Name] = true
	}

	seenBP := make(map[string]bool)
	for _, bp := range p.Blueprints {
		if seenBP[bp.Name] {
			return fmt.Errorf("Pack.Validate: duplicate blueprint name %q", bp.Name)
		}
		seenBP[bp.Name] = true
	}

	for _, ref := range p.Manifest.Blueprints {
		if ref.Default && len(p.Blueprints) == 0 {
			return fmt.Errorf("Pack.Validate: default blueprint declared in manifest but no blueprints loaded")
		}
	}

	return nil
}
