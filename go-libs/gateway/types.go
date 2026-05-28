package gateway

import (
	"time"
)

// MemoryCapsule represents a compressed memory unit from the fractal memory system.
type MemoryCapsule struct {
	ID                 int64
	Kind               string
	EpisodeID          string
	TimeSpan           string
	SourceStartRowID   int64
	SourceEndRowID     int64
	DayDate            string
	MainTopic          string
	Participants       []string
	KeyFacts           []string
	UnresolvedQuestions []string
	IsMerged           bool
	CreatedAt          time.Time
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
	Label    string
	Status   string
	Owner    string
	NextStep string
}

// Message represents a chat message in working memory.
type Message struct {
	ID           int64
	DiscordID    string
	Author       string
	AuthorID     string
	Content      string
	ChannelID    string
	Category     string
	IsBot        bool
	Timestamp    time.Time
	ReplyToID    string
	EpisodeID    string
	Mentions     []string
	Attachments  []string
	Reactions    []string
}

// MemberProfile holds social intelligence data for a participant.
type MemberProfile struct {
	Name      string
	DiscordID string
	Age       int
	Interests string
	Religion  string
	Roles     []string
	Notes     string
}

// GatewayState tracks the worker's operational state per channel.
type GatewayState struct {
	ChannelID       string
	LastPulseRowID  int64
	LastPulseAt     time.Time
	IsAmbientActive bool
}

// PendingTurn represents a queued turn for backlog processing.
type PendingTurn struct {
	ID           int64
	ChannelID    string
	MessageID    string
	MessageRowID int64
	Timestamp    time.Time
	IsReactive   bool
	Status       string
	LastError    string
}

// LLMMessage is a platform-agnostic chat message for LLM calls.
type LLMMessage struct {
	Role    string
	Content interface{}
}

// LLMRequestOptions configures an LLM completion request.
type LLMRequestOptions struct {
	Model              string
	ResponseMimeType   string
	ResponseSchema     interface{}
	Temperature        *float64
	MaxOutputTokens    *int
}

// LLMCompletion is the result of an LLM completion call.
type LLMCompletion struct {
	Text string
	// Additional fields can be added as needed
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
