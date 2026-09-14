// Package repository defines data-access interfaces for the gateway.
// It separates data-layer concerns from the generic gateway orchestration.
package repository

import (
	"time"

	"github.com/urupedev/arandu/v2/domain"
	"github.com/urupedev/arandu/v2/engine/core/gateway"
)

type MemoryTier = domain.MemoryTier

const (
	TierWorking    = domain.TierWorking
	TierEpisodic   = domain.TierEpisodic
	TierSemantic   = domain.TierSemantic
	TierProcedural = domain.TierProcedural
)

type MemoryCapsuleKind = domain.MemoryCapsuleKind

const (
	KindEpisodeSnapshot = domain.KindEpisodeSnapshot
	KindCaptureSlice    = domain.KindCaptureSlice
	KindDailySummary    = domain.KindDailySummary
	KindTopicSummary    = domain.KindTopicSummary
	KindCategorySummary = domain.KindCategorySummary
)

// MemoryRepository defines data access for memory units.
type MemoryRepository interface {
	GetActiveMemoryCapsulesByDate(dayDate string) ([]domain.MemoryUnit, error)
	SearchPastCapsules(keywords []string, beforeDay string, limit int) ([]domain.MemoryUnit, error)
}

// SaveWorkingMessageParams encapsulates the parameters for SaveWorkingMessage.
type SaveWorkingMessageParams struct {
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
	ChannelID           string
	WorkingMessageID    string
	WorkingMessageRowID int64
	Timestamp           time.Time
	IsReactive          bool
	LastError           string
}

// WorkingMessageRepository defines data access for chat messages.
type WorkingMessageRepository interface {
	GetWorkingMessagesByRowRange(channelID string, startExclusive, endInclusive int64) ([]gateway.WorkingMessage, error)
	GetLatestWorkingMessageByChannel(channelID string) (*gateway.WorkingMessage, error)
	SaveWorkingMessage(params SaveWorkingMessageParams) (int64, error)
}

// StateRepository defines data access for per-channel gateway state.
type StateRepository interface {
	GetGatewayState(channelID string) (*gateway.GatewayState, error)
	UpsertGatewayState(state *gateway.GatewayState) error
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
	GetPendingTurns(limit int) ([]gateway.PendingTurn, error)
	DeletePendingTurn(id int64) error
	UpdatePendingTurnStatus(id int64, status, lastError string) error
}

// ProfileRepository defines data access for participant profiles.
type ProfileRepository interface {
	GetMemberProfiles(ids []string) ([]gateway.MemberProfile, error)
}
