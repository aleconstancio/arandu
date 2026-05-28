/*
 * Copyright (c) 2026 Maze Project
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package persona

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"
)

// PersonaRepository defines the data access layer needed for persona resolution.
type PersonaRepository interface {
	GetCoreIdentityProfile(id string) (CoreIdentityProfile, error)
	GetPersonaOverlay(id string) (PersonaOverlay, error)
	GetPersonaPolicy(channelID string) (PersonaPolicy, error)
	ListPersonaOverlays(identityID string) ([]PersonaOverlay, error)
	ListAdaptivePersonaMemories(channelID string) ([]AdaptivePersonaMemory, error)
}

// ResolvedPersona contains the final resolved identity and style components.
type ResolvedPersona struct {
	Identity      CoreIdentityProfile
	Overlay       PersonaOverlay
	AdaptiveStyle map[string]any
}

// Resolver handles the logic of selecting the right persona components for a turn.
type Resolver struct {
	repo PersonaRepository
}

func NewResolver(repo PersonaRepository) *Resolver {
	return &Resolver{repo: repo}
}

// Resolve returns the active identity, overlay, and adaptive memory for a given channel and context.
func (r *Resolver) Resolve(ctx context.Context, channelID, intent, mode string) (ResolvedPersona, error) {
	_ = ctx

	policy, err := r.repo.GetPersonaPolicy(channelID)
	if err != nil {
		return r.fallback(channelID), nil
	}

	identityID := strings.TrimSpace(policy.DefaultIdentityID)
	if overrideID := strings.TrimSpace(policy.ManualOverrideIdentityID); overrideID != "" {
		identityID = overrideID
	}
	if !isAllowedIdentity(identityID, policy.AllowedIdentityIDs) {
		identityID = strings.TrimSpace(policy.DefaultIdentityID)
	}

	identity, err := r.repo.GetCoreIdentityProfile(identityID)
	if err != nil || !identity.IsEnabled {
		identity = DefaultCoreIdentityProfile()
	}

	personaID := strings.TrimSpace(policy.DefaultPersonaID)
	if overrideID := strings.TrimSpace(policy.ManualOverridePersonaID); overrideID != "" {
		personaID = overrideID
	} else if strings.EqualFold(strings.TrimSpace(policy.SelectionMode), "intent_map") {
		if mappedID := strings.TrimSpace(policy.IntentPersonaMap[intent]); mappedID != "" {
			personaID = mappedID
		} else if mappedID := strings.TrimSpace(policy.ModePersonaMap[mode]); mappedID != "" {
			personaID = mappedID
		}
	}
	if !isAllowedPersona(personaID, policy.AllowedPersonaIDs) {
		personaID = strings.TrimSpace(policy.DefaultPersonaID)
	}

	overlay, err := r.repo.GetPersonaOverlay(personaID)
	if err != nil || !overlay.IsEnabled || strings.TrimSpace(overlay.IdentityID) != identity.ID {
		overlay = r.getDefaultOverlayForIdentity(identity.ID)
	}

	var adaptiveStyle map[string]any
	memories, err := r.repo.ListAdaptivePersonaMemories(channelID)
	if err == nil {
		now := time.Now()
		for _, memory := range memories {
			if memory.IdentityID == identity.ID && memory.PersonaID == overlay.ID {
				if memory.ExpiresAt != nil && memory.ExpiresAt.Before(now) {
					continue
				}
				adaptiveStyle = memory.AdaptiveStyle
				break
			}
		}
	}

	return ResolvedPersona{
		Identity:      identity,
		Overlay:       overlay,
		AdaptiveStyle: adaptiveStyle,
	}, nil
}

func (r *Resolver) fallback(_ string) ResolvedPersona {
	identity := DefaultCoreIdentityProfile()
	return ResolvedPersona{
		Identity: identity,
		Overlay:  r.getDefaultOverlayForIdentity(identity.ID),
	}
}

func (r *Resolver) getDefaultOverlayForIdentity(identityID string) PersonaOverlay {
	if overlays, err := r.repo.ListPersonaOverlays(identityID); err == nil && len(overlays) > 0 {
		for _, overlay := range overlays {
			if overlay.IdentityID == identityID && overlay.IsEnabled && overlay.IsDefault {
				return overlay
			}
		}
		for _, overlay := range overlays {
			if overlay.IdentityID == identityID && overlay.IsEnabled {
				return overlay
			}
		}
	}

	overlays := DefaultPersonaOverlays()
	for _, overlay := range overlays {
		if overlay.IdentityID == identityID && overlay.IsDefault {
			return overlay
		}
	}
	for _, overlay := range overlays {
		if overlay.IdentityID == identityID {
			return overlay
		}
	}

	return PersonaOverlay{
		ID:          DefaultPersonaID,
		IdentityID:  identityID,
		Name:        "Fallback",
		StylePrompt: DefaultStylePrompt,
		IsEnabled:   true,
		IsDefault:   true,
	}
}

// BuildSystemPrompt constructs the final system prompt from the resolved persona.
func (rp ResolvedPersona) BuildSystemPrompt() string {
	var sb strings.Builder
	sb.WriteString(rp.Identity.IdentityPrompt)
	sb.WriteString("\n\n")
	sb.WriteString("DIRETRIZ DE ESTILO: ")
	sb.WriteString(rp.Overlay.StylePrompt)

	if len(rp.AdaptiveStyle) > 0 {
		sb.WriteString("\n\nAJUSTE ADAPTATIVO:\n")
		keys := make([]string, 0, len(rp.AdaptiveStyle))
		for key := range rp.AdaptiveStyle {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			sb.WriteString(fmt.Sprintf("- %s: %v\n", key, rp.AdaptiveStyle[key]))
		}
	}

	return strings.TrimSpace(sb.String())
}

func isAllowedIdentity(identityID string, allowed []string) bool {
	identityID = strings.TrimSpace(identityID)
	if identityID == "" {
		return false
	}
	if len(allowed) == 0 {
		return true
	}
	for _, candidate := range allowed {
		if strings.TrimSpace(candidate) == identityID {
			return true
		}
	}
	return false
}

func isAllowedPersona(personaID string, allowed []string) bool {
	personaID = strings.TrimSpace(personaID)
	if personaID == "" {
		return false
	}
	if len(allowed) == 0 {
		return true
	}
	for _, candidate := range allowed {
		if strings.TrimSpace(candidate) == personaID {
			return true
		}
	}
	return false
}
