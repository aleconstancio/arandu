/*
 * Copyright (c) 2026 Maze Project
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package gateway

import (
	"encoding/json"
	"fmt"
	"time"
)

// LLM-related types are imported from llmiface directly.
// No type aliases — consumers import llmiface for LLM types.

// MessageDiagnostic holds Maze-specific LLM introspection data.
// Use WorkingMessage.Metadata["diagnostic"] to attach diagnostics.
type MessageDiagnostic struct {
	InternalMonologue string `json:"internal_monologue,omitempty"`
	GroundingLedger   string `json:"grounding_ledger,omitempty"`
}

// WorkingMessage represents a chat message in working memory.
type WorkingMessage struct {
	ID          int64             `json:"id"`
	ExternalID  string            `json:"external_id"`
	Author      string            `json:"author"`
	AuthorID    string            `json:"author_id"`
	Content     string            `json:"content"`
	ChannelID   string            `json:"channel_id"`
	Category    string            `json:"category"`
	IsBot       bool              `json:"is_bot"`
	Timestamp   time.Time         `json:"timestamp"`
	ReplyToID   string            `json:"reply_to_id"`
	EpisodeID   string            `json:"episode_id"`
	Mentions    []string          `json:"mentions"`
	Attachments []string          `json:"attachments"`
	Reactions   []string          `json:"reactions"`
	IsDeleted   bool              `json:"is_deleted,omitempty"`
	Metadata    map[string]any    `json:"metadata,omitempty"`
}

// MemberProfile holds social intelligence data for a participant.
type MemberProfile struct {
	Name      string `json:"name"`
	ExternalID string `json:"external_id"`
	Age       int `json:"age"`
	Interests string `json:"interests"`
	Religion  string `json:"religion"`
	Roles     []string `json:"roles"`
	Notes     string `json:"notes"`
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}

// GatewayState tracks the worker's operational state per channel.
type GatewayState struct {
	ChannelID       string `json:"channel_id"`
	LastPulseRowID  int64 `json:"last_pulse_row_id"`
	LastPulseAt     time.Time `json:"last_pulse_at"`
	IsAmbientActive bool `json:"is_ambient_active"`
}

// PendingTurn represents a queued turn for backlog processing.
type PendingTurn struct {
	ID           int64 `json:"id"`
	ChannelID    string `json:"channel_id"`
	MessageID    string `json:"message_id"`
	MessageRowID int64 `json:"message_row_id"`
	Timestamp    time.Time `json:"timestamp"`
	IsReactive   bool `json:"is_reactive"`
	Status       string `json:"status"`
	LastError    string `json:"last_error,omitempty"`
}

// OutboundMessage is a platform-agnostic message envelope.
type OutboundMessage struct {
	ChannelID   string         `json:"channel_id"`
	Content     string         `json:"content"`
	Attachments []string       `json:"attachments,omitempty"`
	Metadata    map[string]any `json:"metadata,omitempty"`
}

// BotProfile is the bot's display identity.
type BotProfile struct {
	DisplayName string `json:"display_name"`
	AvatarURL   string `json:"avatar_url,omitempty"`
}

// GateResponse is the structured output from the ambient gate LLM.
type GateResponse struct {
	SocialFrame      string  `json:"social_frame"`
	InvitationSignal string  `json:"invitation_signal"`
	AdditiveValue    string  `json:"additive_value"`
	InterruptionRisk string  `json:"interruption_risk"`
	ThinkingLedger   string  `json:"thinking_ledger"`
	ShouldIntervene  bool    `json:"should_intervene"`
	ReasonCode       string  `json:"reason_code"`
	Confidence       float64 `json:"confidence"`
}

// ReplyInternalMonologue holds the structured internal reasoning for a reply turn.
type ReplyInternalMonologue struct {
	SurfaceRead    string `json:"surface_read"`
	Subtext        string `json:"subtext"`
	FrameControl   string `json:"frame_control"`
	InterruptCheck string `json:"interrupt_check"`
	ValueAdd       string `json:"value_add"`
	MemoryDecision string `json:"memory_decision"`
	VibePlan       string `json:"vibe_plan"`
	DraftPlan      string `json:"draft_plan"`
}

// ReplyResponse is the structured output from the reply LLM.
type ReplyResponse struct {
	InternalMonologue  ReplyInternalMonologue `json:"internal_monologue"`
	GroundingLedger    []string               `json:"grounding_ledger"`
	ShouldIntervene    bool                   `json:"should_intervene"`
	ReplyText          string                 `json:"reply_text"`
	SuggestedReactions []string               `json:"suggested_reactions"`
	StanceUpdates      []string               `json:"stance_updates"`
}

// ParseGateResponse unmarshals raw JSON into a GateResponse.
func ParseGateResponse(raw string) (*GateResponse, error) {
	var resp GateResponse
	if err := json.Unmarshal([]byte(raw), &resp); err != nil {
		return nil, fmt.Errorf("parse gate response: %w", err)
	}
	return &resp, nil
}

// ParseReplyResponse unmarshals raw JSON into a ReplyResponse.
func ParseReplyResponse(raw string) (*ReplyResponse, error) {
	var resp ReplyResponse
	if err := json.Unmarshal([]byte(raw), &resp); err != nil {
		return nil, fmt.Errorf("parse reply response: %w", err)
	}
	return &resp, nil
}
