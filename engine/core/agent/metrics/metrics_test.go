package metrics_test

import (
	"context"
	"testing"
	"time"

	"github.com/aleconstancio/talos/engine/core/agent/metrics"
)

func TestNoOpMetricsCollector(t *testing.T) {
	c := &metrics.NoOpMetricsCollector{}
	// Should not panic
	c.RecordLLMCall("model", 10, 20, time.Second)
	c.RecordStage("stage", time.Second, nil)
	c.RecordTurn("turn", time.Second, true)
}

func TestLogMetricsCollector(t *testing.T) {
	var lastMsg string
	var lastArgs []any
	c := &metrics.LogMetricsCollector{
		Log: func(msg string, args ...any) {
			lastMsg = msg
			lastArgs = args
		},
	}

	c.RecordLLMCall("gpt-4", 100, 50, 500*time.Millisecond)
	if lastMsg != "LLM call: model=%s in=%d out=%d duration=%v" {
		t.Errorf("unexpected log message: %s", lastMsg)
	}
	if len(lastArgs) != 4 {
		t.Errorf("expected 4 args, got %d", len(lastArgs))
	}

	c.RecordStage("classify", 200*time.Millisecond, nil)
	if lastMsg != "Stage %s completed (duration=%v)" {
		t.Errorf("unexpected log message: %s", lastMsg)
	}

	c.RecordStage("generate", 1*time.Second, context.DeadlineExceeded)
	if lastMsg != "Stage %s failed: %v (duration=%v)" {
		t.Errorf("unexpected log message: %s", lastMsg)
	}

	c.RecordTurn("turn-1", 3*time.Second, true)
	if lastMsg != "Turn %s: success=%v duration=%v" {
		t.Errorf("unexpected log message: %s", lastMsg)
	}
}
