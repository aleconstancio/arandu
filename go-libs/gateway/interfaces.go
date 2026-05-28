package gateway

import (
	"context"
	"time"

	"github.com/aleconstancio/thoth/go-libs/persona"
)

// GatewayRepository defines the data access layer for the gateway.
// Implementations provide persistence for messages, memory, and state.
type GatewayRepository interface {
	// Memory capsules
	GetActiveMemoryCapsulesByDate(dayDate string) ([]MemoryCapsule, error)
	SearchPastCapsules(keywords []string, beforeDay string, limit int) ([]MemoryCapsule, error)

	// Messages
	GetMessagesByRowRange(channelID string, startExclusive, endInclusive int64) ([]Message, error)
	GetLatestMessageByChannel(channelID string) (*Message, error)
	SaveMessage(discordID, author, authorID, content, channelID, category string,
		isBot bool, timestamp time.Time, replyToID string,
		mentions, attachments, reactions []string,
		internalMonologue, groundingLedger string) (int64, error)

	// Gateway state
	GetGatewayState(channelID string) (*GatewayState, error)
	UpsertGatewayState(state *GatewayState) error

	// Config
	GetConfig(key, defaultValue string) string

	// Budget logging
	LogBudgetEvent(turnID, reason, model, triggerType string, inputTokens, outputTokens int) error

	// Pending turns (backlog)
	SavePendingTurn(channelID, messageID string, messageRowID int64,
		timestamp time.Time, isReactive bool, lastError string) error
	GetPendingTurns(limit int) ([]PendingTurn, error)
	DeletePendingTurn(id int64) error
	UpdatePendingTurnStatus(id int64, status, lastError string) error

	// Participant profiles
	GetMemberProfiles(ids []string) ([]MemberProfile, error)

	// Persona repository (for resolver)
	GetCoreIdentityProfile(id string) (persona.CoreIdentityProfile, error)
	GetPersonaOverlay(id string) (persona.PersonaOverlay, error)
	GetPersonaPolicy(channelID string) (persona.PersonaPolicy, error)
	ListPersonaOverlays(identityID string) ([]persona.PersonaOverlay, error)
	ListAdaptivePersonaMemories(channelID string) ([]persona.AdaptivePersonaMemory, error)
}

// LLMClient defines the interface for LLM completion providers.
type LLMClient interface {
	Complete(ctx context.Context, messages []LLMMessage, stop []string, opts LLMRequestOptions) (LLMCompletion, error)
}

// Messenger defines the interface for output delivery.
type Messenger interface {
	SendAndStoreReply(channelID, replyToID, content, monologue string, ledger []string, reactions []string) error
	SyncDiscordProfile(ctx context.Context, channelID string, identity persona.CoreIdentityProfile)
	Broadcast(event string)
	SetEmojis(emojis map[string]string)
	ChannelTyping(channelID string) error
}

// Broadcaster defines the interface for event broadcasting.
type Broadcaster interface {
	Broadcast(event string)
}
