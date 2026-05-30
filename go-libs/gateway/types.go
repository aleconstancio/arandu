/*
 * Copyright (c) 2026 Maze Project
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package gateway

import (
	"time"

	"github.com/aleconstancio/thoth/go-libs/llmiface"
)

// LLMMessage — alias for llmiface.Message.
type LLMMessage = llmiface.Message

// LLMRequestOptions — alias for llmiface.RequestOptions.
type LLMRequestOptions = llmiface.RequestOptions

// LLMCompletion — alias for llmiface.Completion.
type LLMCompletion = llmiface.Completion

// ToolCall — alias for llmiface.ToolCall.
type ToolCall = llmiface.ToolCall

// ToolDefinition — alias for llmiface.ToolDefinition.
type ToolDefinition = llmiface.ToolDefinition

// FunctionCall — alias for llmiface.FunctionCall.
type FunctionCall = llmiface.FunctionCall

// Function — alias for llmiface.Function.
type Function = llmiface.Function

// ToolResult — alias for llmiface.ToolResult.
type ToolResult = llmiface.ToolResult

// TypedFacts holds structured facts extracted from memory capsules.
// Deprecated: use github.com/aleconstancio/thoth/go-libs/memory.TypedFacts instead.
type TypedFacts struct {
	Events    []string `json:"events,omitempty"`
	Traits    []string `json:"traits,omitempty"`
	Tensions  []string `json:"tensions,omitempty"`
	Callbacks []string `json:"callbacks,omitempty"`
}

// MemoryCapsule represents a compressed memory unit from the fractal memory system.
// Deprecated: use github.com/aleconstancio/thoth/go-libs/memory.MemoryUnit instead.
type MemoryCapsule struct {
	ID                 int64 `json:"id"`
	Kind               string `json:"kind"`
	EpisodeID          string `json:"episode_id"`
	TimeSpan           string `json:"time_span"`
	SourceStartRowID   int64 `json:"source_start_row_id"`
	SourceEndRowID     int64 `json:"source_end_row_id"`
	DayDate            string `json:"day_date"`
	MainTopic          string `json:"main_topic"`
	Participants       []string `json:"participants"`
	KeyFacts           []string `json:"key_facts"`
	UnresolvedQuestions []string `json:"unresolved_questions,omitempty"`
	IsMerged           bool `json:"is_merged"`
	SourceMessageCount int `json:"source_message_count,omitempty"`
	Mood              string `json:"mood,omitempty"`
	TypedFacts        *TypedFacts `json:"typed_facts,omitempty"`
	Category          string `json:"category,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
}

// Normalize deduplicates and cleans up capsule fields.
func (c *MemoryCapsule) Normalize() {
	c.Participants = uniqueStrings(c.Participants)
	c.KeyFacts = uniqueStrings(c.KeyFacts)
	c.UnresolvedQuestions = uniqueStrings(c.UnresolvedQuestions)
}

// SearchBlob returns a concatenated string for keyword search.
func (c *MemoryCapsule) SearchBlob() string {
	var parts []string
	parts = append(parts, c.MainTopic)
	parts = append(parts, c.Participants...)
	parts = append(parts, c.KeyFacts...)
	return joinStrings(parts, " ")
}

// OpenLoop represents an unresolved thread or follow-up hint.
type OpenLoop struct {
	Label    string `json:"label"`
	Status   string `json:"status"`
	Owner    string `json:"owner"`
	NextStep string `json:"next_step"`
}

// MessageDiagnostic holds Maze-specific LLM introspection data.
// Separated from Message so consumers that don't need diagnostics
// avoid the field overhead.
type MessageDiagnostic struct {
	InternalMonologue string `json:"internal_monologue,omitempty"`
	GroundingLedger   string `json:"grounding_ledger,omitempty"`
}

// Message represents a chat message in working memory.
type Message struct {
	ID          int64     `json:"id"`
	ExternalID  string    `json:"external_id"`
	Author      string    `json:"author"`
	AuthorID    string    `json:"author_id"`
	Content     string    `json:"content"`
	ChannelID   string    `json:"channel_id"`
	Category    string    `json:"category"`
	IsBot       bool      `json:"is_bot"`
	Timestamp   time.Time `json:"timestamp"`
	ReplyToID   string    `json:"reply_to_id"`
	EpisodeID   string    `json:"episode_id"`
	Mentions    []string  `json:"mentions"`
	Attachments []string  `json:"attachments"`
	Reactions   []string  `json:"reactions"`
	IsDeleted   bool      `json:"is_deleted,omitempty"`
	MessageDiagnostic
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

// ReplyInternalMonologue is the diagnostic worksheet from the reply LLM.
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
	InternalMonologue ReplyInternalMonologue `json:"internal_monologue"`
	GroundingLedger   []string               `json:"grounding_ledger"`
	ShouldIntervene   bool                   `json:"should_intervene"`
	ReplyText         string                 `json:"reply_text"`
	SuggestedReactions []string              `json:"suggested_reactions"`
	StanceUpdates     []string               `json:"stance_updates"`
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

// Helper functions

func uniqueStrings(s []string) []string {
	seen := make(map[string]bool)
	var result []string
	for _, v := range s {
		if !seen[v] {
			seen[v] = true
			result = append(result, v)
		}
	}
	return result
}

func joinStrings(parts []string, sep string) string {
	result := ""
	for i, p := range parts {
		if i > 0 {
			result += sep
		}
		result += p
	}
	return result
}
