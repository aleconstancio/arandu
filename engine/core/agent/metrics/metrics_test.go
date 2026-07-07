package metrics

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNoOpMetricsCollector_DoesNotPanic(t *testing.T) {
	c := &NoOpMetricsCollector{}

	c.RecordLLMCall("gpt-4", 100, 200, time.Second)
	c.RecordStage("parse", 5*time.Millisecond, nil)
	c.RecordTurn("turn-1", 2*time.Second, true)
}

func TestNoOpMetricsCollector_SatisfiesInterface(t *testing.T) {
	var _ MetricsCollector = &NoOpMetricsCollector{}
}

func TestLogMetricsCollector_RecordLLMCall(t *testing.T) {
	tests := []struct {
		name     string
		model    string
		in       int
		out      int
		dur      time.Duration
		expected string
	}{
		{
			name:     "basic call",
			model:    "gpt-4",
			in:       100,
			out:      200,
			dur:      time.Second,
			expected: "LLM call: model=gpt-4 in=100 out=200 duration=1s",
		},
		{
			name:     "zero tokens",
			model:    "claude-3",
			in:       0,
			out:      0,
			dur:      0,
			expected: "LLM call: model=claude-3 in=0 out=0 duration=0s",
		},
		{
			name:     "large token count",
			model:    "llama-3",
			in:       100000,
			out:      50000,
			dur:      5 * time.Second,
			expected: "LLM call: model=llama-3 in=100000 out=50000 duration=5s",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got string
			c := &LogMetricsCollector{
				Log: func(format string, args ...any) {
					got = fmt.Sprintf(format, args...)
				},
			}
			c.RecordLLMCall(tt.model, tt.in, tt.out, tt.dur)
			assert.Equal(t, tt.expected, got)
		})
	}
}

func TestLogMetricsCollector_RecordStage(t *testing.T) {
	tests := []struct {
		name     string
		stage    string
		dur      time.Duration
		err      error
		expected string
	}{
		{
			name:     "success",
			stage:    "parse",
			dur:      10 * time.Millisecond,
			err:      nil,
			expected: "Stage parse completed (duration=10ms)",
		},
		{
			name:     "failure",
			stage:    "fetch",
			dur:      5 * time.Second,
			err:      fmt.Errorf("timeout"),
			expected: "Stage fetch failed: timeout (duration=5s)",
		},
		{
			name:     "zero duration success",
			stage:    "init",
			dur:      0,
			err:      nil,
			expected: "Stage init completed (duration=0s)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got string
			c := &LogMetricsCollector{
				Log: func(format string, args ...any) {
					got = fmt.Sprintf(format, args...)
				},
			}
			c.RecordStage(tt.stage, tt.dur, tt.err)
			assert.Equal(t, tt.expected, got)
		})
	}
}

func TestLogMetricsCollector_RecordTurn(t *testing.T) {
	tests := []struct {
		name     string
		turnID   string
		dur      time.Duration
		success  bool
		expected string
	}{
		{
			name:     "successful turn",
			turnID:   "turn-1",
			dur:      3 * time.Second,
			success:  true,
			expected: "Turn turn-1: success=true duration=3s",
		},
		{
			name:     "failed turn",
			turnID:   "turn-42",
			dur:      500 * time.Millisecond,
			success:  false,
			expected: "Turn turn-42: success=false duration=500ms",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got string
			c := &LogMetricsCollector{
				Log: func(format string, args ...any) {
					got = fmt.Sprintf(format, args...)
				},
			}
			c.RecordTurn(tt.turnID, tt.dur, tt.success)
			assert.Equal(t, tt.expected, got)
		})
	}
}

func TestLogMetricsCollector_SatisfiesInterface(t *testing.T) {
	c := &LogMetricsCollector{Log: func(string, ...any) {}}
	var _ MetricsCollector = c
}

func TestLogMetricsCollector_CallsLogForEachRecord(t *testing.T) {
	callCount := 0
	c := &LogMetricsCollector{
		Log: func(string, ...any) {
			callCount++
		},
	}

	c.RecordLLMCall("model", 1, 1, time.Millisecond)
	c.RecordStage("stage", time.Millisecond, nil)
	c.RecordTurn("turn", time.Millisecond, true)

	assert.Equal(t, 3, callCount)
}
