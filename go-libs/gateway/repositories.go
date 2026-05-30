package gateway

import (
	"time"
)

// MemoryRepository defines data access for memory capsules.
type MemoryRepository interface {
	GetActiveMemoryCapsulesByDate(dayDate string) ([]MemoryCapsule, error)
	SearchPastCapsules(keywords []string, beforeDay string, limit int) ([]MemoryCapsule, error)
}

// MessageRepository defines data access for chat messages.
type MessageRepository interface {
	GetMessagesByRowRange(channelID string, startExclusive, endInclusive int64) ([]Message, error)
	GetLatestMessageByChannel(channelID string) (*Message, error)
	SaveMessage(externalID, author, authorID, content, channelID, category string,
		isBot bool, timestamp time.Time, replyToID string,
		mentions, attachments, reactions []string,
		internalMonologue, groundingLedger string) (int64, error)
}

// StateRepository defines data access for per-channel gateway state.
type StateRepository interface {
	GetGatewayState(channelID string) (*GatewayState, error)
	UpsertGatewayState(state *GatewayState) error
}

// ConfigRepository defines data access for configuration values.
type ConfigRepository interface {
	GetConfig(key, defaultValue string) string
}

// BudgetRepository defines data access for LLM cost/budget events.
type BudgetRepository interface {
	LogBudgetEvent(turnID, reason, model, triggerType string, inputTokens, outputTokens int) error
}

// TurnRepository defines data access for pending turns (backlog).
type TurnRepository interface {
	SavePendingTurn(channelID, messageID string, messageRowID int64,
		timestamp time.Time, isReactive bool, lastError string) error
	GetPendingTurns(limit int) ([]PendingTurn, error)
	DeletePendingTurn(id int64) error
	UpdatePendingTurnStatus(id int64, status, lastError string) error
}

// ProfileRepository defines data access for participant profiles.
type ProfileRepository interface {
	GetMemberProfiles(ids []string) ([]MemberProfile, error)
}
