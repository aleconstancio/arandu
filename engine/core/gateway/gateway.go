// Package gateway provides an LLM interaction gateway with tool-calling support.
// It includes a Gateway struct for structured output and multi-round tool execution,
// a type-safe FuncTool system, and a DefaultToolRegistry for tool management.
package gateway

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/aleconstancio/minos/cost"
	"github.com/aleconstancio/talos/domain"
	"github.com/aleconstancio/talos/engine/providers/llmiface"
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
	ListTools() []llmiface.ToolDefinition
}

type GatewayOption func(*Gateway)

func WithMaxHistory(n int) GatewayOption {
	return func(g *Gateway) {
		g.maxHistoryMessages = n
	}
}

func WithCostTracker(tracker cost.CostTracker, organizationID string) GatewayOption {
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

type Gateway struct {
	llm                llmiface.LLMClient
	maxHistoryMessages int
	costTracker        cost.CostTracker
	organizationID           string
	logger             *slog.Logger
}

func NewGateway(llmClient llmiface.LLMClient, opts ...GatewayOption) *Gateway {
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

	completion, err := g.llm.Complete(ctx, messages, nil, requestOpts)
	if err != nil {
		return llmiface.Completion{}, err
	}

	g.recordUsage(ctx, model, completion)
	return completion, nil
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

		g.recordUsage(ctx, model, completion)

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

	completion, err := g.llm.Complete(ctx, messages, nil, requestOpts)
	if err != nil {
		return llmiface.Completion{}, fmt.Errorf("LLM call failed after max rounds: %w", err)
	}
	g.recordUsage(ctx, model, completion)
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

// recordUsage tracks token consumption if a cost tracker is configured.
// Uses actual API-reported token counts when available, falls back to estimation.
func (g *Gateway) recordUsage(ctx context.Context, model string, completion llmiface.Completion) {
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

	usage := cost.TokenUsage{
		TenantID:     g.organizationID,
		Model:        model,
		InputTokens:  inputTokens,
		OutputTokens: outputTokens,
		Timestamp:    time.Now(),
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
