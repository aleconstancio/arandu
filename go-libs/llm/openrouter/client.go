// Package openrouter implements an LLMClient for OpenRouter's OpenAI-compatible API.
// It supports chat completions, tool calls, streaming, and structured JSON output.
package openrouter

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/aleconstancio/thoth/go-libs/llm/shared"
	"github.com/aleconstancio/thoth/go-libs/llmiface"
)

const (
	defaultBaseURL    = "https://openrouter.ai/api/v1"
	defaultTimeout    = 30 * time.Second
	completionsPath   = "/chat/completions"
	refererHeader     = "https://github.com/aleconstancio/thoth"
	titleHeader       = "Thoth"
)

var _ llmiface.LLMClient = (*Client)(nil)

type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
	logger     *slog.Logger
}

type ClientOption func(*Client)

func WithHTTPClient(hc *http.Client) ClientOption {
	return func(c *Client) { c.httpClient = hc }
}

func WithLogger(l *slog.Logger) ClientOption {
	return func(c *Client) { c.logger = l }
}

func NewClient(cfg llmiface.ProviderConfig) (llmiface.LLMClient, error) {
	baseURL := cfg.BaseURL
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	baseURL = strings.TrimSuffix(baseURL, "/")

	return &Client{
		baseURL:    baseURL,
		apiKey:     cfg.APIKey,
		httpClient: shared.NewHTTPClient(defaultTimeout),
		logger:     slog.Default().With("provider", "openrouter"),
	}, nil
}

func (c *Client) Complete(ctx context.Context, messages []llmiface.Message, stop []string, opts llmiface.RequestOptions) (llmiface.Completion, error) {
	reqBody, err := c.buildRequest(messages, stop, opts)
	if err != nil {
		return llmiface.Completion{}, fmt.Errorf("build request: %w", err)
	}

	if opts.Stream {
		return c.completeSync(ctx, reqBody)
	}
	return c.completeSync(ctx, reqBody)
}

func (c *Client) CompleteStream(ctx context.Context, messages []llmiface.Message, stop []string, opts llmiface.RequestOptions) (<-chan llmiface.StreamChunk, error) {
	reqBody, err := c.buildRequest(messages, stop, opts)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	reqBody.Stream = true

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+completionsPath, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	c.setHeaders(req)
	req.Header.Set("Accept", "text/event-stream")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request: %w", err)
	}

	if err := c.checkHTTPError(resp); err != nil {
		resp.Body.Close()
		return nil, err
	}

	ch := make(chan llmiface.StreamChunk, 64)
	go func() {
		defer resp.Body.Close()
		defer close(ch)

		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			line := scanner.Text()
			if line == "" || strings.HasPrefix(line, ":") {
				continue
			}
			if !strings.HasPrefix(line, "data: ") {
				continue
			}
			data := strings.TrimPrefix(line, "data: ")
			if data == "[DONE]" {
				return
			}

			var chunk openaiChatChunk
			if err := json.Unmarshal([]byte(data), &chunk); err != nil {
				c.logger.Warn("failed to parse SSE chunk", "data", data, "error", err)
				continue
			}

			for _, choice := range chunk.Choices {
				sc := llmiface.StreamChunk{}
				if choice.Delta.Content != "" {
					sc.Delta = choice.Delta.Content
				}
				if choice.FinishReason != nil {
					sc.FinishReason = *choice.FinishReason
				}
				if len(choice.Delta.ToolCalls) > 0 {
					sc.ToolCalls = convertChunkToolCalls(choice.Delta.ToolCalls)
				}
				select {
				case ch <- sc:
				case <-ctx.Done():
					return
				}
			}
		}

		if err := scanner.Err(); err != nil {
			ch <- llmiface.StreamChunk{Err: fmt.Errorf("read SSE stream: %w", err)}
		}
	}()

	return ch, nil
}

func (c *Client) completeSync(ctx context.Context, reqBody openaiChatRequest) (llmiface.Completion, error) {
	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return llmiface.Completion{}, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+completionsPath, bytes.NewReader(bodyBytes))
	if err != nil {
		return llmiface.Completion{}, fmt.Errorf("create request: %w", err)
	}
	c.setHeaders(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return llmiface.Completion{}, fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()

	if err := c.checkHTTPError(resp); err != nil {
		return llmiface.Completion{}, err
	}

	var result openaiChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return llmiface.Completion{}, fmt.Errorf("decode response: %w", err)
	}

	return c.toCompletion(result), nil
}

func (c *Client) completeStream(ctx context.Context, reqBody openaiChatRequest) (llmiface.Completion, error) {
	reqBody.Stream = true

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return llmiface.Completion{}, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+completionsPath, bytes.NewReader(bodyBytes))
	if err != nil {
		return llmiface.Completion{}, fmt.Errorf("create request: %w", err)
	}
	c.setHeaders(req)
	req.Header.Set("Accept", "text/event-stream")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return llmiface.Completion{}, fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()

	if err := c.checkHTTPError(resp); err != nil {
		return llmiface.Completion{}, err
	}

	return c.parseSSE(resp.Body)
}

func (c *Client) parseSSE(body io.Reader) (llmiface.Completion, error) {
	var (
		textBuf   strings.Builder
		toolCalls []openaiToolCall
		finalStop string
	)

	scanner := bufio.NewScanner(body)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" || strings.HasPrefix(line, ":") {
			continue
		}

		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		data := strings.TrimPrefix(line, "data: ")

		if data == "[DONE]" {
			break
		}

		var chunk openaiChatChunk
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			c.logger.Warn("failed to parse SSE chunk", "data", data, "error", err)
			continue
		}

		for _, choice := range chunk.Choices {
			if choice.FinishReason != nil {
				finalStop = *choice.FinishReason
			}
			if choice.Delta.Content != "" {
				textBuf.WriteString(choice.Delta.Content)
			}
			for _, tc := range choice.Delta.ToolCalls {
				for i := len(toolCalls); i <= tc.Index; i++ {
					toolCalls = append(toolCalls, openaiToolCall{
						Type: "function",
						Function: openaiFunctionCall{
							Name:      "",
							Arguments: "",
						},
					})
				}
				if tc.ID != "" {
					toolCalls[tc.Index].ID = tc.ID
				}
				if tc.Function.Name != "" {
					toolCalls[tc.Index].Function.Name = tc.Function.Name
				}
				if tc.Function.Arguments != "" {
					toolCalls[tc.Index].Function.Arguments += tc.Function.Arguments
				}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return llmiface.Completion{}, fmt.Errorf("read SSE stream: %w", err)
	}

	comp := llmiface.Completion{
		Text:         textBuf.String(),
		FinishReason: finalStop,
		ToolCalls:    convertToolCalls(toolCalls),
	}

	return comp, nil
}

func (c *Client) setHeaders(req *http.Request) {
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("HTTP-Referer", refererHeader)
	req.Header.Set("X-Title", titleHeader)
}

func (c *Client) checkHTTPError(resp *http.Response) error {
	if resp.StatusCode < 400 {
		return nil
	}

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))

	switch resp.StatusCode {
	case http.StatusTooManyRequests:
		return fmt.Errorf("%s: %w (body: %s)", resp.Status, shared.ErrRateLimited, string(body))
	case http.StatusUnauthorized, http.StatusForbidden:
		return fmt.Errorf("%s: %w (body: %s)", resp.Status, shared.ErrAuthFailed, string(body))
	case http.StatusServiceUnavailable, http.StatusBadGateway, http.StatusGatewayTimeout:
		return fmt.Errorf("%s: %w (body: %s)", resp.Status, shared.ErrProviderUnavailable, string(body))
	default:
		return fmt.Errorf("unexpected HTTP %d: %s", resp.StatusCode, string(body))
	}
}

func (c *Client) buildRequest(messages []llmiface.Message, stop []string, opts llmiface.RequestOptions) (openaiChatRequest, error) {
	req := openaiChatRequest{
		Model:    opts.Model,
		Messages: make([]openaiMessage, 0, len(messages)),
	}

	if len(stop) > 0 {
		req.Stop = stop
	}
	if opts.Temperature != nil {
		req.Temperature = *opts.Temperature
	}
	if opts.MaxOutputTokens != nil {
		req.MaxTokens = *opts.MaxOutputTokens
	}
	if len(opts.Tools) > 0 {
		req.Tools = make([]openaiToolDef, len(opts.Tools))
		for i, t := range opts.Tools {
			req.Tools[i] = openaiToolDef{
				Type:     t.Type,
				Function: t.Function,
			}
		}
	}

	for _, msg := range messages {
		om := openaiMessage{
			Role:       msg.Role,
			ToolCallID: msg.ToolCallID,
		}

		if msg.Content != nil {
			contentBytes, err := json.Marshal(msg.Content)
			if err != nil {
				return openaiChatRequest{}, fmt.Errorf("marshal message content: %w", err)
			}
			rawContent := json.RawMessage(contentBytes)
			om.Content = rawContent
		}

		if len(msg.ToolCalls) > 0 {
			om.ToolCalls = make([]openaiToolCall, len(msg.ToolCalls))
			for i, tc := range msg.ToolCalls {
				om.ToolCalls[i] = openaiToolCall{
					ID:   tc.ID,
					Type: tc.Type,
					Function: openaiFunctionCall{
						Name:      tc.Function.Name,
						Arguments: tc.Function.Arguments,
					},
				}
			}
		}

		req.Messages = append(req.Messages, om)
	}

	return req, nil
}

func (c *Client) toCompletion(resp openaiChatResponse) llmiface.Completion {
	comp := llmiface.Completion{}

	if len(resp.Choices) > 0 {
		choice := resp.Choices[0]
		if len(choice.Message.Content) > 0 {
			comp.Text = extractTextContent(choice.Message.Content)
		}
		comp.FinishReason = choice.FinishReason
		comp.ToolCalls = convertToolCalls(choice.Message.ToolCalls)
	}

	return comp
}

func extractTextContent(raw json.RawMessage) string {
	if bytes.Equal(raw, []byte("null")) {
		return ""
	}

	if len(raw) > 0 && raw[0] == '"' {
		var s string
		if err := json.Unmarshal(raw, &s); err == nil {
			return s
		}
	}

	return string(raw)
}

func convertToolCalls(tcs []openaiToolCall) []llmiface.ToolCall {
	result := make([]llmiface.ToolCall, len(tcs))
	for i, tc := range tcs {
		result[i] = llmiface.ToolCall{
			ID:   tc.ID,
			Type: tc.Type,
			Function: llmiface.FunctionCall{
				Name:      tc.Function.Name,
				Arguments: tc.Function.Arguments,
			},
		}
	}
	return result
}

func convertChunkToolCalls(tcs []openaiChunkTC) []llmiface.ToolCall {
	result := make([]llmiface.ToolCall, 0, len(tcs))
	for _, tc := range tcs {
		result = append(result, llmiface.ToolCall{
			ID:   tc.ID,
			Type: tc.Type,
			Function: llmiface.FunctionCall{
				Name:      tc.Function.Name,
				Arguments: tc.Function.Arguments,
			},
		})
	}
	return result
}

// OpenAI-compatible JSON types

type openaiChatRequest struct {
	Model       string          `json:"model"`
	Messages    []openaiMessage `json:"messages"`
	Temperature float64         `json:"temperature,omitempty"`
	MaxTokens   int             `json:"max_tokens,omitempty"`
	Stop        []string        `json:"stop,omitempty"`
	Tools       []openaiToolDef `json:"tools,omitempty"`
	Stream      bool            `json:"stream,omitempty"`
}

type openaiToolDef struct {
	Type     string          `json:"type"`
	Function llmiface.Function `json:"function"`
}

type openaiMessage struct {
	Role       string           `json:"role"`
	Content    json.RawMessage  `json:"content,omitempty"`
	ToolCalls  []openaiToolCall `json:"tool_calls,omitempty"`
	ToolCallID string           `json:"tool_call_id,omitempty"`
}

type openaiToolCall struct {
	ID       string            `json:"id,omitempty"`
	Type     string            `json:"type"`
	Function openaiFunctionCall `json:"function"`
}

type openaiFunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type openaiChatResponse struct {
	Choices []openaiChoice `json:"choices"`
}

type openaiChoice struct {
	Message      openaiMessage `json:"message"`
	FinishReason string        `json:"finish_reason"`
}

type openaiChatChunk struct {
	Choices []openaiChunkChoice `json:"choices"`
}

type openaiChunkChoice struct {
	Delta        openaiChunkDelta `json:"delta"`
	FinishReason *string          `json:"finish_reason"`
}

type openaiChunkDelta struct {
	Content   string           `json:"content,omitempty"`
	Role      string           `json:"role,omitempty"`
	ToolCalls []openaiChunkTC  `json:"tool_calls,omitempty"`
}

type openaiChunkTC struct {
	Index    int               `json:"index"`
	ID       string            `json:"id,omitempty"`
	Type     string            `json:"type,omitempty"`
	Function openaiFunctionCall `json:"function,omitempty"`
}
