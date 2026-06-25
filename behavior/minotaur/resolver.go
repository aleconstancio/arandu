/*
 * Copyright (c) 2026 Maze Project
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package minotaur

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/aleconstancio/talos/engine/core/persona"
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
// Overlays holds the active style modules in order of application (later overlays override earlier ones).
type ResolvedPersona struct {
	Identity      CoreIdentityProfile
	Overlays      []PersonaOverlay
	AdaptiveStyle map[string]any
	Locale        string
}

// Resolver handles the logic of selecting the right persona components for a turn.
type Resolver struct {
	repo PersonaRepository
}

func NewResolver(repo PersonaRepository) *Resolver {
	return &Resolver{repo: repo}
}

// Locale-specific label maps for prompt construction.
var styleLabels = map[string]string{
	"pt-BR": "DIRETRIZ DE ESTILO:",
	"en":    "STYLE GUIDELINE:",
}

var modulationLabels = map[string]string{
	"pt-BR": "MODULADOR DE ESTILO:",
	"en":    "STYLE MODULATOR:",
}

var adaptiveLabels = map[string]string{
	"pt-BR": "AJUSTE ADAPTATIVO:",
	"en":    "ADAPTIVE ADJUSTMENT:",
}

// Resolve returns the active identity, overlay, and adaptive memory for a given channel and context.
// It implements the persona.Resolver interface. The context map should contain:
//   - "channel_id" (string): the channel to resolve for
//   - "intent" (string): the detected intent
//   - "mode" (string): the interaction mode
func (r *Resolver) Resolve(ctx context.Context, participantID string, contextMap map[string]interface{}) (*persona.ResolvedPersona, error) {
	_ = ctx
	_ = participantID

	channelID := ""
	intent := ""
	mode := ""
	if contextMap != nil {
		if v, ok := contextMap["channel_id"].(string); ok {
			channelID = v
		}
		if v, ok := contextMap["intent"].(string); ok {
			intent = v
		}
		if v, ok := contextMap["mode"].(string); ok {
			mode = v
		}
	}

	rp := r.resolveInternal(channelID, intent, mode)
	return r.toPersona(&rp), nil
}

// toPersona converts a minotaur ResolvedPersona to a persona.ResolvedPersona.
func (r *Resolver) toPersona(rp *ResolvedPersona) *persona.ResolvedPersona {
	if rp == nil {
		return &persona.ResolvedPersona{}
	}
	return &persona.ResolvedPersona{
		ID:           rp.Identity.ID,
		Name:         rp.Identity.Name,
		SystemPrompt: rp.BuildSystemPrompt(),
	}
}

// resolveInternal contains the core resolution logic. It is used by both
// the public Resolve method and internal tests.
func (r *Resolver) resolveInternal(channelID, intent, mode string) ResolvedPersona {
	policy, err := r.repo.GetPersonaPolicy(channelID)
	if err != nil {
		return r.fallback(channelID)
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
	if overrideID := r.firstNonEmptyString(policy.ManualOverridePersonaIDs); overrideID != "" {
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

	overlays := r.resolveOverlays(identity.ID, personaID, policy)
	if len(overlays) == 0 {
		overlays = []PersonaOverlay{r.getDefaultOverlayForIdentity(identity.ID)}
	}

	var adaptiveStyle map[string]any
	memories, err := r.repo.ListAdaptivePersonaMemories(channelID)
	if err == nil {
		now := time.Now()
		for _, memory := range memories {
			for _, overlay := range overlays {
				if memory.IdentityID == identity.ID && memory.PersonaID == overlay.ID {
					if memory.ExpiresAt != nil && memory.ExpiresAt.Before(now) {
						continue
					}
					adaptiveStyle = memory.AdaptiveStyle
					break
				}
			}
		}
	}

	return ResolvedPersona{
		Identity:      identity,
		Overlays:      overlays,
		AdaptiveStyle: adaptiveStyle,
	}
}

// resolveOverlays selects overlays based on policy configuration.
// It handles multiple overlay resolution for stacking support.
func (r *Resolver) resolveOverlays(identityID, personaID string, policy PersonaPolicy) []PersonaOverlay {
	if policy.TeamMode && len(policy.DefaultPersonaIDs) > 0 {
		overlays := make([]PersonaOverlay, 0, len(policy.DefaultPersonaIDs))
		for _, pid := range policy.DefaultPersonaIDs {
			o, err := r.repo.GetPersonaOverlay(pid)
			if err == nil && o.IsEnabled && strings.TrimSpace(o.IdentityID) == identityID {
				overlays = append(overlays, o)
			}
		}
		return overlays
	}

	if len(policy.ManualOverridePersonaIDs) > 0 {
		overlays := make([]PersonaOverlay, 0, len(policy.ManualOverridePersonaIDs))
		for _, pid := range policy.ManualOverridePersonaIDs {
			if !isAllowedPersona(pid, policy.AllowedPersonaIDs) {
				continue
			}
			o, err := r.repo.GetPersonaOverlay(pid)
			if err == nil && o.IsEnabled && strings.TrimSpace(o.IdentityID) == identityID {
				overlays = append(overlays, o)
			}
		}
		if len(overlays) > 0 {
			return overlays
		}
	}

	overlay, err := r.repo.GetPersonaOverlay(personaID)
	if err != nil || !overlay.IsEnabled || strings.TrimSpace(overlay.IdentityID) != identityID {
		return nil
	}
	return []PersonaOverlay{overlay}
}

func (r *Resolver) fallback(_ string) ResolvedPersona {
	identity := DefaultCoreIdentityProfile()
	return ResolvedPersona{
		Identity: identity,
		Overlays: []PersonaOverlay{r.getDefaultOverlayForIdentity(identity.ID)},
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

// styleLabel returns the locale-appropriate label for the first overlay's style directive.
func styleLabel(locale string) string {
	if label, ok := styleLabels[locale]; ok {
		return label
	}
	return styleLabels["pt-BR"]
}

// modulationLabel returns the locale-appropriate label for subsequent overlay modulators.
func modulationLabel(locale string) string {
	if label, ok := modulationLabels[locale]; ok {
		return label
	}
	return modulationLabels["pt-BR"]
}

// adaptiveLabel returns the locale-appropriate label for adaptive style adjustments.
func adaptiveLabel(locale string) string {
	if label, ok := adaptiveLabels[locale]; ok {
		return label
	}
	return adaptiveLabels["pt-BR"]
}

// BuildSystemPrompt constructs the final system prompt from the resolved persona.
// Multiple overlays are concatenated in order, with later overlays overriding earlier styles.
func (rp ResolvedPersona) BuildSystemPrompt() string {
	var sb strings.Builder
	sb.WriteString(rp.Identity.IdentityPrompt)
	sb.WriteString("\n\n")

	for i, overlay := range rp.Overlays {
		if i == 0 {
			sb.WriteString(styleLabel(rp.Locale))
			sb.WriteString(" ")
		} else {
			sb.WriteString("\n\n")
			sb.WriteString(modulationLabel(rp.Locale))
			sb.WriteString(" ")
		}
		sb.WriteString(overlay.StylePrompt)
	}

	if len(rp.AdaptiveStyle) > 0 {
		sb.WriteString("\n\n")
		sb.WriteString(adaptiveLabel(rp.Locale))
		sb.WriteString("\n")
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

func (r *Resolver) firstNonEmptyString(strs []string) string {
	for _, s := range strs {
		if trimmed := strings.TrimSpace(s); trimmed != "" {
			return trimmed
		}
	}
	return ""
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
