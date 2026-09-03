package repository

import (
	"testing"
	"time"

	"github.com/aleconstancio/arandu/v2/domain"
	"github.com/stretchr/testify/assert"
)

func TestTierConstants(t *testing.T) {
	tests := []struct {
		name     string
		got      MemoryTier
		expected domain.MemoryTier
	}{
		{"TierWorking", TierWorking, domain.TierWorking},
		{"TierEpisodic", TierEpisodic, domain.TierEpisodic},
		{"TierSemantic", TierSemantic, domain.TierSemantic},
		{"TierProcedural", TierProcedural, domain.TierProcedural},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.got)
		})
	}
}

func TestKindConstants(t *testing.T) {
	tests := []struct {
		name     string
		got      MemoryCapsuleKind
		expected domain.MemoryCapsuleKind
	}{
		{"KindEpisodeSnapshot", KindEpisodeSnapshot, domain.KindEpisodeSnapshot},
		{"KindCaptureSlice", KindCaptureSlice, domain.KindCaptureSlice},
		{"KindDailySummary", KindDailySummary, domain.KindDailySummary},
		{"KindTopicSummary", KindTopicSummary, domain.KindTopicSummary},
		{"KindCategorySummary", KindCategorySummary, domain.KindCategorySummary},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.got)
		})
	}
}

func TestSaveWorkingMessageParamsFields(t *testing.T) {
	ts := time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC)

	p := SaveWorkingMessageParams{
		ExternalID:        "ext-123",
		Author:            "alice",
		AuthorID:          "user-1",
		Content:           "hello world",
		ChannelID:         "ch-42",
		Category:          "general",
		IsBot:             false,
		Timestamp:         ts,
		ReplyToID:         "msg-10",
		Mentions:          []string{"bob", "carol"},
		Attachments:       []string{"https://example.com/file.png"},
		Reactions:         []string{"👍"},
		InternalMonologue: "thinking...",
		GroundingLedger:   "ledger-abc",
	}

	assert.Equal(t, "ext-123", p.ExternalID)
	assert.Equal(t, "alice", p.Author)
	assert.Equal(t, "user-1", p.AuthorID)
	assert.Equal(t, "hello world", p.Content)
	assert.Equal(t, "ch-42", p.ChannelID)
	assert.Equal(t, "general", p.Category)
	assert.False(t, p.IsBot)
	assert.Equal(t, ts, p.Timestamp)
	assert.Equal(t, "msg-10", p.ReplyToID)
	assert.Len(t, p.Mentions, 2)
	assert.Len(t, p.Attachments, 1)
	assert.Len(t, p.Reactions, 1)
	assert.Equal(t, "thinking...", p.InternalMonologue)
	assert.Equal(t, "ledger-abc", p.GroundingLedger)
}

func TestSaveWorkingMessageParamsDefaults(t *testing.T) {
	p := SaveWorkingMessageParams{}

	assert.Empty(t, p.ExternalID)
	assert.Empty(t, p.Author)
	assert.Empty(t, p.Content)
	assert.False(t, p.IsBot)
	assert.True(t, p.Timestamp.IsZero())
	assert.Nil(t, p.Mentions)
	assert.Nil(t, p.Attachments)
	assert.Nil(t, p.Reactions)
}

func TestLogBudgetEventParamsFields(t *testing.T) {
	p := LogBudgetEventParams{
		TurnID:       "turn-7",
		Reason:       "completion",
		Model:        "gpt-4o",
		TriggerType:  "user_message",
		InputTokens:  1500,
		OutputTokens: 320,
	}

	assert.Equal(t, "turn-7", p.TurnID)
	assert.Equal(t, "completion", p.Reason)
	assert.Equal(t, "gpt-4o", p.Model)
	assert.Equal(t, "user_message", p.TriggerType)
	assert.Equal(t, 1500, p.InputTokens)
	assert.Equal(t, 320, p.OutputTokens)
}

func TestLogBudgetEventParamsDefaults(t *testing.T) {
	p := LogBudgetEventParams{}

	assert.Empty(t, p.TurnID)
	assert.Empty(t, p.Model)
	assert.Zero(t, p.InputTokens)
	assert.Zero(t, p.OutputTokens)
}

func TestSavePendingTurnParamsFields(t *testing.T) {
	ts := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)

	p := SavePendingTurnParams{
		ChannelID:          "ch-99",
		WorkingMessageID:   "wm-abc",
		WorkingMessageRowID: 42,
		Timestamp:          ts,
		IsReactive:         true,
		LastError:          "timeout",
	}

	assert.Equal(t, "ch-99", p.ChannelID)
	assert.Equal(t, "wm-abc", p.WorkingMessageID)
	assert.Equal(t, int64(42), p.WorkingMessageRowID)
	assert.Equal(t, ts, p.Timestamp)
	assert.True(t, p.IsReactive)
	assert.Equal(t, "timeout", p.LastError)
}

func TestSavePendingTurnParamsDefaults(t *testing.T) {
	p := SavePendingTurnParams{}

	assert.Empty(t, p.ChannelID)
	assert.Empty(t, p.WorkingMessageID)
	assert.Zero(t, p.WorkingMessageRowID)
	assert.True(t, p.Timestamp.IsZero())
	assert.False(t, p.IsReactive)
	assert.Empty(t, p.LastError)
}

func TestTypeAliases(t *testing.T) {
	assert.Equal(t, domain.TierWorking, TierWorking)
	assert.Equal(t, domain.TierEpisodic, TierEpisodic)
	assert.Equal(t, domain.TierSemantic, TierSemantic)
	assert.Equal(t, domain.TierProcedural, TierProcedural)

	assert.Equal(t, domain.KindEpisodeSnapshot, KindEpisodeSnapshot)
	assert.Equal(t, domain.KindCaptureSlice, KindCaptureSlice)
	assert.Equal(t, domain.KindDailySummary, KindDailySummary)
	assert.Equal(t, domain.KindTopicSummary, KindTopicSummary)
	assert.Equal(t, domain.KindCategorySummary, KindCategorySummary)
}
