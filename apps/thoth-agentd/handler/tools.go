package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/aleconstancio/thoth/go-libs/gateway"
	"github.com/aleconstancio/thoth/go-libs/llmiface"
)

type toolRegisterRequest struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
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
	return llmiface.ToolResult{
		Output: json.RawMessage(`"dynamic tool execution not supported via HTTP registration"`),
	}, nil
}

var _ gateway.Tool = (*dynamicTool)(nil)
