/*
 * Copyright (c) 2026 Arandu Engine
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */

package jev

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Client is the HTTP client for the TypeSafe Jev System One decision API.
type Client struct {
	baseURL    string
	apiKey     string
	model      string
	httpClient *http.Client
}

// Option configures a Client.
type Option func(*Client)

// WithBaseURL sets the base endpoint URL.
func WithBaseURL(baseURL string) Option {
	return func(c *Client) {
		c.baseURL = baseURL
	}
}

// WithAPIKey sets the API authentication key.
func WithAPIKey(apiKey string) Option {
	return func(c *Client) {
		c.apiKey = apiKey
	}
}

// WithModel sets the model identifier to use in requests.
func WithModel(model string) Option {
	return func(c *Client) {
		c.model = model
	}
}

// WithHTTPClient sets a custom HTTP client.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) {
		c.httpClient = httpClient
	}
}

// NewClient initializes a new Jev client with default options.
func NewClient(opts ...Option) *Client {
	c := &Client{
		baseURL: DefaultOpenRouterBaseURL,
		model:   Model,
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// Evaluate sends a System One evaluation request to the configured backend.
func (c *Client) Evaluate(ctx context.Context, req Request) (*Response, error) {
	var endpoint string
	if strings.Contains(c.baseURL, "openrouter.ai") {
		if strings.HasSuffix(c.baseURL, "/v1/systemone") || strings.HasSuffix(c.baseURL, "/api/v1/systemone") {
			endpoint = c.baseURL
		} else {
			endpoint = strings.TrimRight(c.baseURL, "/") + "/api/v1/systemone"
		}
	} else {
		if strings.HasSuffix(c.baseURL, "/v1/systemone") {
			endpoint = c.baseURL
		} else {
			endpoint = strings.TrimRight(c.baseURL, "/") + "/v1/systemone"
		}
	}

	if req.Model == "" {
		req.Model = c.model
	}

	bodyBytes, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("jev marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("jev create http request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	if c.apiKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	}
	if strings.Contains(c.baseURL, "openrouter.ai") {
		httpReq.Header.Set("HTTP-Referer", "https://urupedev.org")
		httpReq.Header.Set("X-Title", "Arandu")
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("jev do request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		errBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("jev evaluate status %d: %s", resp.StatusCode, string(errBody))
	}

	var response Response
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("jev decode response: %w", err)
	}

	return &response, nil
}

// DecideNoul implements gating.DecisionDecider, evaluating a yes/no question.
func (c *Client) DecideNoul(ctx context.Context, state, question string) (float64, error) {
	req := Request{
		State: state,
		Model: c.model,
		Questions: map[string]Question{
			"q": {
				Type:         QuestionNoul,
				Instructions: question,
			},
		},
	}

	resp, err := c.Evaluate(ctx, req)
	if err != nil {
		return 0, err
	}

	ans, ok := resp.Answers["q"]
	if !ok {
		return 0, fmt.Errorf("jev: answer for question 'q' missing in response")
	}

	prob, ok := ans.NoulValue()
	if !ok {
		return 0, fmt.Errorf("jev: invalid noul value in answer")
	}

	return prob, nil
}

// DecideChoice evaluates a choice question across provided criteria options.
func (c *Client) DecideChoice(ctx context.Context, state, question string, options map[string]string) (string, float64, error) {
	req := Request{
		State: state,
		Model: c.model,
		Questions: map[string]Question{
			"q": {
				Type:         QuestionChoice,
				Instructions: question,
				Criteria:     options,
			},
		},
	}

	resp, err := c.Evaluate(ctx, req)
	if err != nil {
		return "", 0, err
	}

	ans, ok := resp.Answers["q"]
	if !ok {
		return "", 0, fmt.Errorf("jev: answer for question 'q' missing in response")
	}

	choice, ok := ans.ChoiceValue()
	if !ok {
		return "", 0, fmt.Errorf("jev: invalid choice value in answer")
	}

	var confidence float64
	if ans.Confidence != nil {
		confidence = *ans.Confidence
	}

	return choice, confidence, nil
}
