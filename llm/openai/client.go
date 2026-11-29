package openai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/aleconstancio/arandu"
	shared "github.com/aleconstancio/arandu/internal/httpx"
	"github.com/aleconstancio/arandu/internal/retry"
	"github.com/aleconstancio/arandu/llm"
)

const (
	// DefaultBaseURL is the official OpenAI API base URL.
	DefaultBaseURL = "https://api.openai.com/v1"
	// OpenRouterBaseURL is the OpenRouter OpenAI-compatible API base URL.
	OpenRouterBaseURL = "https://openrouter.ai/api/v1"
	// KronkBaseURL is the default local Kronk model server OpenAI-compatible base URL.
	KronkBaseURL = "http://localhost:8080/v1"
	// OllamaBaseURL is the default local Ollama OpenAI-compatible base URL.
	OllamaBaseURL = "http://localhost:11434/v1"

	completionsPath = "/chat/completions"
	maxRetries      = 3
	initialBackoff  = 500 * time.Millisecond
)

var _ arandu.StreamModel = (*Client)(nil)

// Client implements arandu.StreamModel for OpenAI and OpenAI-compatible endpoints.
type Client struct {
	BaseURL    string
	APIKey     string
	HTTPClient *http.Client
	Headers    map[string]string
	Logger     *slog.Logger
}

// ClientOption configures a Client.
type ClientOption func(*Client)

// WithHTTPClient sets a custom HTTP client.
func WithHTTPClient(hc *http.Client) ClientOption {
	return func(c *Client) {
		if hc != nil {
			c.HTTPClient = hc
		}
	}
}

// WithLogger sets a custom logger.
func WithLogger(l *slog.Logger) ClientOption {
	return func(c *Client) {
		if l != nil {
			c.Logger = l
		}
	}
}

// WithHeaders sets additional HTTP headers (for example, OpenRouter attribution).
func WithHeaders(headers map[string]string) ClientOption {
	return func(c *Client) {
		if c.Headers == nil {
			c.Headers = make(map[string]string)
		}
		for k, v := range headers {
			c.Headers[k] = v
		}
	}
}

// NewClient creates an OpenAI / OpenAI-compatible client implementing arandu.StreamModel.
func NewClient(cfg llm.ProviderConfig, opts ...ClientOption) (*Client, error) {
	baseURL := strings.TrimSuffix(cfg.BaseURL, "/")
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}

	// Use ResponseHeaderTimeout instead of http.Client.Timeout so long SSE streams are not killed mid-response.
	transport := &http.Transport{
		DialContext:           (&net.Dialer{Timeout: 10 * time.Second}).DialContext,
		ResponseHeaderTimeout: 60 * time.Second,
	}
	c := &Client{
		BaseURL:    baseURL,
		APIKey:     cfg.APIKey,
		HTTPClient: &http.Client{Transport: transport},
		Logger:     slog.Default().With("provider", "openai"),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}
	return c, nil
}

func (c *Client) log() *slog.Logger {
	if c.Logger != nil {
		return c.Logger
	}
	return slog.Default()
}

// Complete executes a synchronous chat completion.
func (c *Client) Complete(ctx context.Context, req arandu.CompletionRequest) (arandu.Completion, error) {
	reqBody := buildRequest(req)
	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return arandu.Completion{}, fmt.Errorf("openai: marshal request: %w", err)
	}

	url := c.BaseURL + completionsPath
	var result arandu.Completion
	var permErr error
	err = retry.Do(ctx, retry.Config{
		MaxAttempts: maxRetries,
		BaseDelay:   initialBackoff,
		Jitter:      true,
	}, func() error {
		httpReq, reqErr := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
		if reqErr != nil {
			permErr = fmt.Errorf("openai: create request: %w", reqErr)
			return nil
		}
		c.setHeaders(httpReq)

		resp, doErr := c.HTTPClient.Do(httpReq)
		if doErr != nil {
			return fmt.Errorf("openai: http request: %w", doErr)
		}
		defer func() { _ = resp.Body.Close() }()

		if httpErr := shared.CheckHTTPError(resp); httpErr != nil {
			if isRetryableHTTP(httpErr) {
				return httpErr
			}
			permErr = httpErr
			return nil
		}

		respBytes, readErr := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
		if readErr != nil {
			return fmt.Errorf("openai: read response: %w", readErr)
		}
		var apiResp chatResponse
		if unmarshalErr := json.Unmarshal(respBytes, &apiResp); unmarshalErr != nil {
			permErr = fmt.Errorf("openai: decode response: %w", unmarshalErr)
			return nil
		}
		if apiResp.Error != nil {
			permErr = fmt.Errorf("openai: api error (%s): %s", apiResp.Error.Type, apiResp.Error.Message)
			return nil
		}
		result = parseResponse(apiResp)
		return nil
	})
	if permErr != nil {
		return arandu.Completion{}, permErr
	}
	return result, err
}

// Stream executes a streaming chat completion over SSE.
func (c *Client) Stream(ctx context.Context, req arandu.CompletionRequest) (<-chan arandu.StreamChunk, error) {
	reqBody := buildRequest(req)
	reqBody.Stream = true
	reqBody.StreamOptions = &streamOptions{IncludeUsage: true}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("openai: marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+completionsPath, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("openai: create request: %w", err)
	}
	c.setHeaders(httpReq)
	httpReq.Header.Set("Accept", "text/event-stream")

	resp, err := c.HTTPClient.Do(httpReq) //nolint:bodyclose // closed in streaming goroutine
	if err != nil {
		return nil, fmt.Errorf("openai: http request: %w", err)
	}
	if httpErr := shared.CheckHTTPError(resp); httpErr != nil {
		_ = resp.Body.Close()
		return nil, httpErr
	}

	ch := make(chan arandu.StreamChunk, 64)
	go func() {
		defer func() { _ = resp.Body.Close() }()
		defer close(ch)

		scanner := bufio.NewScanner(resp.Body)
		scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
		for scanner.Scan() {
			line := scanner.Text()
			if line == "" || strings.HasPrefix(line, ":") {
				continue
			}
			var data string
			switch {
			case strings.HasPrefix(line, "data: "):
				data = strings.TrimPrefix(line, "data: ")
			case strings.HasPrefix(line, "data:"):
				data = strings.TrimPrefix(line, "data:")
			default:
				continue
			}
			if data == "[DONE]" {
				return
			}

			var chunk chatChunk
			if unmarshalErr := json.Unmarshal([]byte(data), &chunk); unmarshalErr != nil {
				c.log().Warn("failed to parse SSE chunk", "error", unmarshalErr)
				continue
			}
			if chunk.Error != nil {
				select {
				case ch <- arandu.StreamChunk{Err: fmt.Errorf("openai: stream error (%s): %s", chunk.Error.Type, chunk.Error.Message)}:
				case <-ctx.Done():
				}
				return
			}

			if chunk.Usage != nil && len(chunk.Choices) == 0 {
				u := toUsage(chunk.Usage)
				select {
				case ch <- arandu.StreamChunk{Usage: &u}:
				case <-ctx.Done():
					return
				}
				continue
			}

			for _, choice := range chunk.Choices {
				sc := arandu.StreamChunk{}
				if choice.Delta.Content != "" {
					sc.TextDelta = choice.Delta.Content
				}
				if choice.Delta.Reasoning != "" {
					sc.ReasoningDelta = choice.Delta.Reasoning
				} else if choice.Delta.ReasoningContent != "" {
					sc.ReasoningDelta = choice.Delta.ReasoningContent
				}
				if choice.FinishReason != nil {
					sc.FinishReason = *choice.FinishReason
				}
				if len(choice.Delta.ToolCalls) > 0 {
					sc.ToolCalls = convertChunkToolCalls(choice.Delta.ToolCalls)
				}
				if chunk.Usage != nil {
					u := toUsage(chunk.Usage)
					sc.Usage = &u
				}
				select {
				case ch <- sc:
				case <-ctx.Done():
					return
				}
			}
		}

		if scanErr := scanner.Err(); scanErr != nil {
			select {
			case ch <- arandu.StreamChunk{Err: fmt.Errorf("openai: read SSE stream: %w", scanErr)}:
			case <-ctx.Done():
			}
		}
	}()

	return ch, nil
}

func (c *Client) setHeaders(req *http.Request) {
	req.Header.Set("Content-Type", "application/json")
	if c.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.APIKey)
	}
	for k, v := range c.Headers {
		req.Header.Set(k, v)
	}
}

func isRetryableHTTP(err error) bool {
	return errors.Is(err, shared.ErrRateLimited) || errors.Is(err, shared.ErrProviderUnavailable)
}

func buildRequest(req arandu.CompletionRequest) chatRequest {
	msgs := make([]chatRequestMessage, 0, len(req.Messages))
	for _, m := range req.Messages {
		var content any = m.Content
		if len(m.Parts) > 0 {
			content = partsToOpenAI(m.Content, m.Parts)
		}
		cm := chatRequestMessage{
			Role:       string(m.Role),
			Content:    content,
			Name:       m.Name,
			ToolCallID: m.ToolCallID,
		}
		if len(m.ToolCalls) > 0 {
			cm.ToolCalls = make([]chatToolCall, 0, len(m.ToolCalls))
			for _, tc := range m.ToolCalls {
				cm.ToolCalls = append(cm.ToolCalls, chatToolCall{
					ID:   tc.ID,
					Type: "function",
					Function: chatFunctionCall{
						Name:      tc.Name,
						Arguments: string(tc.Arguments),
					},
				})
			}
		}
		msgs = append(msgs, cm)
	}

	var tools []chatTool
	if len(req.Tools) > 0 {
		tools = make([]chatTool, 0, len(req.Tools))
		for _, t := range req.Tools {
			tools = append(tools, chatTool{
				Type: "function",
				Function: chatToolFunc{
					Name:        t.Name,
					Description: t.Description,
					Parameters:  t.Parameters,
				},
			})
		}
	}

	var respFmt *responseFormat
	if len(req.ResponseSchema) > 0 {
		respFmt = &responseFormat{
			Type: "json_schema",
			JSONSchema: &jsonSchemaSpec{
				Name:   "response",
				Strict: true,
				Schema: req.ResponseSchema,
			},
		}
	}

	return chatRequest{
		Model:          req.Model,
		Messages:       msgs,
		Tools:          tools,
		Stop:           req.Stop,
		ResponseFormat: respFmt,
		Temperature:    req.Temperature,
		MaxTokens:      req.MaxOutputTokens,
	}
}

func parseResponse(r chatResponse) arandu.Completion {
	comp := arandu.Completion{
		Usage: toUsage(r.Usage),
	}
	if len(r.Choices) > 0 {
		ch := r.Choices[0]
		comp.Text = ch.Message.Content
		if ch.Message.Reasoning != "" {
			comp.Reasoning = ch.Message.Reasoning
		} else if ch.Message.ReasoningContent != "" {
			comp.Reasoning = ch.Message.ReasoningContent
		}
		comp.FinishReason = ch.FinishReason
		if len(ch.Message.ToolCalls) > 0 {
			comp.ToolCalls = make([]arandu.ToolCall, 0, len(ch.Message.ToolCalls))
			for i, tc := range ch.Message.ToolCalls {
				comp.ToolCalls = append(comp.ToolCalls, arandu.ToolCall{
					Index:     i,
					ID:        tc.ID,
					Name:      tc.Function.Name,
					Arguments: json.RawMessage(tc.Function.Arguments),
				})
			}
		}
	}
	return comp
}

func convertChunkToolCalls(tcs []chunkToolCall) []arandu.ToolCall {
	out := make([]arandu.ToolCall, 0, len(tcs))
	for _, tc := range tcs {
		out = append(out, arandu.ToolCall{
			Index:     tc.Index,
			ID:        tc.ID,
			Name:      tc.Function.Name,
			Arguments: json.RawMessage(tc.Function.Arguments),
		})
	}
	return out
}

func toUsage(u *apiUsage) arandu.Usage {
	if u == nil {
		return arandu.Usage{}
	}
	return arandu.Usage{
		InputTokens:  u.PromptTokens,
		OutputTokens: u.CompletionTokens,
		TotalTokens:  u.TotalTokens,
	}
}

type chatRequest struct {
	Model          string               `json:"model"`
	Messages       []chatRequestMessage `json:"messages"`
	Tools          []chatTool           `json:"tools,omitempty"`
	Stop           []string             `json:"stop,omitempty"`
	ResponseFormat *responseFormat      `json:"response_format,omitempty"`
	Temperature    *float64             `json:"temperature,omitempty"`
	MaxTokens      *int                 `json:"max_tokens,omitempty"`
	Stream         bool                 `json:"stream,omitempty"`
	StreamOptions  *streamOptions       `json:"stream_options,omitempty"`
}

type streamOptions struct {
	IncludeUsage bool `json:"include_usage"`
}

type responseFormat struct {
	Type       string          `json:"type"`
	JSONSchema *jsonSchemaSpec `json:"json_schema,omitempty"`
}

type jsonSchemaSpec struct {
	Name   string          `json:"name"`
	Strict bool            `json:"strict,omitempty"`
	Schema json.RawMessage `json:"schema"`
}

type chatRequestMessage struct {
	Role       string         `json:"role"`
	Content    any            `json:"content"`
	Name       string         `json:"name,omitempty"`
	ToolCalls  []chatToolCall `json:"tool_calls,omitempty"`
	ToolCallID string         `json:"tool_call_id,omitempty"`
}

type chatContentPart struct {
	Type     string        `json:"type"`
	Text     string        `json:"text,omitempty"`
	ImageURL *chatImageURL `json:"image_url,omitempty"`
}

type chatImageURL struct {
	URL string `json:"url"`
}

func partsToOpenAI(fallback string, parts []arandu.Part) []chatContentPart {
	out := make([]chatContentPart, 0, len(parts)+1)
	if fallback != "" {
		out = append(out, chatContentPart{Type: "text", Text: fallback})
	}
	for _, p := range parts {
		switch p.Kind {
		case arandu.PartText:
			if p.Text != "" {
				out = append(out, chatContentPart{Type: "text", Text: p.Text})
			}
		case arandu.PartData:
			if len(p.Data) > 0 {
				out = append(out, chatContentPart{Type: "text", Text: string(p.Data)})
			}
		case arandu.PartRef:
			out = append(out, chatContentPart{Type: "text", Text: fmt.Sprintf("[ref:%s %s]", p.RefID, p.SourceURI)})
		case arandu.PartImageURL:
			imgURL := p.SourceURI
			if imgURL == "" {
				imgURL = p.Text
			}
			if imgURL != "" {
				out = append(out, chatContentPart{Type: "image_url", ImageURL: &chatImageURL{URL: imgURL}})
			}
		}
	}
	return out
}

type chatMessage struct {
	Role             string         `json:"role"`
	Content          string         `json:"content"`
	Name             string         `json:"name,omitempty"`
	ToolCalls        []chatToolCall `json:"tool_calls,omitempty"`
	ToolCallID       string         `json:"tool_call_id,omitempty"`
	Reasoning        string         `json:"reasoning,omitempty"`
	ReasoningContent string         `json:"reasoning_content,omitempty"`
}

type chatTool struct {
	Type     string       `json:"type"`
	Function chatToolFunc `json:"function"`
}

type chatToolFunc struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	Parameters  json.RawMessage `json:"parameters,omitempty"`
}

type chatToolCall struct {
	ID       string           `json:"id"`
	Type     string           `json:"type"`
	Function chatFunctionCall `json:"function"`
}

type chatFunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type chatResponse struct {
	Choices []chatChoice `json:"choices"`
	Usage   *apiUsage    `json:"usage,omitempty"`
	Error   *apiError    `json:"error,omitempty"`
}

type chatChoice struct {
	Message      chatMessage `json:"message"`
	FinishReason string      `json:"finish_reason"`
}

type chatChunk struct {
	Choices []chunkChoice `json:"choices"`
	Usage   *apiUsage     `json:"usage,omitempty"`
	Error   *apiError     `json:"error,omitempty"`
}

type chunkChoice struct {
	Delta        chunkDelta `json:"delta"`
	FinishReason *string    `json:"finish_reason"`
}

type chunkDelta struct {
	Content          string          `json:"content"`
	Reasoning        string          `json:"reasoning,omitempty"`
	ReasoningContent string          `json:"reasoning_content,omitempty"`
	ToolCalls        []chunkToolCall `json:"tool_calls,omitempty"`
}

type chunkToolCall struct {
	Index    int              `json:"index"`
	ID       string           `json:"id"`
	Function chatFunctionCall `json:"function"`
}

type apiUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

type apiError struct {
	Message string `json:"message"`
	Type    string `json:"type"`
}
