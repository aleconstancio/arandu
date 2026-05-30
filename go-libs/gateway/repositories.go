package gateway

import (
	"time"

	"github.com/aleconstancio/thoth/go-libs/memory"
)

// MemoryRepository defines data access for memory units.
type MemoryRepository interface {
	GetActiveMemoryCapsulesByDate(dayDate string) ([]memory.MemoryUnit, error)
	SearchPastCapsules(keywords []string, beforeDay string, limit int) ([]memory.MemoryUnit, error)
}

// SaveMessageParams encapsulates the parameters for SaveMessage.
type SaveMessageParams struct {
	ExternalID        string
	Author            string
	AuthorID          string
	Content           string
	ChannelID         string
	Category          string
	IsBot             bool
	Timestamp         time.Time
	ReplyToID         string
	Mentions          []string
	Attachments       []string
	Reactions         []string
	InternalMonologue string
	GroundingLedger   string
}

// LogBudgetEventParams encapsulates params for LogBudgetEvent.
type LogBudgetEventParams struct {
	TurnID       string
	Reason       string
	Model        string
	TriggerType  string
	InputTokens  int
	OutputTokens int
}

// SavePendingTurnParams encapsulates params for SavePendingTurn.
type SavePendingTurnParams struct {
	ChannelID    string
	MessageID    string
	MessageRowID int64
	Timestamp    time.Time
	IsReactive   bool
	LastError    string
}

// MessageRepository defines data access for chat messages.
type MessageRepository interface {
	GetMessagesByRowRange(channelID string, startExclusive, endInclusive int64) ([]Message, error)
	GetLatestMessageByChannel(channelID string) (*Message, error)
	SaveMessage(params SaveMessageParams) (int64, error)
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
	LogBudgetEvent(params LogBudgetEventParams) error
}

// TurnRepository defines data access for pending turns (backlog).
type TurnRepository interface {
	SavePendingTurn(params SavePendingTurnParams) error
	GetPendingTurns(limit int) ([]PendingTurn, error)
	DeletePendingTurn(id int64) error
	UpdatePendingTurnStatus(id int64, status, lastError string) error
}

// ProfileRepository defines data access for participant profiles.
type ProfileRepository interface {
	GetMemberProfiles(ids []string) ([]MemberProfile, error)
}
