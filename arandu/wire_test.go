package arandu

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"github.com/urupedev/arandu/v2/engine/memory/vector"
)

// TestWire_WarnsOnUnsupportedOptions proves the warning path is reachable at
// wire time, once per inert option, outside the request path.
func TestWire_WarnsOnUnsupportedOptions(t *testing.T) {
	var logs bytes.Buffer
	s := NewServer(
		WithOpenRouter("test-key"),
		WithMCP("docs", MCPConfig{Type: "stdio"}),
		WithPack("./pack"),
		WithVectorStore(vector.NewInMemoryProvider()),
	)
	s.logger = slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelWarn}))

	if err := s.wire(); err != nil {
		t.Fatalf("wire() error: %v", err)
	}

	out := logs.String()
	if got := strings.Count(out, "option accepted but ignored"); got != 3 {
		t.Fatalf("wire() emitted %d inert-option warnings, want 3:\n%s", got, out)
	}
	for _, want := range []string{
		"option=WithMCP",
		"option=WithPack",
		"option=WithVectorStore",
		"use_instead=apps/agentd",
		"use_instead=\"engine/memory/vector used directly\"",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("wire() warning missing %q:\n%s", want, out)
		}
	}
}
