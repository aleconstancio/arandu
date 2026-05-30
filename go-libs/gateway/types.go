/*
 * Copyright (c) 2026 Maze Project
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package gateway

import "time"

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
