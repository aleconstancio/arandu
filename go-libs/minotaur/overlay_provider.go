package minotaur

import (
	"context"
)

// ChannelOverlayProvider implements OverlayProvider by resolving overlays
// from a PersonaRepository for the given channel.
type ChannelOverlayProvider struct {
	Repo PersonaRepository
}

func (p *ChannelOverlayProvider) GetOverlays(ctx context.Context, channelID string, contextMap map[string]any) ([]PersonaOverlay, error) {
	policy, err := p.Repo.GetPersonaPolicy(channelID)
	if err != nil {
		return nil, nil
	}

	identityID := policy.DefaultIdentityID
	if overrideID := policy.ManualOverrideIdentityID; overrideID != "" {
		identityID = overrideID
	}

	// If team mode, return all default persona overlays.
	if policy.TeamMode && len(policy.DefaultPersonaIDs) > 0 {
		var overlays []PersonaOverlay
		for _, pid := range policy.DefaultPersonaIDs {
			if !isAllowedPersona(pid, policy.AllowedPersonaIDs) {
				continue
			}
			o, err := p.Repo.GetPersonaOverlay(pid)
			if err == nil && o.IsEnabled && o.IdentityID == identityID {
				overlays = append(overlays, o)
			}
		}
		return overlays, nil
	}

	// Intent-based selection from context.
	if intent, ok := contextMap["intent"].(string); ok && intent != "" {
		if mappedID, ok := policy.IntentPersonaMap[intent]; ok {
			if isAllowedPersona(mappedID, policy.AllowedPersonaIDs) {
				o, err := p.Repo.GetPersonaOverlay(mappedID)
				if err == nil && o.IsEnabled && o.IdentityID == identityID {
					return []PersonaOverlay{o}, nil
				}
			}
		}
	}

	// Mode-based selection from context.
	if mode, ok := contextMap["mode"].(string); ok && mode != "" {
		if mappedID, ok := policy.ModePersonaMap[mode]; ok {
			if isAllowedPersona(mappedID, policy.AllowedPersonaIDs) {
				o, err := p.Repo.GetPersonaOverlay(mappedID)
				if err == nil && o.IsEnabled && o.IdentityID == identityID {
					return []PersonaOverlay{o}, nil
				}
			}
		}
	}

	// Default persona.
	o, err := p.Repo.GetPersonaOverlay(policy.DefaultPersonaID)
	if err != nil || !o.IsEnabled || o.IdentityID != identityID {
		// Fall back to listing overlays and picking first enabled.
		overlays, err := p.Repo.ListPersonaOverlays(identityID)
		if err != nil {
			return nil, nil
		}
		for _, overlay := range overlays {
			if overlay.IsEnabled && overlay.IdentityID == identityID {
				return []PersonaOverlay{overlay}, nil
			}
		}
		return nil, nil
	}
	return []PersonaOverlay{o}, nil
}
