package worker

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
	"time"
)

func TestLogMetricsCollectorRecordEvent(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))
	c := &LogMetricsCollector{Logger: logger}

	c.RecordEvent("test-route", 100*time.Millisecond, nil)

	output := buf.String()
	if !strings.Contains(output, "test-route") {
		t.Errorf("expected log to contain route key, got %s", output)
	}
	if !strings.Contains(output, "error=false") {
		t.Errorf("expected error=false for nil error, got %s", output)
	}
}

func TestLogMetricsCollectorRecordEventWithError(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))
	c := &LogMetricsCollector{Logger: logger}

	c.RecordEvent("test-route", 50*time.Millisecond, assertAnError)

	output := buf.String()
	if !strings.Contains(output, "error=true") {
		t.Errorf("expected error=true for non-nil error, got %s", output)
	}
}

func TestLogMetricsCollectorRecordLLMCall(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))
	c := &LogMetricsCollector{Logger: logger}

	c.RecordLLMCall("gpt-4o", 100, 50, 200*time.Millisecond)

	output := buf.String()
	if !strings.Contains(output, "gpt-4o") {
		t.Errorf("expected log to contain model, got %s", output)
	}
	if !strings.Contains(output, "input_tokens=100") {
		t.Errorf("expected input_tokens=100, got %s", output)
	}
	if !strings.Contains(output, "output_tokens=50") {
		t.Errorf("expected output_tokens=50, got %s", output)
	}
}

func TestLogMetricsCollectorRecordMemoryOp(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))
	c := &LogMetricsCollector{Logger: logger}

	c.RecordMemoryOp("recall", 30*time.Millisecond, nil)

	output := buf.String()
	if !strings.Contains(output, "recall") {
		t.Errorf("expected log to contain op name, got %s", output)
	}
	if !strings.Contains(output, "duration_ms=30") {
		t.Errorf("expected duration_ms=30, got %s", output)
	}
}

func TestLogMetricsCollectorNilLogger(t *testing.T) {
	c := &LogMetricsCollector{}
	// Should not panic
	c.RecordEvent("test", 0, nil)
	c.RecordLLMCall("test", 0, 0, 0)
	c.RecordMemoryOp("test", 0, nil)
}

var assertAnError = &testError{}

type testError struct{}

func (e *testError) Error() string { return "test error" }
