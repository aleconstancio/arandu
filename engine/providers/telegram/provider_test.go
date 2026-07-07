package telegram

import (
	"strings"
	"testing"
)

func TestNew_MissingBotToken(t *testing.T) {
	_, err := New(Config{})
	if err == nil {
		t.Fatal("expected error for missing bot token")
	}
	if err.Error() != "telegram: bot token is required" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestNew_InvalidBotToken(t *testing.T) {
	_, err := New(Config{BotToken: "invalid-token"})
	if err == nil {
		t.Fatal("expected error for invalid bot token")
	}
	if !strings.Contains(err.Error(), "invalid bot token") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestNew_EmptyConfig(t *testing.T) {
	_, err := New(Config{})
	if err == nil {
		t.Fatal("expected error for empty config")
	}
}
