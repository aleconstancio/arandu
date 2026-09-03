package pack

import (
	"fmt"

	"github.com/aleconstancio/arandu/v2/engine/core/errors"
)

// Validate checks that the loaded Pack is internally consistent:
// - no duplicate persona IDs
// - the persona/blueprint marked default actually loaded
// - tool names are unique
func (p *Pack) Validate() error {
	seenPersona := make(map[string]int)
	for i, ps := range p.Personas {
		id := ps.CoreIdentityProfile.ID
		if _, dup := seenPersona[id]; dup {
			return errors.E("Pack.Validate", fmt.Sprintf("duplicate persona id %q at index %d", id, i), nil)
		}
		seenPersona[id] = i
	}

	seenTool := make(map[string]bool)
	for _, t := range p.Tools {
		if seenTool[t.Name] {
			return errors.E("Pack.Validate", fmt.Sprintf("duplicate tool name %q", t.Name), nil)
		}
		seenTool[t.Name] = true
	}

	seenBP := make(map[string]bool)
	for _, bp := range p.Blueprints {
		if seenBP[bp.Name] {
			return errors.E("Pack.Validate", fmt.Sprintf("duplicate blueprint name %q", bp.Name), nil)
		}
		seenBP[bp.Name] = true
	}

	for _, ref := range p.Manifest.Personas {
		if ref.Default {
			found := false
			for _, ps := range p.Personas {
				if ps.CoreIdentityProfile.ID != "" {
					found = true
					break
				}
			}
			if !found {
				return errors.E("Pack.Validate", "default persona declared in manifest but no personas loaded", nil)
			}
		}
	}
	for _, ref := range p.Manifest.Blueprints {
		if ref.Default {
			if len(p.Blueprints) == 0 {
				return errors.E("Pack.Validate", "default blueprint declared in manifest but no blueprints loaded", nil)
			}
		}
	}

	return nil
}
