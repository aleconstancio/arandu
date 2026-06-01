package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/aleconstancio/thoth/go-libs/gateway"
	"github.com/aleconstancio/thoth/go-libs/llmiface"
)

type toolRegisterRequest struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
	WebhookURL  string         `json:"webhook_url,omitempty"`
	AuthHeader  string         `json:"auth_header,omitempty"`
}

func (h *Handler) RegisterTool(w http.ResponseWriter, r *http.Request) {
	var req toolRegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"code":"INVALID_JSON","message":"Invalid request body"}`, http.StatusBadRequest)
		return
	}

	if req.Name == "" || req.Description == "" || req.Parameters == nil {
		http.Error(w, `{"code":"INVALID_TOOL","message":"Tool name, description, and parameters are required"}`, http.StatusBadRequest)
		return
	}

	tool := &dynamicTool{
		name:        req.Name,
		description: req.Description,
		schema:      req.Parameters,
		webhookURL:  req.WebhookURL,
		authHeader:  req.AuthHeader,
		httpClient:  &http.Client{Timeout: 30 * time.Second},
	}

	h.agent.RegisterTool(tool)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "registered", "name": req.Name})
}

func (h *Handler) ListTools(w http.ResponseWriter, r *http.Request) {
	tools := h.agent.ListTools()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tools)
}

func (h *Handler) DeleteTool(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "name")
	if name == "" {
		http.Error(w, `{"code":"INVALID_NAME","message":"Tool name is required"}`, http.StatusBadRequest)
		return
	}

	if ok := h.agent.UnregisterTool(name); !ok {
		http.Error(w, `{"code":"NOT_FOUND","message":"Tool not found"}`, http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "unregistered", "name": name})
}

type dynamicTool struct {
	name        string
	description string
	schema      map[string]any
	handler     func(ctx context.Context, args json.RawMessage) (json.RawMessage, error)
	webhookURL  string
	authHeader  string
	httpClient  *http.Client
}

func (t *dynamicTool) Name() string           { return t.name }
func (t *dynamicTool) Description() string    { return t.description }
func (t *dynamicTool) Schema() map[string]any { return t.schema }
func (t *dynamicTool) Execute(ctx context.Context, input json.RawMessage) (llmiface.ToolResult, error) {
	if t.handler != nil {
		output, err := t.handler(ctx, input)
		if err != nil {
			return llmiface.ToolResult{
				Output:  json.RawMessage(fmt.Sprintf(`"tool error: %s"`, err.Error())),
				IsError: true,
			}, nil
		}
		return llmiface.ToolResult{Output: output}, nil
	}
	if t.webhookURL != "" {
		return t.executeViaWebhook(ctx, input)
	}
	return llmiface.ToolResult{
		Output: json.RawMessage(`"dynamic tool execution not supported via HTTP registration"`),
	}, nil
}

func (t *dynamicTool) executeViaWebhook(ctx context.Context, input json.RawMessage) (llmiface.ToolResult, error) {
	reqBody, err := json.Marshal(map[string]json.RawMessage{
		"tool": json.RawMessage(`"` + t.name + `"`),
		"args": input,
	})
	if err != nil {
		return llmiface.ToolResult{
			Output:  json.RawMessage(fmt.Sprintf(`"failed to marshal webhook request: %s"`, err.Error())),
			IsError: true,
		}, nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, t.webhookURL, bytes.NewReader(reqBody))
	if err != nil {
		return llmiface.ToolResult{
			Output:  json.RawMessage(fmt.Sprintf(`"failed to create webhook request: %s"`, err.Error())),
			IsError: true,
		}, nil
	}
	req.Header.Set("Content-Type", "application/json")
	if t.authHeader != "" {
		req.Header.Set("Authorization", t.authHeader)
	}
	resp, err := t.httpClient.Do(req)
	if err != nil {
		return llmiface.ToolResult{
			Output:  json.RawMessage(fmt.Sprintf(`"webhook request failed: %s"`, err.Error())),
			IsError: true,
		}, nil
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return llmiface.ToolResult{Output: body, IsError: true}, nil
	}
	return llmiface.ToolResult{Output: body}, nil
}

var _ gateway.Tool = (*dynamicTool)(nil)
