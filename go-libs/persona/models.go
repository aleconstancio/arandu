/*
 * Copyright (c) 2026 Maze Project
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package persona

import (
	"context"
	"time"
)

// CoreIdentityProfile defines the top-level identity family for a bot.
type CoreIdentityProfile struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	DisplayName    string    `json:"display_name"`
	AvatarURL      string    `json:"avatar_url"`
	Description    string    `json:"description"`
	IdentityPrompt string    `json:"identity_prompt"`
	CoreValues     []string  `json:"core_values"`
	IsEnabled      bool      `json:"is_enabled"`
	IsDefault      bool      `json:"is_default"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// PersonaOverlay defines a style/posture module attached to a core identity.
type PersonaOverlay struct {
	ID             string             `json:"id"`
	IdentityID     string             `json:"identity_id"`
	Name           string             `json:"name"`
	Description    string             `json:"description"`
	StylePrompt    string             `json:"style_prompt"`
	Traits         map[string]float64 `json:"traits"`
	AllowedIntents []string           `json:"allowed_intents"`
	IsEnabled      bool               `json:"is_enabled"`
	IsDefault      bool               `json:"is_default"`
	SortOrder      int                `json:"sort_order"`
	CreatedAt      time.Time          `json:"created_at"`
	UpdatedAt      time.Time          `json:"updated_at"`
}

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

// PersonaDeltaProposal represents a metacognitive proposal for bounded adaptation.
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

// TeamPersona represents an agent within a team deployment.
type TeamPersona struct {
	AgentName  string              `json:"agent_name"`
	Department string              `json:"department"`
	Identity   CoreIdentityProfile `json:"identity"`
	Overlays   []PersonaOverlay    `json:"overlays"`
}

// PersonaStudioState is a convenience DTO for the operator UI.
type PersonaStudioState struct {
	ActiveIdentity   CoreIdentityProfile     `json:"active_identity"`
	ActiveOverlay    PersonaOverlay          `json:"active_overlay"`
	ActiveOverlays   []PersonaOverlay        `json:"active_overlays,omitempty"`
	Policy           PersonaPolicy           `json:"policy"`
	AdaptiveMemories []AdaptivePersonaMemory `json:"adaptive_memories"`
}

// OverlayProvider selects overlays at runtime based on conversation context.
type OverlayProvider interface {
	GetOverlays(ctx context.Context, channelID string, context map[string]any) ([]PersonaOverlay, error)
}
