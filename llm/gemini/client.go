// Package gemini implements an LLMClient for Google Gemini's native API.
// It translates between Arandu's message/tool types and Gemini's Content/FunctionCall format.
package gemini

import (
	"bufio"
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

	"github.com/aleconstancio/arandu"
	shared "github.com/aleconstancio/arandu/internal/httpx"
	"github.com/aleconstancio/arandu/internal/retry"
	"github.com/aleconstancio/arandu/llm"
)

const (
	defaultBaseURL  = "https://generativelanguage.googleapis.com/v1beta"
	defaultTimeout  = 60 * time.Second
	generatePathFmt = "/models/%s:generateContent"
	maxRetries      = 3
	initialBackoff  = 1 * time.Second
)

var defaultSafetySettings = []geminiSafetySetting{
	{Category: "HARM_CATEGORY_HARASSMENT", Threshold: "BLOCK_MEDIUM_AND_ABOVE"},
	{Category: "HARM_CATEGORY_HATE_SPEECH", Threshold: "BLOCK_MEDIUM_AND_ABOVE"},
	{Category: "HARM_CATEGORY_SEXUALLY_EXPLICIT", Threshold: "BLOCK_MEDIUM_AND_ABOVE"},
	{Category: "HARM_CATEGORY_DANGEROUS_CONTENT", Threshold: "BLOCK_MEDIUM_AND_ABOVE"},
}

var _ arandu.StreamModel = (*Client)(nil)

// Client implements the type contract.
type Client struct {
	shared.BaseHTTPClient
}

func (c *Client) log() *slog.Logger {
	if c.Logger != nil {
		return c.Logger
	}
	return slog.Default()
}

// NewClient creates a Google Gemini client implementing arandu.StreamModel.
func NewClient(cfg llm.ProviderConfig) (*Client, error) {
	baseURL := cfg.BaseURL
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	baseURL = strings.TrimSuffix(baseURL, "/")

	return &Client{
		BaseHTTPClient: shared.BaseHTTPClient{
			BaseURL:    baseURL,
			APIKey:     cfg.APIKey,
			HTTPClient: shared.NewHTTPClient(defaultTimeout),
			Logger:     slog.Default().With("provider", "gemini"),
		},
	}, nil
}

// Complete executes a synchronous Gemini completion.
func (c *Client) Complete(ctx context.Context, req arandu.CompletionRequest) (arandu.Completion, error) {
	reqBody, err := c.buildRequest(req)
	if err != nil {
		return arandu.Completion{}, fmt.Errorf("build request: %w", err)
	}

	return c.doRequest(ctx, req.Model, reqBody)
}

// Stream executes a streaming Gemini completion.
func (c *Client) Stream(ctx context.Context, req arandu.CompletionRequest) (<-chan arandu.StreamChunk, error) {
	reqBody, err := c.buildRequest(req)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	model := req.Model
	if model == "" {
		return nil, fmt.Errorf("model is required")
	}

	url := c.BaseURL + fmt.Sprintf("/models/%s:streamGenerateContent?alt=sse", model)

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-goog-api-key", c.APIKey)

	resp, err := c.HTTPClient.Do(httpReq) //nolint:bodyclose // closed on error or in streaming goroutine
	if err != nil {
		return nil, fmt.Errorf("http request: %w", err)
	}

	if err := shared.CheckHTTPError(resp); err != nil {
		_ = resp.Body.Close()
		return nil, err
	}

	ch := make(chan arandu.StreamChunk, 64)
	go func() {
		defer func() { _ = resp.Body.Close() }()
		defer close(ch)

		scanner := bufio.NewScanner(resp.Body)
		scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
		toolCallSeq := 0

		for scanner.Scan() {
			line := scanner.Text()
			if line == "" || strings.HasPrefix(line, ":") {
				continue
			}
			var dataStr string
			switch {
			case strings.HasPrefix(line, "data: "):
				dataStr = strings.TrimPrefix(line, "data: ")
			case strings.HasPrefix(line, "data:"):
				dataStr = strings.TrimPrefix(line, "data:")
			default:
				continue
			}
			if dataStr == "[DONE]" {
				return
			}

			var geminiResp geminiResponse
			if err := json.Unmarshal([]byte(dataStr), &geminiResp); err != nil {
				c.log().Warn("failed to parse SSE chunk", "error", err)
				continue
			}

			sc := arandu.StreamChunk{}
			if len(geminiResp.Candidates) > 0 {
				candidate := geminiResp.Candidates[0]
				if candidate.FinishReason != "" {
					sc.FinishReason = strings.ToLower(candidate.FinishReason)
				}
				if candidate.Content != nil {
					for _, part := range candidate.Content.Parts {
						if part.Text != "" {
							sc.TextDelta += part.Text
						}
						if part.FunctionCall != nil {
							argsJSON, _ := json.Marshal(part.FunctionCall.Args)
							sc.ToolCalls = append(sc.ToolCalls, arandu.ToolCall{
								Index:     toolCallSeq,
								ID:        fmt.Sprintf("%s#%d", part.FunctionCall.Name, toolCallSeq),
								Name:      part.FunctionCall.Name,
								Arguments: argsJSON,
							})
							toolCallSeq++
						}
					}
				}
			}
			if geminiResp.UsageMetadata != nil {
				u := arandu.Usage{
					InputTokens:  geminiResp.UsageMetadata.PromptTokenCount,
					OutputTokens: geminiResp.UsageMetadata.CandidatesTokenCount,
					TotalTokens:  geminiResp.UsageMetadata.TotalTokenCount,
				}
				sc.Usage = &u
			}
			if sc.TextDelta == "" && len(sc.ToolCalls) == 0 && sc.FinishReason == "" && sc.Usage == nil {
				continue
			}

			select {
			case ch <- sc:
			case <-ctx.Done():
				return
			}
		}

		if scanErr := scanner.Err(); scanErr != nil && !errors.Is(scanErr, io.EOF) {
			select {
			case ch <- arandu.StreamChunk{Err: fmt.Errorf("gemini: read SSE stream: %w", scanErr)}:
			case <-ctx.Done():
			}
		}
	}()

	return ch, nil
}

func (c *Client) doRequest(ctx context.Context, model string, reqBody geminiRequest) (arandu.Completion, error) {
	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return arandu.Completion{}, fmt.Errorf("marshal request: %w", err)
	}

	if model == "" {
		return arandu.Completion{}, fmt.Errorf("model is required")
	}

	url := c.BaseURL + fmt.Sprintf(generatePathFmt, model)

	var result arandu.Completion
	err = retry.Do(ctx, retry.Config{
		MaxAttempts: maxRetries,
		BaseDelay:   initialBackoff,
		Jitter:      true,
	}, func() error {
		req, reqErr := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
		if reqErr != nil {
			return fmt.Errorf("create request: %w", reqErr)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("x-goog-api-key", c.APIKey)

		resp, reqErr := c.HTTPClient.Do(req)
		if reqErr != nil {
			return fmt.Errorf("http request: %w", reqErr)
		}
		defer func() { _ = resp.Body.Close() }()

		if checkErr := shared.CheckHTTPError(resp); checkErr != nil {
			return checkErr
		}

		var geminiResp geminiResponse
		if decodeErr := json.NewDecoder(resp.Body).Decode(&geminiResp); decodeErr != nil {
			return fmt.Errorf("decode response: %w", decodeErr)
		}

		if geminiResp.PromptFeedback != nil && geminiResp.PromptFeedback.BlockReason != "" {
			return fmt.Errorf("content blocked: %s", geminiResp.PromptFeedback.BlockReason)
		}

		result = c.toCompletion(geminiResp)
		return nil
	})

	return result, err
}

func (c *Client) buildRequest(reqIn arandu.CompletionRequest) (geminiRequest, error) {
	genCfg := &geminiGenerationConfig{}
	if reqIn.Temperature != nil {
		genCfg.Temperature = reqIn.Temperature
	}
	if reqIn.MaxOutputTokens != nil {
		genCfg.MaxOutputTokens = reqIn.MaxOutputTokens
	} else {
		maxTokens := 8192
		genCfg.MaxOutputTokens = &maxTokens
	}
	if len(reqIn.ResponseSchema) > 0 {
		genCfg.ResponseMimeType = "application/json"
		var schemaObj any
		if err := json.Unmarshal(reqIn.ResponseSchema, &schemaObj); err == nil {
			genCfg.ResponseSchema = schemaObj
		}
	}
	if len(reqIn.Stop) > 0 {
		genCfg.StopSequences = reqIn.Stop
	}

	req := geminiRequest{
		GenerationConfig: genCfg,
		SafetySettings:   defaultSafetySettings,
	}

	for _, msg := range reqIn.Messages {
		if msg.Role == arandu.RoleSystem {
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

	for _, msg := range reqIn.Messages {
		if msg.Role == arandu.RoleSystem {
			continue
		}

		content, err := c.messageToContent(msg)
		if err != nil {
			return geminiRequest{}, fmt.Errorf("convert message: %w", err)
		}
		req.Contents = append(req.Contents, content)
	}

	if len(reqIn.Tools) > 0 {
		decls := make([]geminiFunctionDeclaration, 0, len(reqIn.Tools))
		for _, t := range reqIn.Tools {
			var params any
			if len(t.Parameters) > 0 {
				_ = json.Unmarshal(t.Parameters, &params)
			}
			decls = append(decls, geminiFunctionDeclaration{
				Name:        t.Name,
				Description: t.Description,
				Parameters:  params,
			})
		}
		req.Tools = []geminiTool{{FunctionDeclarations: decls}}
	}

	return req, nil
}

func (c *Client) messageToContent(msg arandu.Message) (geminiContent, error) {
	gc := geminiContent{}

	switch msg.Role {
	case "user":
		gc.Role = "user"
	case "assistant":
		gc.Role = "model"
	case "tool":
		gc.Role = "user"
	default:
		gc.Role = string(msg.Role)
	}

	if msg.Role == arandu.RoleTool {
		var outputObj map[string]any
		if err := json.Unmarshal([]byte(msg.Content), &outputObj); err != nil {
			outputObj = map[string]any{"result": msg.Content}
		}

		respName := msg.Name
		if respName == "" {
			respName = msg.ToolCallID
		}

		gc.Parts = []geminiPart{{
			FunctionResponse: &geminiFunctionResponse{
				Name:     respName,
				Response: outputObj,
			},
		}}
		return gc, nil
	}

	parts, err := contentToParts(msg.Content)
	if err != nil {
		return geminiContent{}, fmt.Errorf("convert content: %w", err)
	}
	for _, p := range msg.Parts {
		switch p.Kind {
		case arandu.PartText:
			if p.Text != "" {
				parts = append(parts, geminiPart{Text: p.Text})
			}
		case arandu.PartData:
			if len(p.Data) > 0 {
				parts = append(parts, geminiPart{Text: string(p.Data)})
			}
		case arandu.PartRef:
			parts = append(parts, geminiPart{Text: fmt.Sprintf("[ref:%s %s]", p.RefID, p.SourceURI)})
		case arandu.PartImageURL:
			imgURL := p.SourceURI
			if imgURL == "" {
				imgURL = p.Text
			}
			if imgURL != "" {
				parts = append(parts, geminiPart{FileData: &geminiFileData{MimeType: "image/*", FileURI: imgURL}})
			}
		}
	}
	gc.Parts = parts

	for _, tc := range msg.ToolCalls {
		var argsVal any
		if len(tc.Arguments) > 0 {
			if err := json.Unmarshal(tc.Arguments, &argsVal); err != nil {
				return geminiContent{}, fmt.Errorf("unmarshal tool call arguments: %w", err)
			}
		}

		gc.Parts = append(gc.Parts, geminiPart{
			FunctionCall: &geminiFunctionCall{
				Name: tc.Name,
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

func (c *Client) toCompletion(resp geminiResponse) arandu.Completion {
	comp := arandu.Completion{}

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
			comp.ToolCalls = append(comp.ToolCalls, arandu.ToolCall{
				ID:        fmt.Sprintf("%s#%d", part.FunctionCall.Name, funcCallIdx),
				Name:      part.FunctionCall.Name,
				Arguments: argsJSON,
			})
			funcCallIdx++
		}
	}

	if resp.UsageMetadata != nil {
		comp.Usage = arandu.Usage{
			InputTokens:  resp.UsageMetadata.PromptTokenCount,
			OutputTokens: resp.UsageMetadata.CandidatesTokenCount,
			TotalTokens:  resp.UsageMetadata.TotalTokenCount,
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
	FileData         *geminiFileData         `json:"fileData,omitempty"`
}

type geminiFileData struct {
	MimeType string `json:"mimeType,omitempty"`
	FileURI  string `json:"fileUri"`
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
	Temperature      *float64 `json:"temperature,omitempty"`
	MaxOutputTokens  *int     `json:"maxOutputTokens,omitempty"`
	StopSequences    []string `json:"stopSequences,omitempty"`
	ResponseMimeType string   `json:"responseMimeType,omitempty"`
	ResponseSchema   any      `json:"responseSchema,omitempty"`
}

type geminiResponse struct {
	Candidates     []geminiCandidate     `json:"candidates"`
	UsageMetadata  *geminiUsageMetadata  `json:"usageMetadata,omitempty"`
	PromptFeedback *geminiPromptFeedback `json:"promptFeedback,omitempty"`
}

type geminiUsageMetadata struct {
	PromptTokenCount     int `json:"promptTokenCount"`
	CandidatesTokenCount int `json:"candidatesTokenCount"`
	TotalTokenCount      int `json:"totalTokenCount"`
}

type geminiPromptFeedback struct {
	BlockReason string `json:"blockReason"`
}

type geminiCandidate struct {
	Content       *geminiContent       `json:"content"`
	FinishReason  string               `json:"finishReason"`
	SafetyRatings []geminiSafetyRating `json:"safetyRatings,omitempty"`
}

type geminiSafetyRating struct {
	Category    string `json:"category"`
	Probability string `json:"probability"`
	Blocked     bool   `json:"blocked"`
}
