//go:build vcr

package openrouter

import (
	"context"
	"flag"
	"os"
	"strings"
	"log/slog"
	"net/http"
	"testing"

	"github.com/urupedev/arandu/v2/domain"
	"github.com/urupedev/arandu/v2/engine/providers/internal/shared"
	"github.com/urupedev/arandu/v2/engine/providers/internal/shared/vcr"
)

var record = flag.Bool("record", false, "record new VCR cassettes")

func newTestClient(t *testing.T) *Client {
	t.Helper()

	mode := vcr.ModeReplay
	if *record {
		mode = vcr.ModeRecord
	}

	recorder := vcr.NewRecorder(mode, "testdata/cassettes")

	// Base URL and API key are env-overridable so cassettes can be recorded
	// against an OpenRouter-compatible gateway (e.g. https://api.opencode.ai/v1).
	// The request hash covers method+URL+body only, so replay is key-agnostic
	// but URL-sensitive: CI must export the same VCR_BASE_URL used at record time.
	baseURL := "https://openrouter.ai/api/v1"
	apiKey := "test-key"
	if v := os.Getenv("VCR_BASE_URL"); v != "" {
		baseURL = v
	}
	if v := os.Getenv("VCR_API_KEY"); v != "" {
		apiKey = v
	}

	return &Client{
		BaseHTTPClient: shared.BaseHTTPClient{
			BaseURL: baseURL,
			APIKey:  apiKey,
			HTTPClient: &http.Client{
				Transport: recorder,
			},
			Logger: slog.Default().With("provider", "openrouter"),
		},
	}
}

func TestClient_Complete_BasicMessage(t *testing.T) {
	client := newTestClient(t)

	messages := []domain.Message{
		{Role: "user", Content: "Hello, world!"},
	}

	completion, err := client.Complete(context.Background(), messages, nil, domain.RequestOptions{
		Model: "openai/gpt-4o",
	})
	if err != nil {
		t.Fatalf("Complete() error = %v", err)
	}

	if completion.Text == "" && len(completion.ToolCalls) == 0 {
		t.Error("expected non-empty response")
	}
}

func TestClient_Complete_WithSystemPrompt(t *testing.T) {
	client := newTestClient(t)

	messages := []domain.Message{
		{Role: "system", Content: "You are a helpful assistant."},
		{Role: "user", Content: "What is the capital of France?"},
	}

	completion, err := client.Complete(context.Background(), messages, nil, domain.RequestOptions{
		Model: "openai/gpt-4o",
	})
	if err != nil {
		t.Fatalf("Complete() error = %v", err)
	}

	if completion.Text == "" {
		t.Error("expected non-empty text response")
	}
}

func TestClient_Complete_WithTemperature(t *testing.T) {
	client := newTestClient(t)

	temp := 0.7
	messages := []domain.Message{
		{Role: "user", Content: "Tell me a short joke."},
	}

	completion, err := client.Complete(context.Background(), messages, nil, domain.RequestOptions{
		Model:       "openai/gpt-4o",
		Temperature: &temp,
	})
	if err != nil {
		t.Fatalf("Complete() error = %v", err)
	}

	if completion.Text == "" {
		t.Error("expected non-empty text response")
	}
}

func TestClient_Complete_Streaming(t *testing.T) {
	client := newTestClient(t)

	messages := []domain.Message{
		{Role: "user", Content: "Say hi."},
	}

	_, err := client.Complete(context.Background(), messages, nil, domain.RequestOptions{
		Model:  "openai/gpt-4o",
		Stream: true,
	})
	if err == nil {
		t.Fatal("expected Complete() to reject streaming; use CompleteStream")
	}
	if !strings.Contains(err.Error(), "CompleteStream") {
		t.Fatalf("expected error to point at CompleteStream, got %v", err)
	}
}

func TestClient_Complete_ErrorResponse(t *testing.T) {
	client := newTestClient(t)

	messages := []domain.Message{
		{Role: "user", Content: ""},
	}

	_, err := client.Complete(context.Background(), messages, nil, domain.RequestOptions{
		Model: "invalid-model-that-does-not-exist",
	})

	if err == nil {
		t.Error("expected error for invalid model")
	}
}
