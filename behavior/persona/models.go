/*
 * Copyright (c) 2026 Maze Project
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package persona

import (
	"context"
	"time"

	"github.com/aleconstancio/arandu/v2/domain"
)

// CoreIdentityProfile is an alias for domain.CoreIdentityProfile for backward compatibility.
type CoreIdentityProfile = domain.CoreIdentityProfile

// PersonaOverlay is an alias for domain.PersonaOverlay for backward compatibility.
type PersonaOverlay = domain.PersonaOverlay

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
	ManualOverridePersonaID  string            `json:"manual_override_persona_id,omitempty"`
	ManualOverridePersonaIDs []string          `json:"manual_override_persona_ids,omitempty"`
	UpdatedAt                time.Time         `json:"updated_at"`
	SelectionStrategy
	TeamConfig
}

type PersonaDeltaProposal struct {
	ID                 string         `json:"id"`
	ChannelID          string         `json:"channel_id"`
	IdentityID         string         `json:"identity_id"`
	PersonaID          string         `json:"persona_id"`
	Target             string         `json:"target"`
	ProposedChanges    map[string]any `json:"proposed_changes"`
	Reason             string         `json:"reason"`
	EvidenceMessageIDs []string       `json:"evidence_message_ids"`
	Confidence         float64        `json:"confidence"`
	Status             string         `json:"status"`
	CreatedAt          time.Time      `json:"created_at"`
	ReviewedAt         *time.Time     `json:"reviewed_at,omitempty"`
	ExpiresAt          *time.Time     `json:"expires_at,omitempty"`
}

type PersonaStudioState struct {
	ActiveIdentity   CoreIdentityProfile     `json:"active_identity"`
	ActiveOverlay    PersonaOverlay          `json:"active_overlay"`
	Policy           PersonaPolicy           `json:"policy"`
	AdaptiveMemories []AdaptivePersonaMemory `json:"adaptive_memories"`
}

var _ OverlayProvider = (*ChannelOverlayProvider)(nil)

// OverlayProvider selects overlays at runtime based on conversation context.
type OverlayProvider interface {
	GetOverlays(ctx context.Context, channelID string, context map[string]any) ([]PersonaOverlay, error)
}
