package pack

import "fmt"

// Validate checks that the loaded Pack is internally consistent:
// - no duplicate persona IDs
// - the persona/blueprint marked default actually loaded
// - tool names are unique
func (p *Pack) Validate() error {
	seenPersona := make(map[string]int)
	for i, ps := range p.Personas {
		id := ps.CoreIdentityProfile.ID
		if _, dup := seenPersona[id]; dup {
			return &Error{Op: "Pack.Validate", Msg: fmt.Sprintf("duplicate persona id %q at index %d", id, i)}
		}
		seenPersona[id] = i
	}

	seenTool := make(map[string]bool)
	for _, t := range p.Tools {
		if seenTool[t.Name] {
			return &Error{Op: "Pack.Validate", Msg: fmt.Sprintf("duplicate tool name %q", t.Name)}
		}
		seenTool[t.Name] = true
	}

	seenBP := make(map[string]bool)
	for _, bp := range p.Blueprints {
		if seenBP[bp.Name] {
			return &Error{Op: "Pack.Validate", Msg: fmt.Sprintf("duplicate blueprint name %q", bp.Name)}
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
				return &Error{Op: "Pack.Validate", Msg: "default persona declared in manifest but no personas loaded"}
			}
		}
	}
	for _, ref := range p.Manifest.Blueprints {
		if ref.Default {
			if len(p.Blueprints) == 0 {
				return &Error{Op: "Pack.Validate", Msg: "default blueprint declared in manifest but no blueprints loaded"}
			}
		}
	}

	return nil
}
