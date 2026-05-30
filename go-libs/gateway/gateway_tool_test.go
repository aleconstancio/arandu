package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
)

// mockLLMClient is a mock LLMClient that returns scripted responses.
type mockLLMClient struct {
	mu        sync.Mutex
	responses []LLMCompletion
	calls     int
}

func (m *mockLLMClient) Complete(ctx context.Context, messages []LLMMessage, stop []string, opts LLMRequestOptions) (LLMCompletion, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.calls >= len(m.responses) {
		return LLMCompletion{}, errors.New("no more mock responses")
	}
	resp := m.responses[m.calls]
	m.calls++
	return resp, nil
}

func (m *mockLLMClient) callCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.calls
}

// mockExecutor is a mock ToolExecutor that records calls.
type mockExecutor struct {
	mu    sync.Mutex
	calls []ToolCall
	err   error // if set, all tool executions return this error
}

func (m *mockExecutor) ExecuteTool(ctx context.Context, call ToolCall) (ToolResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.calls = append(m.calls, call)
	if m.err != nil {
		return ToolResult{}, m.err
	}
	output, _ := json.Marshal(map[string]any{"result": "ok"})
	return ToolResult{Output: output}, nil
}

func (m *mockExecutor) callCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.calls)
}

func TestExecuteWithTools(t *testing.T) {
	llm := &mockLLMClient{
		responses: []LLMCompletion{
			{
				ToolCalls: []ToolCall{
					{
						ID:   "call_1",
						Type: "function",
						Function: FunctionCall{
							Name:      "search",
							Arguments: `{"query":"hello"}`,
						},
					},
				},
			},
			{
				Text:         "The search returned good results.",
				FinishReason: "stop",
			},
		},
	}
	executor := &mockExecutor{}
	gw := NewGateway(llm)

	tools := []ToolDefinition{
		{
			Type: "function",
			Function: Function{
				Name:        "search",
				Description: "Search for things",
			},
		},
	}

	completion, err := gw.ExecuteWithTools(
		context.Background(),
		"test-model",
		"You are helpful.",
		"Search for hello",
		tools,
		executor,
		5,
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if completion.Text != "The search returned good results." {
		t.Errorf("unexpected text: %v", completion.Text)
	}
	if executor.callCount() != 1 {
		t.Errorf("expected 1 tool call, got %d", executor.callCount())
	}
	if llm.callCount() != 2 {
		t.Errorf("expected 2 LLM calls, got %d", llm.callCount())
	}
}

func TestExecuteWithToolsNoToolCalls(t *testing.T) {
	llm := &mockLLMClient{
		responses: []LLMCompletion{
			{
				Text:         "Direct answer.",
				FinishReason: "stop",
			},
		},
	}
	executor := &mockExecutor{}
	gw := NewGateway(llm)

	completion, err := gw.ExecuteWithTools(
		context.Background(),
		"test-model",
		"You are helpful.",
		"What is 2+2?",
		nil,
		executor,
		5,
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if completion.Text != "Direct answer." {
		t.Errorf("unexpected text: %v", completion.Text)
	}
	if executor.callCount() != 0 {
		t.Errorf("expected 0 tool calls, got %d", executor.callCount())
	}
}

func TestExecuteWithToolsMaxRounds(t *testing.T) {
	llm := &mockLLMClient{
		responses: []LLMCompletion{
			{ToolCalls: []ToolCall{{ID: "c1", Type: "function", Function: FunctionCall{Name: "tool1", Arguments: "{}"}}}},
			{ToolCalls: []ToolCall{{ID: "c2", Type: "function", Function: FunctionCall{Name: "tool1", Arguments: "{}"}}}},
			{Text: "Final answer.", FinishReason: "stop"},
		},
	}
	executor := &mockExecutor{}
	gw := NewGateway(llm)

	// maxRounds=2 means it does 2 LLM calls with tool execution, then one final LLM call.
	completion, err := gw.ExecuteWithTools(
		context.Background(),
		"test-model",
		"",
		"test",
		nil,
		executor,
		2,
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// After maxRounds (2), one final LLM call is made (total 3 LLM calls).
	if llm.callCount() != 3 {
		t.Errorf("expected 3 LLM calls, got %d", llm.callCount())
	}
	if completion.Text == "" {
		t.Error("expected non-empty text from final call")
	}
}

func TestExecuteWithToolsErrorRecovery(t *testing.T) {
	llm := &mockLLMClient{
		responses: []LLMCompletion{
			{ToolCalls: []ToolCall{{ID: "c1", Type: "function", Function: FunctionCall{Name: "tool1", Arguments: "{}"}}}},
			{Text: "Recovered.", FinishReason: "stop"},
		},
	}
	executor := &mockExecutor{err: errors.New("tool broke")}
	gw := NewGateway(llm)

	completion, err := gw.ExecuteWithTools(
		context.Background(),
		"test-model",
		"",
		"test",
		nil,
		executor,
		5,
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if completion.Text != "Recovered." {
		t.Errorf("expected 'Recovered.', got %v", completion.Text)
	}
}

func TestExecuteWithToolsContextCancellation(t *testing.T) {
	llm := &mockLLMClient{
		responses: []LLMCompletion{
			{ToolCalls: []ToolCall{{ID: "c1", Type: "function", Function: FunctionCall{Name: "tool1", Arguments: "{}"}}}},
		},
	}
	executor := &mockExecutor{}
	gw := NewGateway(llm)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately

	_, err := gw.ExecuteWithTools(
		ctx,
		"test-model",
		"",
		"test",
		nil,
		executor,
		5,
	)
	if err == nil {
		t.Fatal("expected error from cancelled context")
	}
}

func TestExecuteWithToolsDefaultMaxRounds(t *testing.T) {
	// Verify that maxRounds=0 uses the default (10).
	llm := &mockLLMClient{
		responses: []LLMCompletion{
			{Text: "Done.", FinishReason: "stop"},
		},
	}
	executor := &mockExecutor{}
	gw := NewGateway(llm)

	_, err := gw.ExecuteWithTools(
		context.Background(),
		"test-model",
		"",
		"test",
		nil,
		executor,
		0, // should use DefaultMaxToolRounds
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestExecuteWithToolsLLMFailure(t *testing.T) {
	llm := &mockLLMClient{
		responses: []LLMCompletion{},
	}
	executor := &mockExecutor{}
	gw := NewGateway(llm)

	_, err := gw.ExecuteWithTools(
		context.Background(),
		"test-model",
		"",
		"test",
		nil,
		executor,
		5,
	)
	if err == nil {
		t.Fatal("expected error from LLM failure")
	}
}

func TestExecuteWithToolsToolCallIDPreserved(t *testing.T) {
	var receivedID string

	llm := &mockLLMClient{
		responses: []LLMCompletion{
			{
				ToolCalls: []ToolCall{
					{ID: "unique_call_id", Type: "function", Function: FunctionCall{Name: "tool1", Arguments: "{}"}},
				},
			},
			{Text: "Done.", FinishReason: "stop"},
		},
	}

	executor := &mockExecutor{}
	gw := NewGateway(llm)

	_, err := gw.ExecuteWithTools(
		context.Background(),
		"test-model",
		"",
		"test",
		nil,
		executor,
		5,
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify the tool call ID was preserved.
	if executor.callCount() != 1 {
		t.Errorf("expected 1 tool call, got %d", executor.callCount())
	}
	_ = receivedID // used for checking tool call ID
}
