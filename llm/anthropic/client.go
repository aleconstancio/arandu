package anthropic

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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
	// DefaultBaseURL is the official Anthropic API base URL.
	DefaultBaseURL   = "https://api.anthropic.com"
	messagesPath     = "/v1/messages"
	anthropicVersion = "2023-06-01"
	defaultMaxTokens = 4096
	maxRetries       = 3
	initialBackoff   = 500 * time.Millisecond
)

var _ arandu.StreamModel = (*Client)(nil)

// Client implements arandu.StreamModel for Anthropic's Messages API.
type Client struct {
	BaseURL    string
	APIKey     string
	HTTPClient *http.Client
}

// NewClient creates an Anthropic Messages API client.
func NewClient(cfg llm.ProviderConfig) (*Client, error) {
	baseURL := strings.TrimSuffix(cfg.BaseURL, "/")
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	transport := &http.Transport{
		DialContext:           (&net.Dialer{Timeout: 10 * time.Second}).DialContext,
		ResponseHeaderTimeout: 60 * time.Second,
	}
	return &Client{
		BaseURL:    baseURL,
		APIKey:     cfg.APIKey,
		HTTPClient: &http.Client{Transport: transport},
	}, nil
}

// Complete executes a synchronous Anthropic Messages API request.
func (c *Client) Complete(ctx context.Context, req arandu.CompletionRequest) (arandu.Completion, error) {
	body := buildRequest(req, false)
	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return arandu.Completion{}, fmt.Errorf("anthropic: marshal request: %w", err)
	}

	url := c.BaseURL + messagesPath
	var result arandu.Completion
	var permErr error
	err = retry.Do(ctx, retry.Config{
		MaxAttempts: maxRetries,
		BaseDelay:   initialBackoff,
		Jitter:      true,
	}, func() error {
		httpReq, reqErr := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
		if reqErr != nil {
			permErr = fmt.Errorf("anthropic: create request: %w", reqErr)
			return nil
		}
		c.setHeaders(httpReq)

		resp, doErr := c.HTTPClient.Do(httpReq)
		if doErr != nil {
			return fmt.Errorf("anthropic: http request: %w", doErr)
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
			return fmt.Errorf("anthropic: read response: %w", readErr)
		}
		var apiResp messagesResponse
		if unmarshalErr := json.Unmarshal(respBytes, &apiResp); unmarshalErr != nil {
			permErr = fmt.Errorf("anthropic: decode response: %w", unmarshalErr)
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

// Stream executes a streaming Anthropic Messages API request over SSE.
func (c *Client) Stream(ctx context.Context, req arandu.CompletionRequest) (<-chan arandu.StreamChunk, error) {
	body := buildRequest(req, true)
	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("anthropic: marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+messagesPath, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("anthropic: create request: %w", err)
	}
	c.setHeaders(httpReq)
	httpReq.Header.Set("Accept", "text/event-stream")

	resp, err := c.HTTPClient.Do(httpReq) //nolint:bodyclose // closed in streaming goroutine
	if err != nil {
		return nil, fmt.Errorf("anthropic: http request: %w", err)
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
		var inputTokens int

		for scanner.Scan() {
			line := scanner.Text()
			if !strings.HasPrefix(line, "data:") {
				continue
			}
			data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			if data == "" || data == "[DONE]" {
				continue
			}

			var ev streamEvent
			if unmarshalErr := json.Unmarshal([]byte(data), &ev); unmarshalErr != nil {
				continue
			}

			switch ev.Type {
			case "message_start":
				if ev.Message != nil {
					inputTokens = ev.Message.Usage.InputTokens
				}
			case "content_block_start":
				if ev.ContentBlock != nil && ev.ContentBlock.Type == "tool_use" {
					sc := arandu.StreamChunk{
						ToolCalls: []arandu.ToolCall{{
							Index: ev.Index,
							ID:    ev.ContentBlock.ID,
							Name:  ev.ContentBlock.Name,
						}},
					}
					select {
					case ch <- sc:
					case <-ctx.Done():
						return
					}
				}
			case "content_block_delta":
				if ev.Delta == nil {
					continue
				}
				var sc arandu.StreamChunk
				switch ev.Delta.Type {
				case "text_delta":
					sc.TextDelta = ev.Delta.Text
				case "thinking_delta":
					sc.ReasoningDelta = ev.Delta.Thinking
				case "input_json_delta":
					sc.ToolCalls = []arandu.ToolCall{{
						Index:     ev.Index,
						Arguments: json.RawMessage(ev.Delta.PartialJSON),
					}}
				}
				select {
				case ch <- sc:
				case <-ctx.Done():
					return
				}
			case "message_delta":
				sc := arandu.StreamChunk{}
				if ev.Delta != nil && ev.Delta.StopReason != "" {
					sc.FinishReason = ev.Delta.StopReason
				}
				if ev.Usage != nil {
					u := arandu.Usage{
						InputTokens:  inputTokens,
						OutputTokens: ev.Usage.OutputTokens,
						TotalTokens:  inputTokens + ev.Usage.OutputTokens,
					}
					sc.Usage = &u
				}
				select {
				case ch <- sc:
				case <-ctx.Done():
					return
				}
			case "error":
				msg := "unknown stream error"
				if ev.Error != nil {
					msg = ev.Error.Message
				}
				select {
				case ch <- arandu.StreamChunk{Err: fmt.Errorf("anthropic: %s", msg)}:
				case <-ctx.Done():
				}
				return
			}
		}

		if scanErr := scanner.Err(); scanErr != nil {
			select {
			case ch <- arandu.StreamChunk{Err: fmt.Errorf("anthropic: read SSE stream: %w", scanErr)}:
			case <-ctx.Done():
			}
		}
	}()

	return ch, nil
}

func (c *Client) setHeaders(req *http.Request) {
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("anthropic-version", anthropicVersion)
	if c.APIKey != "" {
		req.Header.Set("x-api-key", c.APIKey)
	}
}

func isRetryableHTTP(err error) bool {
	return errors.Is(err, shared.ErrRateLimited) || errors.Is(err, shared.ErrProviderUnavailable)
}

func buildRequest(req arandu.CompletionRequest, stream bool) messagesRequest {
	maxTokens := defaultMaxTokens
	if req.MaxOutputTokens != nil && *req.MaxOutputTokens > 0 {
		maxTokens = *req.MaxOutputTokens
	}

	var sysParts []string
	var msgs []apiMessage
	for _, m := range req.Messages {
		switch m.Role {
		case arandu.RoleSystem:
			if m.Content != "" {
				sysParts = append(sysParts, m.Content)
			}
		case arandu.RoleUser:
			var blocks []contentBlock
			if m.Content != "" {
				blocks = append(blocks, contentBlock{Type: "text", Text: m.Content})
			}
			for _, p := range m.Parts {
				switch p.Kind {
				case arandu.PartText:
					if p.Text != "" {
						blocks = append(blocks, contentBlock{Type: "text", Text: p.Text})
					}
				case arandu.PartData:
					if len(p.Data) > 0 {
						blocks = append(blocks, contentBlock{Type: "text", Text: string(p.Data)})
					}
				case arandu.PartRef:
					blocks = append(blocks, contentBlock{Type: "text", Text: fmt.Sprintf("[ref:%s %s]", p.RefID, p.SourceURI)})
				case arandu.PartImageURL:
					imgURL := p.SourceURI
					if imgURL == "" {
						imgURL = p.Text
					}
					if imgURL != "" {
						blocks = append(blocks, contentBlock{Type: "image", Source: &imageSource{Type: "url", URL: imgURL}})
					}
				}
			}
			if len(blocks) == 0 {
				blocks = []contentBlock{{Type: "text", Text: ""}}
			}
			msgs = append(msgs, apiMessage{
				Role:    "user",
				Content: blocks,
			})
		case arandu.RoleAssistant:
			var blocks []contentBlock
			if m.Content != "" {
				blocks = append(blocks, contentBlock{Type: "text", Text: m.Content})
			}
			for _, tc := range m.ToolCalls {
				input := tc.Arguments
				if len(input) == 0 {
					input = json.RawMessage(`{}`)
				}
				blocks = append(blocks, contentBlock{
					Type:  "tool_use",
					ID:    tc.ID,
					Name:  tc.Name,
					Input: input,
				})
			}
			if len(blocks) > 0 {
				msgs = append(msgs, apiMessage{Role: "assistant", Content: blocks})
			}
		case arandu.RoleTool:
			msgs = append(msgs, apiMessage{
				Role: "user",
				Content: []contentBlock{{
					Type:      "tool_result",
					ToolUseID: m.ToolCallID,
					Content:   m.Content,
				}},
			})
		}
	}

	tools := make([]apiTool, 0, len(req.Tools))
	for _, t := range req.Tools {
		tools = append(tools, apiTool{
			Name:        t.Name,
			Description: t.Description,
			InputSchema: t.Parameters,
		})
	}

	return messagesRequest{
		Model:         req.Model,
		MaxTokens:     maxTokens,
		System:        strings.Join(sysParts, "\n\n"),
		Messages:      msgs,
		Tools:         tools,
		StopSequences: req.Stop,
		Temperature:   req.Temperature,
		Stream:        stream,
	}
}

func parseResponse(r messagesResponse) arandu.Completion {
	comp := arandu.Completion{
		FinishReason: r.StopReason,
		Usage: arandu.Usage{
			InputTokens:  r.Usage.InputTokens,
			OutputTokens: r.Usage.OutputTokens,
			TotalTokens:  r.Usage.InputTokens + r.Usage.OutputTokens,
		},
	}
	var text strings.Builder
	var thinking strings.Builder
	for i := range r.Content {
		b := &r.Content[i]
		switch b.Type {
		case "text":
			text.WriteString(b.Text)
		case "thinking":
			thinking.WriteString(b.Thinking)
		case "tool_use":
			comp.ToolCalls = append(comp.ToolCalls, arandu.ToolCall{
				Index:     len(comp.ToolCalls),
				ID:        b.ID,
				Name:      b.Name,
				Arguments: b.Input,
			})
		}
	}
	comp.Text = text.String()
	comp.Reasoning = thinking.String()
	return comp
}

type messagesRequest struct {
	Model         string       `json:"model"`
	MaxTokens     int          `json:"max_tokens"`
	System        string       `json:"system,omitempty"`
	Messages      []apiMessage `json:"messages"`
	Tools         []apiTool    `json:"tools,omitempty"`
	StopSequences []string     `json:"stop_sequences,omitempty"`
	Temperature   *float64     `json:"temperature,omitempty"`
	Stream        bool         `json:"stream,omitempty"`
}

type apiMessage struct {
	Role    string         `json:"role"`
	Content []contentBlock `json:"content"`
}

type contentBlock struct {
	Type      string          `json:"type"`
	Text      string          `json:"text,omitempty"`
	Thinking  string          `json:"thinking,omitempty"`
	ID        string          `json:"id,omitempty"`
	Name      string          `json:"name,omitempty"`
	Input     json.RawMessage `json:"input,omitempty"`
	ToolUseID string          `json:"tool_use_id,omitempty"`
	Content   string          `json:"content,omitempty"`
	Source    *imageSource    `json:"source,omitempty"`
}

type imageSource struct {
	Type string `json:"type"`
	URL  string `json:"url"`
}

type apiTool struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	InputSchema json.RawMessage `json:"input_schema"`
}

type messagesResponse struct {
	Content    []contentBlock `json:"content"`
	StopReason string         `json:"stop_reason"`
	Usage      apiUsage       `json:"usage"`
}

type apiUsage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

type streamEvent struct {
	Type         string            `json:"type"`
	Index        int               `json:"index"`
	Message      *messagesResponse `json:"message,omitempty"`
	ContentBlock *contentBlock     `json:"content_block,omitempty"`
	Delta        *streamDelta      `json:"delta,omitempty"`
	Usage        *apiUsage         `json:"usage,omitempty"`
	Error        *streamError      `json:"error,omitempty"`
}

type streamDelta struct {
	Type        string `json:"type"`
	Text        string `json:"text"`
	Thinking    string `json:"thinking"`
	PartialJSON string `json:"partial_json"`
	StopReason  string `json:"stop_reason"`
}

type streamError struct {
	Message string `json:"message"`
}
