package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/aleconstancio/talos/engine/providers/llmiface"
)

type streamingMockLLM struct {
	mu      sync.Mutex
	chunks  [][]llmiface.StreamChunk
	callIdx int
}

func (m *streamingMockLLM) Complete(ctx context.Context, messages []llmiface.Message, stop []string, opts llmiface.RequestOptions) (llmiface.Completion, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.callIdx >= len(m.chunks) {
		return llmiface.Completion{}, nil
	}
	m.callIdx++
	return llmiface.Completion{}, nil
}

func (m *streamingMockLLM) CompleteStream(ctx context.Context, messages []llmiface.Message, stop []string, opts llmiface.RequestOptions) (<-chan llmiface.StreamChunk, error) {
	m.mu.Lock()
	if m.callIdx >= len(m.chunks) {
		m.mu.Unlock()
		ch := make(chan llmiface.StreamChunk)
		close(ch)
		return ch, nil
	}
	chunkList := m.chunks[m.callIdx]
	m.callIdx++
	m.mu.Unlock()

	ch := make(chan llmiface.StreamChunk, 32)
	go func() {
		defer close(ch)
		for _, c := range chunkList {
			select {
			case ch <- c:
			case <-ctx.Done():
				return
			}
		}
	}()
	return ch, nil
}

func (m *streamingMockLLM) callCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.callIdx
}

func collectStreamEvents(ch <-chan StreamEvent) []StreamEvent {
	var events []StreamEvent
	for e := range ch {
		events = append(events, e)
	}
	return events
}

func TestExecuteWithToolsStream_DirectAnswer(t *testing.T) {
	llm := &streamingMockLLM{
		chunks: [][]llmiface.StreamChunk{
			{
				{Delta: "Hello"},
				{Delta: " world"},
				{FinishReason: "stop"},
			},
		},
	}
	gw := NewGateway(llm)
	cfg := StreamConfig{
		Model:        "test-model",
		SystemPrompt: "You are helpful.",
		UserPrompt:   "Say hello",
		MaxRounds:    3,
	}

	events := collectStreamEvents(gw.ExecuteWithToolsStream(context.Background(), nil, cfg))

	textEvents := filterType(events, StreamEventTextDelta)
	if len(textEvents) != 2 {
		t.Fatalf("expected 2 text delta events, got %d", len(textEvents))
	}

	delta1 := textEvents[0].Payload.(TextDeltaPayload)
	if delta1.Text != "Hello" {
		t.Errorf("expected 'Hello', got %q", delta1.Text)
	}
	delta2 := textEvents[1].Payload.(TextDeltaPayload)
	if delta2.Text != " world" {
		t.Errorf("expected ' world', got %q", delta2.Text)
	}

	doneEvents := filterType(events, StreamEventDone)
	if len(doneEvents) != 1 {
		t.Fatalf("expected 1 done event, got %d", len(doneEvents))
	}

	done := doneEvents[0].Payload.(DonePayload)
	if done.Text != "Hello world" {
		t.Errorf("expected combined text 'Hello world', got %q", done.Text)
	}
}

func TestExecuteWithToolsStream_WithToolCalls(t *testing.T) {
	llm := &streamingMockLLM{
		chunks: [][]llmiface.StreamChunk{
			{
				{Delta: "Let me search"},
				{ToolCalls: []llmiface.ToolCall{{ID: "call_1", Function: llmiface.FunctionCall{Name: "search"}}}},
				{ToolCalls: []llmiface.ToolCall{{ID: "call_1", Function: llmiface.FunctionCall{Arguments: `{"q"`}}}},
				{ToolCalls: []llmiface.ToolCall{{ID: "call_1", Function: llmiface.FunctionCall{Arguments: `:"hi"}`}}}},
				{FinishReason: "tool_calls"},
			},
			{
				{Delta: "Found results"},
				{FinishReason: "stop"},
			},
		},
	}
	executor := &mockExecutor{}
	gw := NewGateway(llm)
	cfg := StreamConfig{
		Model: "test-model",
		Tools: []llmiface.ToolDefinition{
			{Type: "function", Function: llmiface.Function{Name: "search", Description: "Search"}},
		},
		MaxRounds: 3,
	}

	events := collectStreamEvents(gw.ExecuteWithToolsStream(context.Background(), executor, cfg))

	startEvents := filterType(events, StreamEventToolCallStart)
	if len(startEvents) != 1 {
		t.Fatalf("expected 1 tool call start, got %d", len(startEvents))
	}
	start := startEvents[0].Payload.(ToolCallStartPayload)
	if start.Name != "search" {
		t.Errorf("expected tool name 'search', got %q", start.Name)
	}

	deltaEvents := filterType(events, StreamEventToolCallDelta)
	if len(deltaEvents) != 2 {
		t.Fatalf("expected 2 tool call deltas, got %d", len(deltaEvents))
	}

	endEvents := filterType(events, StreamEventToolCallEnd)
	if len(endEvents) != 1 {
		t.Fatalf("expected 1 tool call end, got %d", len(endEvents))
	}

	resultEvents := filterType(events, StreamEventToolResult)
	if len(resultEvents) != 1 {
		t.Fatalf("expected 1 tool result, got %d", len(resultEvents))
	}
	result := resultEvents[0].Payload.(ToolResultPayload)
	if result.Name != "search" {
		t.Errorf("expected tool result name 'search', got %q", result.Name)
	}

	doneEvents := filterType(events, StreamEventDone)
	if len(doneEvents) != 1 {
		t.Fatalf("expected 1 done event, got %d", len(doneEvents))
	}
	done := doneEvents[0].Payload.(DonePayload)
	if done.Text != "Found results" {
		t.Errorf("expected final text 'Found results', got %q", done.Text)
	}

	if executor.callCount() != 1 {
		t.Errorf("expected 1 tool call, got %d", executor.callCount())
	}
}

func TestExecuteWithToolsStream_ContextCancellation(t *testing.T) {
	llm := &streamingMockLLM{
		chunks: [][]llmiface.StreamChunk{
			{{Delta: "working"}},
		},
	}
	gw := NewGateway(llm)
	cfg := StreamConfig{Model: "test", MaxRounds: 3}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	events := collectStreamEvents(gw.ExecuteWithToolsStream(ctx, nil, cfg))

	errorEvents := filterType(events, StreamEventError)
	if len(errorEvents) == 0 {
		t.Fatal("expected error event from cancelled context")
	}
}

func TestExecuteWithToolsStream_ToolError(t *testing.T) {
	llm := &streamingMockLLM{
		chunks: [][]llmiface.StreamChunk{
			{
				{ToolCalls: []llmiface.ToolCall{{ID: "c1", Function: llmiface.FunctionCall{Name: "fail_tool", Arguments: "{}"}}}},
				{FinishReason: "tool_calls"},
			},
			{
				{Delta: "Recovered", FinishReason: "stop"},
			},
		},
	}
	executor := &mockExecutor{err: errors.New("tool broke")}
	gw := NewGateway(llm)
	cfg := StreamConfig{Model: "test", MaxRounds: 3}

	events := collectStreamEvents(gw.ExecuteWithToolsStream(context.Background(), executor, cfg))

	resultEvents := filterType(events, StreamEventToolResult)
	if len(resultEvents) != 1 {
		t.Fatalf("expected 1 tool result, got %d", len(resultEvents))
	}
	result := resultEvents[0].Payload.(ToolResultPayload)
	if !result.IsError {
		t.Error("expected tool result to be an error")
	}

	doneEvents := filterType(events, StreamEventDone)
	if len(doneEvents) != 1 {
		t.Fatalf("expected 1 done, got %d", len(doneEvents))
	}
}

func TestExecuteWithToolsStream_MultiRound(t *testing.T) {
	llm := &streamingMockLLM{
		chunks: [][]llmiface.StreamChunk{
			{
				{ToolCalls: []llmiface.ToolCall{{ID: "c1", Function: llmiface.FunctionCall{Name: "tool1", Arguments: "{}"}}}},
				{FinishReason: "tool_calls"},
			},
			{
				{ToolCalls: []llmiface.ToolCall{{ID: "c2", Function: llmiface.FunctionCall{Name: "tool2", Arguments: "{}"}}}},
				{FinishReason: "tool_calls"},
			},
			{
				{Delta: "Done", FinishReason: "stop"},
			},
		},
	}
	executor := &mockExecutor{}
	gw := NewGateway(llm)
	cfg := StreamConfig{Model: "test", MaxRounds: 5}

	events := collectStreamEvents(gw.ExecuteWithToolsStream(context.Background(), executor, cfg))

	if executor.callCount() != 2 {
		t.Errorf("expected 2 tool calls, got %d", executor.callCount())
	}

	resultEvents := filterType(events, StreamEventToolResult)
	if len(resultEvents) != 2 {
		t.Fatalf("expected 2 tool results, got %d", len(resultEvents))
	}

	doneEvents := filterType(events, StreamEventDone)
	if len(doneEvents) != 1 {
		t.Fatalf("expected 1 done, got %d", len(doneEvents))
	}
}

func TestExecuteWithToolsStream_DoneHasFullText(t *testing.T) {
	llm := &streamingMockLLM{
		chunks: [][]llmiface.StreamChunk{
			{
				{Delta: "Part1"},
				{Delta: "Part2"},
				{Delta: "Part3"},
				{FinishReason: "stop"},
			},
		},
	}
	gw := NewGateway(llm)
	cfg := StreamConfig{Model: "test", MaxRounds: 3}

	events := collectStreamEvents(gw.ExecuteWithToolsStream(context.Background(), nil, cfg))

	doneEvents := filterType(events, StreamEventDone)
	if len(doneEvents) != 1 {
		t.Fatalf("expected 1 done, got %d", len(doneEvents))
	}
	done := doneEvents[0].Payload.(DonePayload)
	expected := "Part1Part2Part3"
	if done.Text != expected {
		t.Errorf("expected done text %q, got %q", expected, done.Text)
	}
}

func TestExecuteWithToolsStream_NilTools(t *testing.T) {
	llm := &streamingMockLLM{
		chunks: [][]llmiface.StreamChunk{
			{{Delta: "Simple answer", FinishReason: "stop"}},
		},
	}
	gw := NewGateway(llm)
	cfg := StreamConfig{Model: "test", MaxRounds: 3}

	events := collectStreamEvents(gw.ExecuteWithToolsStream(context.Background(), nil, cfg))

	doneEvents := filterType(events, StreamEventDone)
	if len(doneEvents) != 1 {
		t.Fatalf("expected 1 done, got %d", len(doneEvents))
	}
}

func TestExecuteWithToolsStream_ToolExecutionTimeout(t *testing.T) {
	llm := &streamingMockLLM{
		chunks: [][]llmiface.StreamChunk{
			{
				{ToolCalls: []llmiface.ToolCall{{ID: "c1", Function: llmiface.FunctionCall{Name: "slow", Arguments: "{}"}}}},
				{FinishReason: "tool_calls"},
			},
			{
				{Delta: "After timeout", FinishReason: "stop"},
			},
		},
	}

	slowExecutor := &slowExecutor{delay: 60 * time.Second}
	gw := NewGateway(llm)
	cfg := StreamConfig{Model: "test", MaxRounds: 3}

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	events := collectStreamEvents(gw.ExecuteWithToolsStream(ctx, slowExecutor, cfg))

	errorEvents := filterType(events, StreamEventError)
	doneEvents := filterType(events, StreamEventDone)
	if len(errorEvents) == 0 && len(doneEvents) == 0 {
		t.Error("expected either error or done event")
	}
}

type slowExecutor struct {
	delay time.Duration
}

func (s *slowExecutor) ExecuteTool(ctx context.Context, call llmiface.ToolCall) (llmiface.ToolResult, error) {
	select {
	case <-time.After(s.delay):
		output, _ := json.Marshal("done")
		return llmiface.ToolResult{Output: output}, nil
	case <-ctx.Done():
		return llmiface.ToolResult{}, ctx.Err()
	}
}

func filterType(events []StreamEvent, eventType StreamEventType) []StreamEvent {
	var filtered []StreamEvent
	for _, e := range events {
		if e.Type == eventType {
			filtered = append(filtered, e)
		}
	}
	return filtered
}
