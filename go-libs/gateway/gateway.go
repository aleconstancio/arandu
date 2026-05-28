package gateway

import (
	"context"
	"encoding/json"
	"fmt"
)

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
