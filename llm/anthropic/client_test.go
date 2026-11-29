package anthropic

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

func TestCompleteAndToolUse(t *testing.T) {
	var gotKey string
	var gotBody map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.Header.Get("x-api-key")
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{
			"content": [
				{"type":"text","text":"Checking..."},
				{"type":"tool_use","id":"toolu_1","name":"lookup","input":{"id":"42"}}
			],
			"stop_reason": "tool_use",
			"usage": {"input_tokens":12,"output_tokens":8}
		}`)
	}))
	defer srv.Close()

	c, err := NewClient(llm.ProviderConfig{BaseURL: srv.URL, APIKey: "test-key"})
	if err != nil {
		t.Fatal(err)
	}
	comp, err := c.Complete(context.Background(), arandu.CompletionRequest{
		Model: "claude-sonnet-4-20250514",
		Messages: []arandu.Message{
			{Role: arandu.RoleSystem, Content: "Be brief."},
			{Role: arandu.RoleUser, Content: "Check 42"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if gotKey != "test-key" || gotBody["system"] != "Be brief." {
		t.Fatalf("unexpected headers/body: key=%q system=%v", gotKey, gotBody["system"])
	}
	if comp.Text != "Checking..." || len(comp.ToolCalls) != 1 || comp.ToolCalls[0].Name != "lookup" {
		t.Fatalf("unexpected completion: %+v", comp)
	}
}

func TestStreamTextAndToolDeltas(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = fmt.Fprint(w, "data: {\"type\":\"message_start\",\"message\":{\"usage\":{\"input_tokens\":10}}}\n\n")
		_, _ = fmt.Fprint(w, "data: {\"type\":\"content_block_delta\",\"index\":0,\"delta\":{\"type\":\"text_delta\",\"text\":\"Hello\"}}\n\n")
		_, _ = fmt.Fprint(w, "data: {\"type\":\"content_block_start\",\"index\":1,\"content_block\":{\"type\":\"tool_use\",\"id\":\"toolu_1\",\"name\":\"ping\"}}\n\n")
		_, _ = fmt.Fprint(w, "data: {\"type\":\"content_block_delta\",\"index\":1,\"delta\":{\"type\":\"input_json_delta\",\"partial_json\":\"{\\\"k\\\":1}\"}}\n\n")
		_, _ = fmt.Fprint(w, "data: {\"type\":\"message_delta\",\"delta\":{\"stop_reason\":\"tool_use\"},\"usage\":{\"output_tokens\":6}}\n\n")
	}))
	defer srv.Close()

	c, err := NewClient(llm.ProviderConfig{BaseURL: srv.URL, APIKey: "test-key"})
	if err != nil {
		t.Fatal(err)
	}
	ch, err := c.Stream(context.Background(), arandu.CompletionRequest{
		Model:    "claude-sonnet-4-20250514",
		Messages: []arandu.Message{{Role: arandu.RoleUser, Content: "ping"}},
	})
	if err != nil {
		t.Fatal(err)
	}

	var text strings.Builder
	var args strings.Builder
	var totalTokens int
	for chunk := range ch {
		if chunk.Err != nil {
			t.Fatal(chunk.Err)
		}
		text.WriteString(chunk.TextDelta)
		for _, tc := range chunk.ToolCalls {
			args.Write(tc.Arguments)
		}
		if chunk.Usage != nil {
			totalTokens = chunk.Usage.TotalTokens
		}
	}
	if text.String() != "Hello" || args.String() != `{"k":1}` || totalTokens != 16 {
		t.Fatalf("unexpected stream output: text=%q args=%q tokens=%d", text.String(), args.String(), totalTokens)
	}
}
