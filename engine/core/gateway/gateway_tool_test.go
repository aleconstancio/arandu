package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"

	"github.com/aleconstancio/arandu/v2/domain"
)

type mockLLMClient struct {
	mu        sync.Mutex
	responses []domain.Completion
	calls     int
}

func (m *mockLLMClient) Complete(ctx context.Context, messages []domain.Message, stop []string, opts domain.RequestOptions) (domain.Completion, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.calls >= len(m.responses) {
		return domain.Completion{}, errors.New("no more mock responses")
	}
	resp := m.responses[m.calls]
	m.calls++
	return resp, nil
}

func (m *mockLLMClient) CompleteStream(ctx context.Context, messages []domain.Message, stop []string, opts domain.RequestOptions) (<-chan domain.StreamChunk, error) {
	ch := make(chan domain.StreamChunk, 1)
	defer close(ch)
	resp, err := m.Complete(ctx, messages, stop, opts)
	if err != nil {
		ch <- domain.StreamChunk{Err: err}
		return ch, nil
	}
	ch <- domain.StreamChunk{Delta: resp.Text, FinishReason: resp.FinishReason}
	return ch, nil
}

func (m *mockLLMClient) callCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.calls
}

type mockExecutor struct {
	mu    sync.Mutex
	calls []domain.ToolCall
	err   error
}

func (m *mockExecutor) ExecuteTool(ctx context.Context, call domain.ToolCall) (domain.ToolResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.calls = append(m.calls, call)
	if m.err != nil {
		return domain.ToolResult{}, m.err
	}
	output, _ := json.Marshal(map[string]any{"result": "ok"})
	return domain.ToolResult{Output: output}, nil
}

func (m *mockExecutor) callCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.calls)
}

func TestExecuteWithTools(t *testing.T) {
	llm := &mockLLMClient{
		responses: []domain.Completion{
			{
				ToolCalls: []domain.ToolCall{
					{
						ID:   "call_1",
						Type: "function",
						Function: domain.FunctionCall{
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

	tools := []domain.ToolDefinition{
		{
			Type: "function",
			Function: domain.Function{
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
		responses: []domain.Completion{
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
		responses: []domain.Completion{
			{ToolCalls: []domain.ToolCall{{ID: "c1", Type: "function", Function: domain.FunctionCall{Name: "tool1", Arguments: "{}"}}}},
			{ToolCalls: []domain.ToolCall{{ID: "c2", Type: "function", Function: domain.FunctionCall{Name: "tool1", Arguments: "{}"}}}},
			{Text: "Final answer.", FinishReason: "stop"},
		},
	}
	executor := &mockExecutor{}
	gw := NewGateway(llm)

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

	if llm.callCount() != 3 {
		t.Errorf("expected 3 LLM calls, got %d", llm.callCount())
	}
	if completion.Text == "" {
		t.Error("expected non-empty text from final call")
	}
}

func TestExecuteWithToolsErrorRecovery(t *testing.T) {
	llm := &mockLLMClient{
		responses: []domain.Completion{
			{ToolCalls: []domain.ToolCall{{ID: "c1", Type: "function", Function: domain.FunctionCall{Name: "tool1", Arguments: "{}"}}}},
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
		responses: []domain.Completion{
			{ToolCalls: []domain.ToolCall{{ID: "c1", Type: "function", Function: domain.FunctionCall{Name: "tool1", Arguments: "{}"}}}},
		},
	}
	executor := &mockExecutor{}
	gw := NewGateway(llm)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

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
	llm := &mockLLMClient{
		responses: []domain.Completion{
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
		0,
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestExecuteWithToolsLLMFailure(t *testing.T) {
	llm := &mockLLMClient{
		responses: []domain.Completion{},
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
