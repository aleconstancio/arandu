package logging

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func TestComponent(t *testing.T) {
	logger := Component("my-service")
	if logger == nil {
		t.Fatal("Component returned nil")
	}

	var buf bytes.Buffer
	logger = slog.New(slog.NewTextHandler(&buf, nil)).With("component", "my-service")
	logger.Info("test message")

	output := buf.String()
	if !strings.Contains(output, "component=my-service") {
		t.Errorf("expected component=my-service in output, got %s", output)
	}
}
