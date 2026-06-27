package gateway

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aleconstancio/talos/domain"
	"github.com/aleconstancio/talos/engine/providers/llmiface"
)

// StreamEvent represents a single event from the streaming gateway.
type StreamEvent struct {
	Type    StreamEventType      `json:"type"`
	Payload any                  `json:"payload,omitempty"`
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
	ID       string `json:"id"`
	Name     string `json:"name"`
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
	ID       string          `json:"id"`
	Name     string          `json:"name"`
	Output   json.RawMessage `json:"output"`
	IsError  bool            `json:"is_error,omitempty"`
}

// DonePayload signals the stream has completed.
type DonePayload struct {
	Text         string `json:"text"`
	FinishReason string `json:"finish_reason"`
}

// ErrorPayload carries an error during streaming.
type ErrorPayload struct {
	Message string `json:"message"`
}

// StreamConfig configures the streaming gateway behavior.
type StreamConfig struct {
	Model        string
	SystemPrompt string
	UserPrompt   interface{}
	Tools        []llmiface.ToolDefinition
	MaxRounds    int
	RequestOpts  []llmiface.RequestOptions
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

	var requestOpts llmiface.RequestOptions
	if len(cfg.RequestOpts) > 0 {
		requestOpts = cfg.RequestOpts[0]
	}
	requestOpts.Model = cfg.Model
	requestOpts.Tools = cfg.Tools

	messages := []llmiface.Message{
		{Role: "system", Content: cfg.SystemPrompt},
		{Role: "user", Content: cfg.UserPrompt},
	}

	for round := 0; round < cfg.MaxRounds; round++ {
		if err := ctx.Err(); err != nil {
			emitError(events, fmt.Sprintf("context cancelled: %v", err))
			return
		}

		completion, err := g.llm.CompleteStream(ctx, messages, nil, requestOpts)
		if err != nil {
			emitError(events, fmt.Sprintf("LLM stream failed (round %d): %v", round, err))
			return
		}

		toolCalls, text := g.consumeStream(ctx, completion, events)

		g.recordUsage(ctx, cfg.Model, llmiface.Completion{Text: text})

		if len(toolCalls) == 0 {
			sendDone(events, text, "")
			return
		}

		// Reassemble full tool calls from streamed deltas
		fullToolCalls := reassembleToolCalls(toolCalls)

		messages = append(messages, llmiface.Message{
			Role:      "assistant",
			Content:   text,
			ToolCalls: fullToolCalls,
		})

		for _, call := range fullToolCalls {
			if err := ctx.Err(); err != nil {
				emitError(events, fmt.Sprintf("context cancelled: %v", err))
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
					Content: marshalOrError(fmt.Sprintf("tool execution error: %s", execErr.Error())),
					IsError: true,
				}
			}

			sendToolResult(events, call, llmiface.ToolResult{
				Output:  result.Content.(json.RawMessage),
				IsError: result.IsError,
			})

			messages = append(messages, llmiface.Message{
				Role:       "tool",
				Content:    result.Content,
				ToolCallID: call.ID,
			})
		}

		if len(messages) > g.maxHistoryMessages {
			messages = trimMessages(messages, g.maxHistoryMessages)
		}
	}

	completion, err := g.llm.CompleteStream(ctx, messages, nil, requestOpts)
	if err != nil {
		emitError(events, fmt.Sprintf("LLM stream failed after max rounds: %v", err))
		return
	}

	toolCalls, text := g.consumeStream(ctx, completion, events)
	g.recordUsage(ctx, cfg.Model, llmiface.Completion{Text: text})
	sendDone(events, text, "")
	_ = toolCalls // final round, tool calls ignored
}

func (g *Gateway) consumeStream(
	ctx context.Context,
	streamCh <-chan llmiface.StreamChunk,
	events chan<- StreamEvent,
) (map[int]*streamToolCallAccum, string) {
	toolCalls := make(map[int]*streamToolCallAccum)
	var text string

	for {
		select {
		case <-ctx.Done():
			return toolCalls, text
		case chunk, ok := <-streamCh:
			if !ok {
				return toolCalls, text
			}
			if chunk.Err != nil {
				emitError(events, fmt.Sprintf("stream read error: %v", chunk.Err))
				return toolCalls, text
			}
			if chunk.Delta != "" {
				text += chunk.Delta
				events <- StreamEvent{
					Type:    StreamEventTextDelta,
					Payload: TextDeltaPayload{Text: chunk.Delta},
				}
			}
		for _, tc := range chunk.ToolCalls {
			// Find or create accumulator by matching on ID or name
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

func reassembleToolCalls(accums map[int]*streamToolCallAccum) []llmiface.ToolCall {
	if len(accums) == 0 {
		return nil
	}
	calls := make([]llmiface.ToolCall, 0, len(accums))
	for _, acc := range accums {
		calls = append(calls, llmiface.ToolCall{
			ID:   acc.ID,
			Type: "function",
			Function: llmiface.FunctionCall{
				Name:      acc.Name,
				Arguments: acc.Arguments,
			},
		})
	}
	return calls
}

func sendToolCallEnd(events chan<- StreamEvent, call llmiface.ToolCall) {
	events <- StreamEvent{
		Type: StreamEventToolCallEnd,
		Payload: ToolCallEndPayload{
			ID:        call.ID,
			Name:      call.Function.Name,
			Arguments: call.Function.Arguments,
		},
	}
}

func sendToolResult(events chan<- StreamEvent, call llmiface.ToolCall, result llmiface.ToolResult) {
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

func emitError(events chan<- StreamEvent, msg string) {
	events <- StreamEvent{
		Type:    StreamEventError,
		Payload: ErrorPayload{Message: msg},
	}
}
