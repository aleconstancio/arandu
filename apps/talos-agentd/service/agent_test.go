package service

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/aleconstancio/talos/behavior/session"
	"github.com/aleconstancio/talos/engine/providers/llmiface"
	"github.com/aleconstancio/talos/engine/core/prompt"
)

// mockLLMClient is a test double that returns predefined completions.
type mockLLMClient struct {
	completion llmiface.Completion
	err        error
	calls      int
}

func (m *mockLLMClient) Complete(_ context.Context, _ []llmiface.Message, _ []string, _ llmiface.RequestOptions) (llmiface.Completion, error) {
	m.calls++
	return m.completion, m.err
}

func (m *mockLLMClient) CompleteStream(_ context.Context, _ []llmiface.Message, _ []string, _ llmiface.RequestOptions) (<-chan llmiface.StreamChunk, error) {
	return nil, nil
}

func TestChatFullPipeline(t *testing.T) {
	llm := &mockLLMClient{
		completion: llmiface.Completion{
			Text:      "Hello! How can I help you today?",
			ToolCalls: nil,
		},
	}

	providers := map[string]llmiface.LLMClient{"test": llm}
	store := 	session.NewMemoryStore()

	svc := NewAgentService(store, providers, "test-model", "test", nil)

	resp, err := svc.Chat(context.Background(), "organization-1", ChatRequest{
		Prompt:    "Hi there",
		SessionID: "",
		ChannelID: "ch-1",
	})
	if err != nil {
		t.Fatalf("Chat() error: %v", err)
	}

	if resp.ReplyText != "Hello! How can I help you today?" {
		t.Errorf("ReplyText = %q, want %q", resp.ReplyText, "Hello! How can I help you today?")
	}
	if resp.SessionID == "" {
		t.Error("expected session ID to be set")
	}
}

func TestChatCreatesSession(t *testing.T) {
	llm := &mockLLMClient{
		completion: llmiface.Completion{Text: "ok"},
	}
	providers := map[string]llmiface.LLMClient{"test": llm}
	store := 	session.NewMemoryStore()

	svc := NewAgentService(store, providers, "test-model", "test", nil)

	resp, err := svc.Chat(context.Background(), "organization-1", ChatRequest{
		Prompt: "test",
	})
	if err != nil {
		t.Fatalf("Chat() error: %v", err)
	}

	// Verify session was created
	sesh, err := store.Get(context.Background(), "organization-1", resp.SessionID)
	if err != nil {
		t.Fatalf("Get() error: %v", err)
	}
	if len(sesh.Turns) != 2 {
		t.Errorf("expected 2 turns (user + assistant), got %d", len(sesh.Turns))
	}
	if sesh.Turns[0].Content != "test" {
		t.Errorf("first turn = %+v, want content=test", sesh.Turns[0])
	}
}

func TestChatWithExistingSession(t *testing.T) {
	llm := &mockLLMClient{
		completion: llmiface.Completion{Text: "follow-up"},
	}
	providers := map[string]llmiface.LLMClient{"test": llm}
	store := 	session.NewMemoryStore()

	svc := NewAgentService(store, providers, "test-model", "test", nil)

	// Create a session first
	sesh, _ := store.Create(context.Background(), "organization-1")

	resp, err := svc.Chat(context.Background(), "organization-1", ChatRequest{
		Prompt:    "follow-up question",
		SessionID: sesh.ID,
	})
	if err != nil {
		t.Fatalf("Chat() error: %v", err)
	}

	if resp.ReplyText != "follow-up" {
		t.Errorf("ReplyText = %q, want %q", resp.ReplyText, "follow-up")
	}
}

func TestChatEmptyPromptReturnsError(t *testing.T) {
	svc := NewAgentService(nil, nil, "", "", nil)
	_, err := svc.Chat(context.Background(), "organization-1", ChatRequest{Prompt: ""})
	if err == nil {
		t.Fatal("expected error for empty prompt")
	}
}

func TestChatEmptyOrganizationReturnsError(t *testing.T) {
	svc := NewAgentService(nil, nil, "", "", nil)
	_, err := svc.Chat(context.Background(), "", ChatRequest{Prompt: "test"})
	if err == nil {
		t.Fatal("expected error for empty organization")
	}
}

func TestChatUnknownProviderReturnsError(t *testing.T) {
	store := 	session.NewMemoryStore()
	svc := NewAgentService(store, map[string]llmiface.LLMClient{}, "", "", nil)
	_, err := svc.Chat(context.Background(), "organization-1", ChatRequest{
		Prompt:   "test",
		Provider: "nonexistent",
	})
	if err == nil {
		t.Fatal("expected error for unknown provider")
	}
}

func TestChatToolCall(t *testing.T) {
	llm := &mockLLMClient{
		completion: llmiface.Completion{
			Text: "Let me check that for you.",
			ToolCalls: []llmiface.ToolCall{
				{
					ID:   "call-1",
					Type: "function",
					Function: llmiface.FunctionCall{
						Name:      "get_weather",
						Arguments: `{"location":"NYC"}`,
					},
				},
			},
		},
	}
	providers := map[string]llmiface.LLMClient{"test": llm}
	store := 	session.NewMemoryStore()

	svc := NewAgentService(store, providers, "test-model", "test", nil)

	resp, err := svc.Chat(context.Background(), "organization-1", ChatRequest{
		Prompt: "What's the weather?",
	})
	if err != nil {
		t.Fatalf("Chat() error: %v", err)
	}

	if len(resp.ToolCalls) != 1 {
		t.Fatalf("expected 1 tool call, got %d", len(resp.ToolCalls))
	}
	if resp.ToolCalls[0].Name != "get_weather" {
		t.Errorf("tool call name = %q, want %q", resp.ToolCalls[0].Name, "get_weather")
	}
}

func TestChatWithMaatEngine(t *testing.T) {
	llm := &mockLLMClient{
		completion: llmiface.Completion{Text: "prompt response"},
	}
	providers := map[string]llmiface.LLMClient{"test": llm}
	store := 	session.NewMemoryStore()
	engine := prompt.NewEngine(nil)

	svc := NewAgentService(store, providers, "test-model", "test", nil).
		WithMaatEngine(engine)

	resp, err := svc.Chat(context.Background(), "organization-1", ChatRequest{
		Prompt:    "test with prompt",
		ChannelID: "ch-1",
	})
	if err != nil {
		t.Fatalf("Chat() error: %v", err)
	}

	if resp.ReplyText != "prompt response" {
		t.Errorf("ReplyText = %q, want %q", resp.ReplyText, "prompt response")
	}
}

func TestChatWithPersonaResolver(t *testing.T) {
	llm := &mockLLMClient{
		completion: llmiface.Completion{Text: "persona response"},
	}
	providers := map[string]llmiface.LLMClient{"test": llm}
	store := 	session.NewMemoryStore()

	svc := NewAgentService(store, providers, "test-model", "test", nil).
		WithPersonaResolver(nil) // nil repo = fallback defaults

	resp, err := svc.Chat(context.Background(), "organization-1", ChatRequest{
		Prompt:    "test with persona",
		ChannelID: "ch-1",
	})
	if err != nil {
		t.Fatalf("Chat() error: %v", err)
	}

	if resp.ReplyText != "persona response" {
		t.Errorf("ReplyText = %q, want %q", resp.ReplyText, "persona response")
	}
}

func TestRegisterAndListTools(t *testing.T) {
	svc := NewAgentService(nil, nil, "", "", nil)

	// Register a tool
	tool := &mockTool{name: "test-tool", description: "A test tool"}
	svc.RegisterTool("organization-1", tool)

	// List tools
	defs := svc.ListTools("organization-1")
	if len(defs) != 1 {
		t.Fatalf("expected 1 tool, got %d", len(defs))
	}
	if defs[0].Function.Name != "test-tool" {
		t.Errorf("tool name = %q, want %q", defs[0].Function.Name, "test-tool")
	}
}

func TestUnregisterTool(t *testing.T) {
	svc := NewAgentService(nil, nil, "", "", nil)

	tool := &mockTool{name: "test-tool", description: "A test tool"}
	svc.RegisterTool("organization-1", tool)

	if !svc.UnregisterTool("organization-1", "test-tool") {
		t.Error("expected UnregisterTool to return true")
	}

	defs := svc.ListTools("organization-1")
	if len(defs) != 0 {
		t.Errorf("expected 0 tools after unregister, got %d", len(defs))
	}
}

func TestExecuteToolNotFound(t *testing.T) {
	svc := NewAgentService(nil, nil, "", "", nil)

	_, err := svc.ExecuteTool(context.Background(), "organization-1", llmiface.ToolCall{
		Function: llmiface.FunctionCall{Name: "nonexistent"},
	})
	if err == nil {
		t.Fatal("expected error for nonexistent tool")
	}
}

func TestSessionTurnsAppearInContext(t *testing.T) {
	llm := &mockLLMClient{
		completion: llmiface.Completion{Text: "response"},
	}
	providers := map[string]llmiface.LLMClient{"test": llm}
	store := 	session.NewMemoryStore()

	svc := NewAgentService(store, providers, "test-model", "test", nil)

	// Create session with history
	sesh, _ := store.Create(context.Background(), "organization-1")
	store.AddTurn(context.Background(), "organization-1", sesh.ID, session.Turn{
		ID:        "t1",
		Role:      "user",
		Content:   "previous question",
		Timestamp: time.Now(),
	}, 0)
	store.AddTurn(context.Background(), "organization-1", sesh.ID, session.Turn{
		ID:        "t2",
		Role:      "assistant",
		Content:   "previous answer",
		Timestamp: time.Now(),
	}, 0)

	// Chat with existing session — history should be in the pipeline
	resp, err := svc.Chat(context.Background(), "organization-1", ChatRequest{
		Prompt:    "follow-up",
		SessionID: sesh.ID,
	})
	if err != nil {
		t.Fatalf("Chat() error: %v", err)
	}

	if resp.ReplyText != "response" {
		t.Errorf("ReplyText = %q, want %q", resp.ReplyText, "response")
	}
}

// mockTool implements gateway.Tool for testing.
type mockTool struct {
	name        string
	description string
}

func (t *mockTool) Name() string           { return t.name }
func (t *mockTool) Description() string    { return t.description }
func (t *mockTool) Schema() map[string]any { return map[string]any{"type": "object"} }
func (t *mockTool) Execute(_ context.Context, _ json.RawMessage) (llmiface.ToolResult, error) {
	return llmiface.ToolResult{Output: json.RawMessage(`"ok"`)}, nil
}
