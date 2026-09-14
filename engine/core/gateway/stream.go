package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/urupedev/arandu/v2/domain"
	"github.com/urupedev/arandu/v2/engine/core/jsonutil"
)

// StreamEvent represents a single event from the streaming gateway.
type StreamEvent struct {
	Type    StreamEventType `json:"type"`
	Payload any             `json:"payload,omitempty"`
}

// StreamEventType identifies the kind of streaming event.
type StreamEventType string

const (
	StreamEventTextDelta     StreamEventType = "text_delta"
	StreamEventToolCallStart StreamEventType = "tool_call_start"
	StreamEventToolCallDelta StreamEventType = "tool_call_delta"
	StreamEventToolCallEnd   StreamEventType = "tool_call_end"
	StreamEventToolResult    StreamEventType = "tool_result"
	StreamEventDone          StreamEventType = "done"
	StreamEventError         StreamEventType = "error"
)

// TextDeltaPayload carries incremental text output from the LLM.
type TextDeltaPayload struct {
	Text string `json:"text"`
}

// ToolCallStartPayload signals the start of a new tool call.
type ToolCallStartPayload struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// ToolCallDeltaPayload carries incremental arguments for a tool call.
type ToolCallDeltaPayload struct {
	ID        string `json:"id"`
	Arguments string `json:"arguments"`
}

// ToolCallEndPayload signals a tool call has finished streaming.
type ToolCallEndPayload struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// ToolResultPayload carries the result of a tool execution.
type ToolResultPayload struct {
	ID      string          `json:"id"`
	Name    string          `json:"name"`
	Output  json.RawMessage `json:"output"`
	IsError bool            `json:"is_error,omitempty"`
}

// DonePayload signals the stream has completed.
type DonePayload struct {
	Text         string `json:"text"`
	FinishReason string `json:"finish_reason"`
}

// Error codes for structured error handling.
const (
	ErrCodeLLMFailure    = "llm_failure"
	ErrCodeToolTimeout   = "tool_timeout"
	ErrCodeToolExecution = "tool_execution_error"
	ErrCodeContextCancel = "context_cancelled"
	ErrCodeStreamFailed  = "stream_failed"
)

// ErrorPayload carries an error during streaming.
type ErrorPayload struct {
	Code    string `json:"code,omitempty"`
	Message string `json:"message"`
}

// StreamConfig configures the streaming gateway behavior.
type StreamConfig struct {
	Model        string
	SystemPrompt string
	UserPrompt   interface{}
	Tools        []domain.ToolDefinition
	MaxRounds    int
	RequestOpts  []domain.RequestOptions
	History      []domain.Message // Prior conversation turns for context continuity
}

// ExecuteWithToolsStream runs the agent loop with streaming output. It returns
// a channel that emits StreamEvents as they arrive. The channel is closed when
// the agent finishes or encounters a fatal error.
func (g *Gateway) ExecuteWithToolsStream(
	ctx context.Context,
	executor ToolExecutor,
	cfg StreamConfig,
) <-chan StreamEvent {
	events := make(chan StreamEvent, 64)

	go func() {
		defer close(events)
		g.streamAgentLoop(ctx, executor, cfg, events)
	}()

	return events
}

func (g *Gateway) streamAgentLoop(
	ctx context.Context,
	executor ToolExecutor,
	cfg StreamConfig,
	events chan<- StreamEvent,
) {
	if cfg.MaxRounds <= 0 {
		cfg.MaxRounds = DefaultMaxToolRounds
	}

	executor = g.applyToolMiddleware(executor)

	var requestOpts domain.RequestOptions
	if len(cfg.RequestOpts) > 0 {
		requestOpts = cfg.RequestOpts[0]
	}
	requestOpts.Model = cfg.Model
	requestOpts.Tools = cfg.Tools

	messages := []domain.Message{
		{Role: "system", Content: cfg.SystemPrompt},
	}
	messages = append(messages, cfg.History...)
	messages = append(messages, domain.Message{
		Role:    "user",
		Content: cfg.UserPrompt,
	})

	for round := 0; round < cfg.MaxRounds; round++ {
		if err := ctx.Err(); err != nil {
			emitError(events, ErrCodeContextCancel, fmt.Sprintf("context cancelled: %v", err))
			return
		}

		completion, err := g.llm.CompleteStream(ctx, messages, nil, requestOpts)
		if err != nil {
			emitError(events, ErrCodeLLMFailure, fmt.Sprintf("LLM stream failed (round %d): %v", round, err))
			return
		}

		toolCalls, text := g.consumeStream(ctx, completion, events)

		g.recordUsage(ctx, cfg.Model, domain.Completion{Text: text})

		if len(toolCalls) == 0 {
			sendDone(events, text, "")
			return
		}

		fullToolCalls := reassembleToolCalls(toolCalls)

		messages = append(messages, domain.Message{
			Role:      "assistant",
			Content:   text,
			ToolCalls: fullToolCalls,
		})

		for _, call := range fullToolCalls {
			if err := ctx.Err(); err != nil {
				emitError(events, ErrCodeContextCancel, fmt.Sprintf("context cancelled: %v", err))
				return
			}

			sendToolCallEnd(events, call)

			toolCtx, toolCancel := context.WithTimeout(ctx, DefaultToolTimeout)
			result, execErr := executor.ExecuteTool(toolCtx, domain.ToolCall{
				ID:   call.ID,
				Type: call.Type,
				Function: domain.FunctionCall{
					Name:      call.Function.Name,
					Arguments: call.Function.Arguments,
				},
			})
			toolCancel()

			if execErr != nil {
				result = domain.ToolResult{
					Output:  jsonutil.MarshalOrError(fmt.Sprintf("tool execution error: %s", execErr.Error())),
					IsError: true,
				}
			}

			sendToolResult(events, call, result)

			messages = append(messages, domain.Message{
				Role:       "tool",
				Content:    result.Output,
				ToolCallID: call.ID,
			})
		}

		if len(messages) > g.maxHistoryMessages {
			messages = trimMessages(messages, g.maxHistoryMessages)
		}
	}

	completion, err := g.llm.CompleteStream(ctx, messages, nil, requestOpts)
	if err != nil {
		emitError(events, ErrCodeLLMFailure, fmt.Sprintf("LLM stream failed after max rounds: %v", err))
		return
	}

	toolCalls, text := g.consumeStream(ctx, completion, events)
	g.recordUsage(ctx, cfg.Model, domain.Completion{Text: text})
	sendDone(events, text, "")
	_ = toolCalls
}

func (g *Gateway) consumeStream(
	ctx context.Context,
	streamCh <-chan domain.StreamChunk,
	events chan<- StreamEvent,
) (map[int]*streamToolCallAccum, string) {
	toolCalls := make(map[int]*streamToolCallAccum)
	var textBuilder strings.Builder

	for {
		select {
		case <-ctx.Done():
			return toolCalls, textBuilder.String()
		case chunk, ok := <-streamCh:
			if !ok {
				return toolCalls, textBuilder.String()
			}
			if chunk.Err != nil {
				emitError(events, ErrCodeStreamFailed, fmt.Sprintf("stream read error: %v", chunk.Err))
				return toolCalls, textBuilder.String()
			}
			if chunk.Delta != "" {
				textBuilder.WriteString(chunk.Delta)
				events <- StreamEvent{
					Type:    StreamEventTextDelta,
					Payload: TextDeltaPayload{Text: chunk.Delta},
				}
			}
			for _, tc := range chunk.ToolCalls {
				var acc *streamToolCallAccum
				for _, a := range toolCalls {
					if (tc.ID != "" && a.ID == tc.ID) || (tc.Function.Name != "" && a.Name == tc.Function.Name && tc.ID == "") {
						acc = a
						break
					}
				}
				if acc == nil {
					acc = &streamToolCallAccum{}
					toolCalls[len(toolCalls)] = acc
					events <- StreamEvent{
						Type: StreamEventToolCallStart,
						Payload: ToolCallStartPayload{
							ID:   tc.ID,
							Name: tc.Function.Name,
						},
					}
				}
				if tc.ID != "" {
					acc.ID = tc.ID
				}
				if tc.Function.Name != "" {
					acc.Name = tc.Function.Name
				}
				if tc.Function.Arguments != "" {
					acc.Arguments += tc.Function.Arguments
					events <- StreamEvent{
						Type: StreamEventToolCallDelta,
						Payload: ToolCallDeltaPayload{
							ID:        acc.ID,
							Arguments: tc.Function.Arguments,
						},
					}
				}
			}
		}
	}
}

type streamToolCallAccum struct {
	ID        string
	Name      string
	Arguments string
}

func reassembleToolCalls(accums map[int]*streamToolCallAccum) []domain.ToolCall {
	if len(accums) == 0 {
		return nil
	}
	calls := make([]domain.ToolCall, 0, len(accums))
	for _, acc := range accums {
		calls = append(calls, domain.ToolCall{
			ID:   acc.ID,
			Type: "function",
			Function: domain.FunctionCall{
				Name:      acc.Name,
				Arguments: acc.Arguments,
			},
		})
	}
	return calls
}

func sendToolCallEnd(events chan<- StreamEvent, call domain.ToolCall) {
	events <- StreamEvent{
		Type: StreamEventToolCallEnd,
		Payload: ToolCallEndPayload{
			ID:        call.ID,
			Name:      call.Function.Name,
			Arguments: call.Function.Arguments,
		},
	}
}

func sendToolResult(events chan<- StreamEvent, call domain.ToolCall, result domain.ToolResult) {
	events <- StreamEvent{
		Type: StreamEventToolResult,
		Payload: ToolResultPayload{
			ID:      call.ID,
			Name:    call.Function.Name,
			Output:  result.Output,
			IsError: result.IsError,
		},
	}
}

func sendDone(events chan<- StreamEvent, text, finishReason string) {
	events <- StreamEvent{
		Type: StreamEventDone,
		Payload: DonePayload{
			Text:         text,
			FinishReason: finishReason,
		},
	}
}

func emitError(events chan<- StreamEvent, code, msg string) {
	events <- StreamEvent{
		Type:    StreamEventError,
		Payload: ErrorPayload{Code: code, Message: msg},
	}
}
