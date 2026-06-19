// Package gateway provides an LLM interaction gateway with tool-calling support.
// It includes a Gateway struct for structured output and multi-round tool execution,
// a type-safe FuncTool system, and a DefaultToolRegistry for tool management.
package gateway

import (
	"context"
	"fmt"
	"time"

	"github.com/aleconstancio/thoth/providers/llmiface"
)

const (
	DefaultMaxToolRounds    = 10
	DefaultMaxHistoryMessages = 50
	DefaultToolTimeout      = 30 * time.Second
)

type ToolExecutor interface {
	ExecuteTool(ctx context.Context, call llmiface.ToolCall) (llmiface.ToolResult, error)
}

type ToolProvider interface {
	ToolExecutor
	ListTools() []llmiface.ToolDefinition
}

type GatewayOption func(*Gateway)

func WithMaxHistory(n int) GatewayOption {
	return func(g *Gateway) {
		g.maxHistoryMessages = n
	}
}

type Gateway struct {
	llm                llmiface.LLMClient
	maxHistoryMessages int
}

func NewGateway(llmClient llmiface.LLMClient, opts ...GatewayOption) *Gateway {
	g := &Gateway{
		llm:                llmClient,
		maxHistoryMessages: DefaultMaxHistoryMessages,
	}
	for _, opt := range opts {
		opt(g)
	}
	return g
}

func (g *Gateway) ExecuteStructured(
	ctx context.Context,
	model string,
	systemPrompt string,
	userPrompt interface{},
	schema interface{},
	opts ...llmiface.RequestOptions,
) (llmiface.Completion, error) {
	var requestOpts llmiface.RequestOptions
	if len(opts) > 0 {
		requestOpts = opts[0]
	}
	requestOpts.Model = model
	requestOpts.ResponseMimeType = "application/json"
	requestOpts.ResponseSchema = schema

	messages := []llmiface.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: userPrompt},
	}

	return g.llm.Complete(ctx, messages, nil, requestOpts)
}

func (g *Gateway) ExecuteWithTools(
	ctx context.Context,
	model string,
	systemPrompt string,
	userPrompt interface{},
	tools []llmiface.ToolDefinition,
	executor ToolExecutor,
	maxRounds int,
	opts ...llmiface.RequestOptions,
) (llmiface.Completion, error) {
	if maxRounds <= 0 {
		maxRounds = DefaultMaxToolRounds
	}

	var requestOpts llmiface.RequestOptions
	if len(opts) > 0 {
		requestOpts = opts[0]
	}
	requestOpts.Model = model
	requestOpts.Tools = tools

	messages := []llmiface.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: userPrompt},
	}

	for round := 0; round < maxRounds; round++ {
		if err := ctx.Err(); err != nil {
			return llmiface.Completion{}, fmt.Errorf("context cancelled before LLM call: %w", err)
		}

		completion, err := g.llm.Complete(ctx, messages, nil, requestOpts)
		if err != nil {
			return llmiface.Completion{}, fmt.Errorf("LLM call failed (round %d): %w", round, err)
		}

		if len(completion.ToolCalls) == 0 {
			return completion, nil
		}

		messages = append(messages, llmiface.Message{
			Role:      "assistant",
			Content:   completion.Text,
			ToolCalls: completion.ToolCalls,
		})

		for _, call := range completion.ToolCalls {
			if err := ctx.Err(); err != nil {
				return llmiface.Completion{}, fmt.Errorf("context cancelled before tool execution: %w", err)
			}

			toolCtx, toolCancel := context.WithTimeout(ctx, DefaultToolTimeout)
			result, execErr := executor.ExecuteTool(toolCtx, call)
			toolCancel()

			if execErr != nil {
				result = llmiface.ToolResult{
					Output:  marshalOrError(fmt.Sprintf("tool execution error: %s", execErr.Error())),
					IsError: true,
				}
			}

			messages = append(messages, llmiface.Message{
				Role:       "tool",
				Content:    result.Output,
				ToolCallID: call.ID,
			})
		}

		if len(messages) > g.maxHistoryMessages {
			messages = trimMessages(messages, g.maxHistoryMessages)
		}
	}

	completion, err := g.llm.Complete(ctx, messages, nil, requestOpts)
	if err != nil {
		return llmiface.Completion{}, fmt.Errorf("LLM call failed after max rounds: %w", err)
	}
	return completion, nil
}

func trimMessages(messages []llmiface.Message, max int) []llmiface.Message {
	if len(messages) <= max {
		return messages
	}
	// Keep the system message (index 0) and trim from the front of the rest.
	trimmed := make([]llmiface.Message, 0, max+1)
	trimmed = append(trimmed, messages[0])
	start := len(messages) - max
	trimmed = append(trimmed, messages[start:]...)
	return trimmed
}
