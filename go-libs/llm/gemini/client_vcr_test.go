//go:build vcr

package gemini

import (
	"context"
	"flag"
	"log/slog"
	"net/http"
	"testing"

	"github.com/aleconstancio/thoth/go-libs/llm/shared/testutil"
	"github.com/aleconstancio/thoth/go-libs/llmiface"
)

var record = flag.Bool("record", false, "record new VCR cassettes")

func newTestClient(t *testing.T) *Client {
	t.Helper()

	mode := testutil.ModeReplay
	if *record {
		mode = testutil.ModeRecord
	}

	recorder := testutil.NewRecorder(mode, "testdata/cassettes")

	return &Client{
		baseURL: "https://generativelanguage.googleapis.com/v1beta",
		apiKey:  "test-key",
		httpClient: &http.Client{
			Transport: recorder,
		},
		logger: slog.Default().With("provider", "gemini"),
	}
}

func TestClient_Complete_BasicMessage(t *testing.T) {
	client := newTestClient(t)

	messages := []llmiface.Message{
		{Role: "user", Content: "Hello, world!"},
	}

	completion, err := client.Complete(context.Background(), messages, nil, llmiface.RequestOptions{
		Model: "gemini-2.0-flash",
	})
	if err != nil {
		t.Fatalf("Complete() error = %v", err)
	}

	if completion.Text == "" && len(completion.ToolCalls) == 0 {
		t.Error("expected non-empty response")
	}
}

func TestClient_Complete_WithSystemInstruction(t *testing.T) {
	client := newTestClient(t)

	messages := []llmiface.Message{
		{Role: "system", Content: "You are a helpful assistant."},
		{Role: "user", Content: "What is the capital of France?"},
	}

	completion, err := client.Complete(context.Background(), messages, nil, llmiface.RequestOptions{
		Model: "gemini-2.0-flash",
	})
	if err != nil {
		t.Fatalf("Complete() error = %v", err)
	}

	if completion.Text == "" {
		t.Error("expected non-empty text response")
	}
}

func TestClient_Complete_MessageTranslation(t *testing.T) {
	client := newTestClient(t)

	messages := []llmiface.Message{
		{Role: "user", Content: "Hello"},
		{Role: "assistant", Content: "Hi there!"},
		{Role: "user", Content: "How are you?"},
	}

	completion, err := client.Complete(context.Background(), messages, nil, llmiface.RequestOptions{
		Model: "gemini-2.0-flash",
	})
	if err != nil {
		t.Fatalf("Complete() error = %v", err)
	}

	if completion.Text == "" {
		t.Error("expected non-empty response for multi-turn conversation")
	}
}

func TestClient_Complete_WithToolCall(t *testing.T) {
	client := newTestClient(t)

	messages := []llmiface.Message{
		{Role: "user", Content: "What's the weather in London?"},
	}

	tools := []llmiface.ToolDefinition{
		{
			Type: "function",
			Function: llmiface.Function{
				Name:        "get_weather",
				Description: "Get weather for a city",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"city": map[string]interface{}{
							"type":        "string",
							"description": "City name",
						},
					},
					"required": []string{"city"},
				},
			},
		},
	}

	completion, err := client.Complete(context.Background(), messages, nil, llmiface.RequestOptions{
		Model: "gemini-2.0-flash",
		Tools: tools,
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

	messages := []llmiface.Message{
		{Role: "user", Content: ""},
	}

	_, err := client.Complete(context.Background(), messages, nil, llmiface.RequestOptions{
		Model: "invalid-model-that-does-not-exist",
	})

	if err == nil {
		t.Error("expected error for invalid model")
	}
}
