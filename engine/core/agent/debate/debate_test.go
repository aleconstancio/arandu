package debate

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExportHistory(t *testing.T) {
	result := &DebateResult{
		Rounds:      2,
		FinalAnswer: "Use method A",
		Analyst:     AnalystOutput{Confidence: 0.85, Answer: "Use method A", Reasoning: "because"},
		Critic:      CriticOutput{Agrees: true, Confidence: 0.9, Feedback: "looks good"},
		History: []turnRecord{
			{analystConfidence: 0.6, analystAnswer: "Use method A", criticAgrees: false, criticConfidence: 0.4, criticFeedback: "too vague"},
			{analystConfidence: 0.85, analystAnswer: "Use method A", criticAgrees: true, criticConfidence: 0.9, criticFeedback: "looks good"},
		},
	}

	history := result.ExportHistory()

	assert.Contains(t, history, "## Round 1")
	assert.Contains(t, history, "## Round 2")
	assert.Contains(t, history, "## Conclusion")
	assert.Contains(t, history, "Final answer (confidence 85%)")
	assert.Contains(t, history, "Use method A")
}

func TestDebateEmitterFunc(t *testing.T) {
	var received DebateEvent
	f := DebateEmitterFunc(func(e DebateEvent) {
		received = e
	})

	event := DebateEvent{Type: DebateEventAnalystTurn, Round: 1}
	f.Emit(event)

	assert.Equal(t, DebateEventAnalystTurn, received.Type)
	assert.Equal(t, 1, received.Round)
}

func TestDefaultDebatePatterns(t *testing.T) {
	patterns := DefaultDebatePatterns()

	assert.Contains(t, patterns, "legal")
	assert.Contains(t, patterns, "technical")
	assert.Contains(t, patterns, "general")

	assert.Equal(t, 3, patterns["legal"].MaxRounds)
	assert.Equal(t, 0.7, patterns["legal"].ConsensusThreshold)
	assert.Equal(t, 5, patterns["technical"].MaxRounds)
	assert.Equal(t, 0.8, patterns["technical"].ConsensusThreshold)
}

func TestNewDebateFromPattern(t *testing.T) {
	gen, err := NewDebateFromPattern(nil, "test-model", "legal")
	assert.NoError(t, err)
	assert.NotNil(t, gen)
	assert.Equal(t, 3, gen.config.MaxRounds)

	_, err = NewDebateFromPattern(nil, "test-model", "nonexistent")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unknown debate pattern")
}
