//go:build vcr

package gemini

import (
	"context"
	"encoding/json"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"testing"

	"github.com/aleconstancio/arandu"
	shared "github.com/aleconstancio/arandu/internal/httpx"
	"github.com/aleconstancio/arandu/llm/vcr"
)

var record = flag.Bool("record", false, "record new VCR cassettes")

func newTestClient(t *testing.T) *Client {
	t.Helper()

	mode := vcr.ModeReplay
	if *record {
		mode = vcr.ModeRecord
	}

	recorder := vcr.NewRecorder(mode, "testdata/cassettes")

	baseURL := "https://generativelanguage.googleapis.com/v1beta"
	apiKey := "test-key"
	if v := os.Getenv("VCR_BASE_URL"); v != "" {
		baseURL = v
	}
	if v := os.Getenv("VCR_API_KEY"); v != "" {
		apiKey = v
	}

	return &Client{
		BaseHTTPClient: shared.BaseHTTPClient{
			BaseURL:    baseURL,
			APIKey:     apiKey,
			HTTPClient: &http.Client{Transport: recorder},
			Logger:     slog.Default().With("provider", "gemini"),
		},
	}
}

func TestClient_Complete_BasicMessage(t *testing.T) {
	client := newTestClient(t)

	messages := []arandu.Message{
		{Role: "user", Content: "Hello, world!"},
	}

	completion, err := client.Complete(context.Background(), arandu.CompletionRequest{Model: "gemini-2.0-flash", Messages: messages})
	if err != nil {
		t.Fatalf("Complete() error = %v", err)
	}

	if completion.Text == "" && len(completion.ToolCalls) == 0 {
		t.Error("expected non-empty response")
	}
}

func TestClient_Complete_WithSystemInstruction(t *testing.T) {
	client := newTestClient(t)

	messages := []arandu.Message{
		{Role: "system", Content: "You are a helpful assistant."},
		{Role: "user", Content: "What is the capital of France?"},
	}

	completion, err := client.Complete(context.Background(), arandu.CompletionRequest{Model: "gemini-2.0-flash", Messages: messages})
	if err != nil {
		t.Fatalf("Complete() error = %v", err)
	}

	if completion.Text == "" {
		t.Error("expected non-empty text response")
	}
}

func TestClient_Complete_MessageTranslation(t *testing.T) {
	client := newTestClient(t)

	messages := []arandu.Message{
		{Role: "user", Content: "Hello"},
		{Role: "assistant", Content: "Hi there!"},
		{Role: "user", Content: "How are you?"},
	}

	completion, err := client.Complete(context.Background(), arandu.CompletionRequest{Model: "gemini-2.0-flash", Messages: messages})
	if err != nil {
		t.Fatalf("Complete() error = %v", err)
	}

	if completion.Text == "" {
		t.Error("expected non-empty response for multi-turn conversation")
	}
}

func TestClient_Complete_WithToolCall(t *testing.T) {
	client := newTestClient(t)

	messages := []arandu.Message{
		{Role: "user", Content: "What's the weather in London?"},
	}

	tools := []arandu.ToolDefinition{
		{
			Name:        "get_weather",
			Description: "Get weather for a city",
			Parameters:  json.RawMessage(`{"type":"object","properties":{"city":{"type":"string","description":"City name"}},"required":["city"]}`),
		},
	}

	completion, err := client.Complete(context.Background(), arandu.CompletionRequest{
		Model:    "gemini-2.0-flash",
		Messages: messages,
		Tools:    tools,
	})
	if err != nil {
		t.Fatalf("Complete() error = %v", err)
	}

	if len(completion.ToolCalls) == 0 && completion.Text == "" {
		t.Error("expected tool calls or text response")
	}
}

func TestClient_Complete_ErrorResponse(t *testing.T) {
	client := newTestClient(t)

	messages := []arandu.Message{
		{Role: "user", Content: ""},
	}

	_, err := client.Complete(context.Background(), arandu.CompletionRequest{Model: "invalid-model-that-does-not-exist", Messages: messages})

	if err == nil {
		t.Error("expected error for invalid model")
	}
}
