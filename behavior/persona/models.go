/*
 * Copyright (c) 2026 Maze Project
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package persona

import (
	"context"
	"time"

	"github.com/aleconstancio/talos/engine/core/persona"
)

// CoreIdentityProfile is an alias for persona.CoreIdentityProfile for backward compatibility.
type CoreIdentityProfile = persona.CoreIdentityProfile

// PersonaOverlay is an alias for persona.PersonaOverlay for backward compatibility.
type PersonaOverlay = persona.PersonaOverlay

// AdaptivePersonaMemory holds bounded, updateable style adjustments.
type AdaptivePersonaMemory struct {
	ChannelID     string         `json:"channel_id"`
	IdentityID    string         `json:"identity_id"`
	PersonaID     string         `json:"persona_id"`
	AdaptiveStyle map[string]any `json:"adaptive_style"`
	Confidence    float64        `json:"confidence"`
	Source        string         `json:"source"`
	UpdatedAt     time.Time      `json:"updated_at"`
	ExpiresAt     *time.Time     `json:"expires_at,omitempty"`
}

// SelectionStrategy controls how persona overlays are selected for a channel.
type SelectionStrategy struct {
	SelectionMode      string            `json:"selection_mode"`
	AllowedIdentityIDs []string          `json:"allowed_identity_ids"`
	AllowedPersonaIDs  []string          `json:"allowed_persona_ids"`
	IntentPersonaMap   map[string]string `json:"intent_persona_map"`
	ModePersonaMap     map[string]string `json:"mode_persona_map"`
}

// TeamConfig controls team-mode persona orchestration.
type TeamConfig struct {
	TeamMode         bool              `json:"team_mode"`
	AgentIdentityMap map[string]string `json:"agent_identity_map,omitempty"`
}

// PersonaPolicy resolves the core identity and overlays for a channel.
type PersonaPolicy struct {
	ChannelID                string            `json:"channel_id"`
	DefaultIdentityID        string            `json:"default_identity_id"`
	DefaultPersonaID         string            `json:"default_persona_id"`
	DefaultPersonaIDs        []string          `json:"default_persona_ids,omitempty"`
	ManualOverrideIdentityID string            `json:"manual_override_identity_id"`
	ManualOverridePersonaIDs []string          `json:"manual_override_persona_ids,omitempty"`
	UpdatedAt                time.Time         `json:"updated_at"`
	SelectionStrategy
	TeamConfig
}

var _ OverlayProvider = (*ChannelOverlayProvider)(nil)

// OverlayProvider selects overlays at runtime based on conversation context.
type OverlayProvider interface {
	GetOverlays(ctx context.Context, channelID string, context map[string]any) ([]PersonaOverlay, error)
}
