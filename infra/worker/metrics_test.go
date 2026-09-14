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

func TestLogMetricsCollectorNilLogger(t *testing.T) {
	c := &LogMetricsCollector{}
	c.RecordEvent("test", 0, nil)
}

var assertAnError = &testError{}

type testError struct{}

func (e *testError) Error() string { return "test error" }
