// Package gateway provides an LLM interaction gateway with tool-calling support.
// It includes a Gateway struct for structured output and multi-round tool execution,
// a type-safe FuncTool system, and a DefaultToolRegistry for tool management.
package gateway

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/aleconstancio/arandu/v2/engine/core/billing"
	"github.com/aleconstancio/arandu/v2/engine/core/jsonutil"
	"github.com/aleconstancio/arandu/v2/domain"
)

const (
	DefaultMaxToolRounds    = 10
	DefaultMaxHistoryMessages = 50
	DefaultToolTimeout      = 30 * time.Second
)

type ToolExecutor interface {
	ExecuteTool(ctx context.Context, call domain.ToolCall) (domain.ToolResult, error)
}

type ToolProvider interface {
	ToolExecutor
	ListTools() []domain.ToolDefinition
}

type GatewayOption func(*Gateway)

func WithMaxHistory(n int) GatewayOption {
	return func(g *Gateway) {
		g.maxHistoryMessages = n
	}
}

func WithCostTracker(tracker billing.Tracker, organizationID string) GatewayOption {
	return func(g *Gateway) {
		g.costTracker = tracker
		g.organizationID = organizationID
	}
}

func WithLogger(logger *slog.Logger) GatewayOption {
	return func(g *Gateway) {
		g.logger = logger
	}
}

func WithToolExecutorMiddleware(mw ToolExecutorMiddleware) GatewayOption {
	return func(g *Gateway) {
		g.toolMiddleware = append(g.toolMiddleware, mw)
	}
}

type Gateway struct {
	llm                domain.LLMClient
	maxHistoryMessages int
	costTracker        billing.Tracker
	organizationID     string
	logger             *slog.Logger
	toolMiddleware     []ToolExecutorMiddleware
}

func NewGateway(llmClient domain.LLMClient, opts ...GatewayOption) *Gateway {
	g := &Gateway{
		llm:                llmClient,
		maxHistoryMessages: DefaultMaxHistoryMessages,
		logger:             slog.Default(),
	}
	for _, opt := range opts {
		opt(g)
	}
	return g
}

// applyToolMiddleware wraps an executor with the configured middleware chain.
func (g *Gateway) applyToolMiddleware(executor ToolExecutor) ToolExecutor {
	for i := len(g.toolMiddleware) - 1; i >= 0; i-- {
		executor = g.toolMiddleware[i](executor)
	}
	return executor
}

func (g *Gateway) ExecuteStructured(
	ctx context.Context,
	model string,
	systemPrompt string,
	userPrompt interface{},
	schema interface{},
	opts ...domain.RequestOptions,
) (domain.Completion, error) {
	var requestOpts domain.RequestOptions
	if len(opts) > 0 {
		requestOpts = opts[0]
	}
	requestOpts.Model = model
	requestOpts.ResponseMimeType = "application/json"
	requestOpts.ResponseSchema = schema

	messages := []domain.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: userPrompt},
	}

	completion, err := g.llm.Complete(ctx, messages, nil, requestOpts)
	if err != nil {
		return domain.Completion{}, err
	}

	g.recordUsage(ctx, model, completion)
	return completion, nil
}

func (g *Gateway) ExecuteWithTools(
	ctx context.Context,
	model string,
	systemPrompt string,
	userPrompt interface{},
	tools []domain.ToolDefinition,
	executor ToolExecutor,
	maxRounds int,
	opts ...domain.RequestOptions,
) (domain.Completion, error) {
	if maxRounds <= 0 {
		maxRounds = DefaultMaxToolRounds
	}

	executor = g.applyToolMiddleware(executor)

	var requestOpts domain.RequestOptions
	if len(opts) > 0 {
		requestOpts = opts[0]
	}
	requestOpts.Model = model
	requestOpts.Tools = tools

	messages := []domain.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: userPrompt},
	}

	var lastCompletion domain.Completion
	for round := 0; round < maxRounds; round++ {
		if err := ctx.Err(); err != nil {
			return domain.Completion{}, fmt.Errorf("context cancelled before LLM call: %w", err)
		}

		completion, err := g.llm.Complete(ctx, messages, nil, requestOpts)
		if err != nil {
			return domain.Completion{}, fmt.Errorf("LLM call failed (round %d): %w", round, err)
		}

		g.recordUsage(ctx, model, completion)
		lastCompletion = completion

		if len(completion.ToolCalls) == 0 {
			return completion, nil
		}

		messages = append(messages, domain.Message{
			Role:      "assistant",
			Content:   completion.Text,
			ToolCalls: completion.ToolCalls,
		})

		for _, call := range completion.ToolCalls {
			if err := ctx.Err(); err != nil {
				return domain.Completion{}, fmt.Errorf("context cancelled before tool execution: %w", err)
			}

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

	// After exhausting tool rounds, return the last completion
	// instead of making a redundant LLM call that discards tool context
	if lastCompletion.Text != "" || len(lastCompletion.ToolCalls) == 0 {
		return lastCompletion, nil
	}

	// Fallback: if last round only had tool calls with no text, make one final call
	completion, err := g.llm.Complete(ctx, messages, nil, requestOpts)
	if err != nil {
		return lastCompletion, fmt.Errorf("LLM call failed after max rounds: %w", err)
	}
	g.recordUsage(ctx, model, completion)
	return completion, nil
}

func trimMessages(messages []domain.Message, max int) []domain.Message {
	if len(messages) <= max {
		return messages
	}
	// Keep the system message (index 0) and trim from the front.
	// Ensure we don't split a tool_call / tool result pair.
	target := len(messages) - max
	trimIdx := target
	// Skip past the system message
	if trimIdx < 1 {
		trimIdx = 1
	}
	// If trimIdx lands inside a tool result (role "tool"), move back to skip
	// the preceding assistant message with tool_calls so the pair stays intact.
	if trimIdx < len(messages) && messages[trimIdx].Role == "tool" {
		// Walk backwards to find the matching assistant with tool_calls
		for i := trimIdx - 1; i >= 1; i-- {
			if messages[i].Role == "assistant" && len(messages[i].ToolCalls) > 0 {
				trimIdx = i
				break
			}
		}
	}
	trimmed := make([]domain.Message, 0, max+1)
	trimmed = append(trimmed, messages[0])
	trimmed = append(trimmed, messages[trimIdx:]...)
	return trimmed
}

// recordUsage tracks token consumption if a cost tracker is configured.
// Uses actual API-reported token counts when available, falls back to estimation.
func (g *Gateway) recordUsage(ctx context.Context, model string, completion domain.Completion) {
	if g.costTracker == nil {
		return
	}

	var inputTokens, outputTokens int

	if completion.Usage != nil {
		inputTokens = completion.Usage.PromptTokens
		outputTokens = completion.Usage.CompletionTokens
	} else {
		inputTokens = estimateTokens(completion.Text)
		outputTokens = len(completion.Text) / 4
		if outputTokens == 0 && completion.Text != "" {
			outputTokens = 1
		}
	}

	usage := billing.Usage{
		OrganizationID: g.organizationID,
		Model:          model,
		InputTokens:    inputTokens,
		OutputTokens:   outputTokens,
		Timestamp:      time.Now(),
	}

	if err := g.costTracker.RecordUsage(ctx, usage); err != nil {
		g.logger.Warn("failed to record token usage", "error", err)
	}
}

func estimateTokens(text string) int {
	if text == "" {
		return 0
	}
	n := len(text) / 4
	if n == 0 {
		n = 1
	}
	return n
}
