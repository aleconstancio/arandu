// Package gemini implements an LLMClient for Google Gemini's native API.
// It translates between Thoth's message/tool types and Gemini's Content/FunctionCall format.
package gemini

import (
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
	defaultBaseURL  = "https://generativelanguage.googleapis.com/v1beta"
	defaultTimeout  = 30 * time.Second
	generatePathFmt = "/models/%s:generateContent"
)

var _ llmiface.LLMClient = (*Client)(nil)

type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
	logger     *slog.Logger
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

func (c *Client) doRequest(ctx context.Context, model string, reqBody geminiRequest) (llmiface.Completion, error) {
	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return llmiface.Completion{}, fmt.Errorf("marshal request: %w", err)
	}

	url := c.baseURL + fmt.Sprintf(generatePathFmt, model)
	if model == "" {
		return llmiface.Completion{}, fmt.Errorf("model is required")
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
	defer resp.Body.Close()

	if err := c.checkHTTPError(resp); err != nil {
		return llmiface.Completion{}, err
	}

	var result geminiResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return llmiface.Completion{}, fmt.Errorf("decode response: %w", err)
	}

	return c.toCompletion(result), nil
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
	req := geminiRequest{
		GenerationConfig: &geminiGenerationConfig{},
	}

	if len(stop) > 0 {
		req.GenerationConfig.StopSequences = stop
	}
	if opts.Temperature != nil {
		req.GenerationConfig.Temperature = opts.Temperature
	}
	if opts.MaxOutputTokens != nil {
		req.GenerationConfig.MaxOutputTokens = opts.MaxOutputTokens
	}
	if opts.ResponseMimeType != "" {
		req.GenerationConfig.ResponseMimeType = opts.ResponseMimeType
	}
	if opts.ResponseSchema != nil {
		req.GenerationConfig.ResponseSchema = opts.ResponseSchema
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
				ID:   part.FunctionCall.Name,
				Type: "function",
				Function: llmiface.FunctionCall{
					Name:      part.FunctionCall.Name,
					Arguments: string(argsJSON),
				},
			})
		}
	}

	return comp
}

// Gemini JSON types

type geminiRequest struct {
	SystemInstruction *geminiContent          `json:"systemInstruction,omitempty"`
	Contents          []geminiContent         `json:"contents"`
	Tools             []geminiTool            `json:"tools,omitempty"`
	GenerationConfig  *geminiGenerationConfig `json:"generationConfig,omitempty"`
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
	Candidates []geminiCandidate `json:"candidates"`
}

type geminiCandidate struct {
	Content      *geminiContent `json:"content"`
	FinishReason string         `json:"finishReason"`
}
