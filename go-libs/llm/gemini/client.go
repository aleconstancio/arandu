// Package gemini implements an LLMClient for Google Gemini's native API.
// It translates between Thoth's message/tool types and Gemini's Content/FunctionCall format.
package gemini

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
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
	defaultBaseURL    = "https://generativelanguage.googleapis.com/v1beta"
	defaultTimeout    = 60 * time.Second
	generatePathFmt   = "/models/%s:generateContent"
	maxRetries        = 3
	initialBackoff    = 1 * time.Second
)

var defaultSafetySettings = []geminiSafetySetting{
	{Category: "HARM_CATEGORY_HARASSMENT", Threshold: "BLOCK_MEDIUM_AND_ABOVE"},
	{Category: "HARM_CATEGORY_HATE_SPEECH", Threshold: "BLOCK_MEDIUM_AND_ABOVE"},
	{Category: "HARM_CATEGORY_SEXUALLY_EXPLICIT", Threshold: "BLOCK_MEDIUM_AND_ABOVE"},
	{Category: "HARM_CATEGORY_DANGEROUS_CONTENT", Threshold: "BLOCK_MEDIUM_AND_ABOVE"},
}

var _ llmiface.LLMClient = (*Client)(nil)

type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
	logger     *slog.Logger
}

func (c *Client) log() *slog.Logger {
	if c.logger != nil {
		return c.logger
	}
	return slog.Default()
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
		logger:     slog.Default().With("provider", "gemini"),
	}, nil
}

func (c *Client) Complete(ctx context.Context, messages []llmiface.Message, stop []string, opts llmiface.RequestOptions) (llmiface.Completion, error) {
	reqBody, err := c.buildRequest(messages, stop, opts)
	if err != nil {
		return llmiface.Completion{}, fmt.Errorf("build request: %w", err)
	}

	return c.doRequest(ctx, opts.Model, reqBody)
}

func (c *Client) CompleteStream(ctx context.Context, messages []llmiface.Message, stop []string, opts llmiface.RequestOptions) (<-chan llmiface.StreamChunk, error) {
	reqBody, err := c.buildRequest(messages, stop, opts)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	model := opts.Model
	if model == "" {
		return nil, fmt.Errorf("model is required")
	}

	url := c.baseURL + fmt.Sprintf("/models/%s:streamGenerateContent?alt=sse", model)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", c.apiKey)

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

		buf := make([]byte, 0, 4096)
		tmp := make([]byte, 1024)

		for {
			n, readErr := resp.Body.Read(tmp)
			if n > 0 {
				buf = append(buf, tmp[:n]...)
				// Process complete SSE events
				for {
					idx := bytes.Index(buf, []byte("\n\n"))
					if idx < 0 {
						break
					}
					event := buf[:idx]
					buf = buf[idx+2:]

					if len(event) == 0 {
						continue
					}

					// Extract data field
					lines := bytes.Split(event, []byte("\n"))
					for _, line := range lines {
						if bytes.HasPrefix(line, []byte("data: ")) {
							data := bytes.TrimPrefix(line, []byte("data: "))
							if bytes.Equal(data, []byte("[DONE]")) {
								return
							}

							var geminiResp geminiResponse
							if err := json.Unmarshal(data, &geminiResp); err != nil {
								c.log().Warn("failed to parse SSE chunk", "error", err)
								continue
							}

							sc := llmiface.StreamChunk{}
							if len(geminiResp.Candidates) > 0 {
								candidate := geminiResp.Candidates[0]
								if candidate.FinishReason != "" {
									sc.FinishReason = strings.ToLower(candidate.FinishReason)
								}
								if candidate.Content != nil {
									for _, part := range candidate.Content.Parts {
										if part.Text != "" {
											sc.Delta += part.Text
										}
										if part.FunctionCall != nil {
											argsJSON, _ := json.Marshal(part.FunctionCall.Args)
											sc.ToolCalls = append(sc.ToolCalls, llmiface.ToolCall{
												ID:   fmt.Sprintf("%s#%d", part.FunctionCall.Name, len(sc.ToolCalls)),
												Type: "function",
												Function: llmiface.FunctionCall{
													Name:      part.FunctionCall.Name,
													Arguments: string(argsJSON),
												},
											})
										}
									}
								}
							}

							select {
							case ch <- sc:
							case <-ctx.Done():
								return
							}
						}
					}
				}
			}
			if readErr != nil {
				break
			}
		}
	}()

	return ch, nil
}

func (c *Client) doRequest(ctx context.Context, model string, reqBody geminiRequest) (llmiface.Completion, error) {
	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return llmiface.Completion{}, fmt.Errorf("marshal request: %w", err)
	}

	if model == "" {
		return llmiface.Completion{}, fmt.Errorf("model is required")
	}

	url := c.baseURL + fmt.Sprintf(generatePathFmt, model)

	var lastErr error
	for attempt := 0; attempt < maxRetries; attempt++ {
		if attempt > 0 {
			backoff := initialBackoff * (1 << uint(attempt-1))
			c.log().Debug("retrying gemini request", "attempt", attempt+1, "backoff", backoff)
			select {
			case <-ctx.Done():
				return llmiface.Completion{}, ctx.Err()
			case <-time.After(backoff):
			}
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
		if err != nil {
			return llmiface.Completion{}, fmt.Errorf("create request: %w", err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("x-goog-api-key", c.apiKey)

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return llmiface.Completion{}, fmt.Errorf("http request: %w", err)
		}

		if err := c.checkHTTPError(resp); err != nil {
			resp.Body.Close()
			if errors.Is(err, shared.ErrRateLimited) || errors.Is(err, shared.ErrProviderUnavailable) {
				lastErr = err
				continue
			}
			return llmiface.Completion{}, err
		}

		var result geminiResponse
		if decodeErr := json.NewDecoder(resp.Body).Decode(&result); decodeErr != nil {
			resp.Body.Close()
			return llmiface.Completion{}, fmt.Errorf("decode response: %w", decodeErr)
		}
		resp.Body.Close()

		if result.PromptFeedback != nil && result.PromptFeedback.BlockReason != "" {
			return llmiface.Completion{}, fmt.Errorf("content blocked: %s", result.PromptFeedback.BlockReason)
		}

		return c.toCompletion(result), nil
	}

	return llmiface.Completion{}, fmt.Errorf("request failed after %d retries: %w", maxRetries, lastErr)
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

func (c *Client) buildRequest(messages []llmiface.Message, stop []string, opts llmiface.RequestOptions) (geminiRequest, error) {
	genCfg := &geminiGenerationConfig{}
	if opts.Temperature != nil {
		genCfg.Temperature = opts.Temperature
	}
	if opts.MaxOutputTokens != nil {
		genCfg.MaxOutputTokens = opts.MaxOutputTokens
	} else {
		maxTokens := 8192
		genCfg.MaxOutputTokens = &maxTokens
	}
	if opts.ResponseMimeType != "" {
		genCfg.ResponseMimeType = opts.ResponseMimeType
	}
	if opts.ResponseSchema != nil {
		genCfg.ResponseSchema = opts.ResponseSchema
	}
	if len(stop) > 0 {
		genCfg.StopSequences = stop
	}

	req := geminiRequest{
		GenerationConfig: genCfg,
		SafetySettings:   defaultSafetySettings,
	}

	// System message → systemInstruction
	for _, msg := range messages {
		if msg.Role == "system" {
			parts, err := contentToParts(msg.Content)
			if err != nil {
				return geminiRequest{}, fmt.Errorf("convert system content: %w", err)
			}
			req.SystemInstruction = &geminiContent{
				Parts: parts,
			}
			break
		}
	}

	// Non-system messages → contents
	for _, msg := range messages {
		if msg.Role == "system" {
			continue
		}

		content, err := c.messageToContent(msg)
		if err != nil {
			return geminiRequest{}, fmt.Errorf("convert message: %w", err)
		}
		req.Contents = append(req.Contents, content)
	}

	// Tools → functionDeclarations
	if len(opts.Tools) > 0 {
		decls := make([]geminiFunctionDeclaration, 0, len(opts.Tools))
		for _, t := range opts.Tools {
			decls = append(decls, geminiFunctionDeclaration{
				Name:        t.Function.Name,
				Description: t.Function.Description,
				Parameters:  t.Function.Parameters,
			})
		}
		req.Tools = []geminiTool{{FunctionDeclarations: decls}}
	}

	return req, nil
}

func (c *Client) messageToContent(msg llmiface.Message) (geminiContent, error) {
	gc := geminiContent{}

	switch msg.Role {
	case "user":
		gc.Role = "user"
	case "assistant":
		gc.Role = "model"
	case "tool":
		gc.Role = "user"
	default:
		gc.Role = msg.Role
	}

	if msg.Role == "tool" {
		outputBytes, err := json.Marshal(msg.Content)
		if err != nil {
			return geminiContent{}, fmt.Errorf("marshal tool result: %w", err)
		}
		var outputVal any
		if err := json.Unmarshal(outputBytes, &outputVal); err != nil {
			outputVal = msg.Content
		}

		respName := msg.ToolCallID
		if respName == "" {
			respName = msg.Name
		}

		gc.Parts = []geminiPart{{
			FunctionResponse: &geminiFunctionResponse{
				Name:     respName,
				Response: outputVal,
			},
		}}
		return gc, nil
	}

	parts, err := contentToParts(msg.Content)
	if err != nil {
		return geminiContent{}, fmt.Errorf("convert content: %w", err)
	}
	gc.Parts = parts

	for _, tc := range msg.ToolCalls {
		var argsVal any
		if tc.Function.Arguments != "" {
			if err := json.Unmarshal([]byte(tc.Function.Arguments), &argsVal); err != nil {
				return geminiContent{}, fmt.Errorf("unmarshal tool call arguments: %w", err)
			}
		}

		gc.Parts = append(gc.Parts, geminiPart{
			FunctionCall: &geminiFunctionCall{
				Name: tc.Function.Name,
				Args: argsVal,
			},
		})
	}

	return gc, nil
}

func contentToParts(content interface{}) ([]geminiPart, error) {
	if content == nil {
		return nil, nil
	}

	switch v := content.(type) {
	case string:
		if v != "" {
			return []geminiPart{{Text: v}}, nil
		}
		return nil, nil
	default:
		b, err := json.Marshal(v)
		if err != nil {
			return nil, fmt.Errorf("marshal content: %w", err)
		}
		s := string(b)
		if s != "" && s != "null" {
			return []geminiPart{{Text: s}}, nil
		}
		return nil, nil
	}
}

func (c *Client) toCompletion(resp geminiResponse) llmiface.Completion {
	comp := llmiface.Completion{}

	if len(resp.Candidates) == 0 {
		return comp
	}

	candidate := resp.Candidates[0]
	comp.FinishReason = strings.ToLower(candidate.FinishReason)

	if candidate.Content == nil {
		return comp
	}

	var funcCallIdx int
	for _, part := range candidate.Content.Parts {
		if part.Text != "" {
			comp.Text += part.Text
		}
		if part.FunctionCall != nil {
			argsJSON, err := json.Marshal(part.FunctionCall.Args)
			if err != nil {
				argsJSON = []byte("{}")
			}
			comp.ToolCalls = append(comp.ToolCalls, llmiface.ToolCall{
				ID:   fmt.Sprintf("%s#%d", part.FunctionCall.Name, funcCallIdx),
				Type: "function",
				Function: llmiface.FunctionCall{
					Name:      part.FunctionCall.Name,
					Arguments: string(argsJSON),
				},
			})
			funcCallIdx++
		}
	}

	return comp
}

// Gemini JSON types

type geminiRequest struct {
	SystemInstruction *geminiContent          `json:"systemInstruction,omitempty"`
	Contents          []geminiContent         `json:"contents"`
	Tools             []geminiTool            `json:"tools,omitempty"`
	SafetySettings    []geminiSafetySetting   `json:"safetySettings,omitempty"`
	GenerationConfig  *geminiGenerationConfig `json:"generationConfig,omitempty"`
}

type geminiSafetySetting struct {
	Category  string `json:"category"`
	Threshold string `json:"threshold"`
}

type geminiContent struct {
	Role  string       `json:"role,omitempty"`
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	Text             string                  `json:"text,omitempty"`
	FunctionCall     *geminiFunctionCall     `json:"functionCall,omitempty"`
	FunctionResponse *geminiFunctionResponse `json:"functionResponse,omitempty"`
}

type geminiFunctionCall struct {
	Name string `json:"name"`
	Args any    `json:"args,omitempty"`
}

type geminiFunctionResponse struct {
	Name     string `json:"name"`
	Response any    `json:"response"`
}

type geminiTool struct {
	FunctionDeclarations []geminiFunctionDeclaration `json:"functionDeclarations"`
}

type geminiFunctionDeclaration struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Parameters  any    `json:"parameters,omitempty"`
}

type geminiGenerationConfig struct {
	Temperature      *float64  `json:"temperature,omitempty"`
	MaxOutputTokens  *int      `json:"maxOutputTokens,omitempty"`
	StopSequences    []string  `json:"stopSequences,omitempty"`
	ResponseMimeType string    `json:"responseMimeType,omitempty"`
	ResponseSchema   any       `json:"responseSchema,omitempty"`
}

type geminiResponse struct {
	Candidates     []geminiCandidate  `json:"candidates"`
	PromptFeedback *geminiPromptFeedback `json:"promptFeedback,omitempty"`
}

type geminiPromptFeedback struct {
	BlockReason string `json:"blockReason"`
}

type geminiCandidate struct {
	Content       *geminiContent `json:"content"`
	FinishReason  string         `json:"finishReason"`
	SafetyRatings []geminiSafetyRating `json:"safetyRatings,omitempty"`
}

type geminiSafetyRating struct {
	Category    string `json:"category"`
	Probability string `json:"probability"`
	Blocked     bool   `json:"blocked"`
}
