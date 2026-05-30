package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

const (
	// DefaultMaxToolRounds is the default maximum number of tool execution rounds.
	DefaultMaxToolRounds = 10
	// DefaultToolTimeout is the default timeout per individual tool execution.
	DefaultToolTimeout = 30 * time.Second
)

// ToolExecutor executes a tool call.
type ToolExecutor interface {
	ExecuteTool(ctx context.Context, call ToolCall) (ToolResult, error)
}

// Gateway is the core cognitive engine that executes structured LLM calls.
type Gateway struct {
	llm LLMClient
}

// NewGateway creates a gateway with the given LLM client.
func NewGateway(llmClient LLMClient) *Gateway {
	return &Gateway{llm: llmClient}
}

// ExecuteStructured runs a structured LLM call with a JSON schema.
func (g *Gateway) ExecuteStructured(
	ctx context.Context,
	model string,
	systemPrompt string,
	userPrompt interface{},
	schema interface{},
	opts ...LLMRequestOptions,
) (LLMCompletion, error) {
	var requestOpts LLMRequestOptions
	if len(opts) > 0 {
		requestOpts = opts[0]
	}
	requestOpts.Model = model
	requestOpts.ResponseMimeType = "application/json"
	requestOpts.ResponseSchema = schema

	messages := []LLMMessage{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: userPrompt},
	}

	return g.llm.Complete(ctx, messages, nil, requestOpts)
}

// ExecuteWithTools runs an LLM call with a tool execution loop.
// The loop calls the LLM, executes any tool calls in the response, appends
// the results as tool messages, and re-calls the LLM until the LLM returns
// only text or the maximum number of rounds is reached.
func (g *Gateway) ExecuteWithTools(
	ctx context.Context,
	model string,
	systemPrompt string,
	userPrompt interface{},
	tools []ToolDefinition,
	executor ToolExecutor,
	maxRounds int,
	opts ...LLMRequestOptions,
) (LLMCompletion, error) {
	if maxRounds <= 0 {
		maxRounds = DefaultMaxToolRounds
	}

	var requestOpts LLMRequestOptions
	if len(opts) > 0 {
		requestOpts = opts[0]
	}
	requestOpts.Model = model
	requestOpts.Tools = tools

	messages := []LLMMessage{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: userPrompt},
	}

	for round := 0; round < maxRounds; round++ {
		if err := ctx.Err(); err != nil {
			return LLMCompletion{}, fmt.Errorf("context cancelled before LLM call: %w", err)
		}

		completion, err := g.llm.Complete(ctx, messages, nil, requestOpts)
		if err != nil {
			return LLMCompletion{}, fmt.Errorf("LLM call failed (round %d): %w", round, err)
		}

		if len(completion.ToolCalls) == 0 {
			return completion, nil
		}

		// Append the assistant message with tool calls.
		messages = append(messages, LLMMessage{
			Role:      "assistant",
			Content:   completion.Text,
			ToolCalls: completion.ToolCalls,
		})

	// Execute each tool call with a per-tool timeout.
	for _, call := range completion.ToolCalls {
		if err := ctx.Err(); err != nil {
			return LLMCompletion{}, fmt.Errorf("context cancelled before tool execution: %w", err)
		}

		toolCtx, toolCancel := context.WithTimeout(ctx, DefaultToolTimeout)
		result, execErr := executor.ExecuteTool(toolCtx, call)
		toolCancel()

		if execErr != nil {
				result = ToolResult{
					Output:  mustMarshal(fmt.Sprintf("tool execution error: %s", execErr.Error())),
					IsError: true,
				}
			}

			messages = append(messages, LLMMessage{
				Role:       "tool",
				Content:    result.Output,
				ToolCallID: call.ID,
			})
		}
	}

	// Return the last completion if max rounds reached.
	completion, err := g.llm.Complete(ctx, messages, nil, requestOpts)
	if err != nil {
		return LLMCompletion{}, fmt.Errorf("LLM call failed after max rounds: %w", err)
	}
	return completion, nil
}

// ParseGateResponse parses the raw JSON string into a GateResponse.
func ParseGateResponse(raw string) (*GateResponse, error) {
	var resp GateResponse
	if err := json.Unmarshal([]byte(raw), &resp); err != nil {
		return nil, fmt.Errorf("failed to parse gate response: %w", err)
	}
	return &resp, nil
}

// ParseReplyResponse parses the raw JSON string into a ReplyResponse.
func ParseReplyResponse(raw string) (*ReplyResponse, error) {
	var resp ReplyResponse
	if err := json.Unmarshal([]byte(raw), &resp); err != nil {
		return nil, fmt.Errorf("failed to parse reply response: %w", err)
	}
	return &resp, nil
}
