package openai

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aleconstancio/arandu"
	"github.com/aleconstancio/arandu/llm"
)

func TestCompleteSyncAndSchemaAndZeroTemp(t *testing.T) {
	var gotAuth string
	var gotBody map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{
			"choices": [{"message":{"role":"assistant","content":"{\"ok\":true}"},"finish_reason":"stop"}],
			"usage": {"prompt_tokens":10,"completion_tokens":5,"total_tokens":15}
		}`)
	}))
	defer srv.Close()

	// Empty APIKey (local Kronk/Ollama) must not send Authorization header.
	c, err := NewClient(llm.ProviderConfig{BaseURL: srv.URL})
	if err != nil {
		t.Fatal(err)
	}
	zero := 0.0
	comp, err := c.Complete(context.Background(), arandu.CompletionRequest{
		Model:          "local-gguf",
		Messages:       []arandu.Message{{Role: arandu.RoleUser, Content: "hi"}},
		Temperature:    &zero,
		ResponseSchema: json.RawMessage(`{"type":"object"}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	if gotAuth != "" {
		t.Fatalf("expected no Authorization header for empty APIKey, got %q", gotAuth)
	}
	if _, hasTemp := gotBody["temperature"]; !hasTemp {
		t.Fatal("expected temperature 0.0 to be serialized")
	}
	if _, hasRF := gotBody["response_format"]; !hasRF {
		t.Fatal("expected response_format to be serialized")
	}
	if comp.Text != `{"ok":true}` || comp.Usage.TotalTokens != 15 {
		t.Fatalf("unexpected completion: %+v", comp)
	}
}

func TestStreamToolCallsAndUsage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"Hi \"}}]}\n\n")
		_, _ = fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"tool_calls\":[{\"index\":0,\"id\":\"call_1\",\"function\":{\"name\":\"ping\",\"arguments\":\"{\\\"x\\\":\"}}]}}]}\n\n")
		_, _ = fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"tool_calls\":[{\"index\":0,\"function\":{\"arguments\":\"1}\"}}]},\"finish_reason\":\"tool_calls\"}]}\n\n")
		_, _ = fmt.Fprint(w, "data: {\"choices\":[],\"usage\":{\"prompt_tokens\":8,\"completion_tokens\":4,\"total_tokens\":12}}\n\n")
		_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer srv.Close()

	c, err := NewClient(llm.ProviderConfig{BaseURL: srv.URL, APIKey: "sk-test"})
	if err != nil {
		t.Fatal(err)
	}
	ch, err := c.Stream(context.Background(), arandu.CompletionRequest{
		Model:    "gpt-4o-mini",
		Messages: []arandu.Message{{Role: arandu.RoleUser, Content: "ping"}},
	})
	if err != nil {
		t.Fatal(err)
	}

	var text strings.Builder
	var args strings.Builder
	var gotUsage *arandu.Usage
	for chunk := range ch {
		if chunk.Err != nil {
			t.Fatal(chunk.Err)
		}
		text.WriteString(chunk.TextDelta)
		for _, tc := range chunk.ToolCalls {
			if tc.Index != 0 {
				t.Fatalf("expected tool index 0, got %d", tc.Index)
			}
			args.Write(tc.Arguments)
		}
		if chunk.Usage != nil {
			gotUsage = chunk.Usage
		}
	}
	if text.String() != "Hi " {
		t.Fatalf("text = %q, want %q", text.String(), "Hi ")
	}
	if args.String() != `{"x":1}` {
		t.Fatalf("reassembled args = %q", args.String())
	}
	if gotUsage == nil || gotUsage.TotalTokens != 12 {
		t.Fatalf("unexpected usage: %+v", gotUsage)
	}
}
