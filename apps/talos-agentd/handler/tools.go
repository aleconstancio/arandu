package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/aleconstancio/minos/httperror"
)

type toolRegisterRequest struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
	WebhookURL  string         `json:"webhook_url,omitempty"`
	AuthHeader  string         `json:"auth_header,omitempty"`
}

func (h *Handler) RegisterTool(w http.ResponseWriter, r *http.Request) {
	agentID := chi.URLParam(r, "agent_id")
	if agentID == "" {
		agentID = "default" // backward compatibility for old routes
	}

	organizationID := getOrganizationID(r)

	var req toolRegisterRequest
	if err := httperror.DecodeBody(r, 1<<20, &req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request body")
		return
	}

	if req.Name == "" || req.Description == "" || req.Parameters == nil {
		writeJSONError(w, http.StatusBadRequest, "INVALID_TOOL", "Tool name, description, and parameters are required")
		return
	}

	ctx := setAgentID(r.Context(), agentID)
	_ = ctx // agent_id stored in context for future use

	if err := h.agent.RegisterDynamicTool(organizationID, req.Name, req.Description, req.Parameters, req.WebhookURL, req.AuthHeader); err != nil {
		writeJSONError(w, http.StatusBadRequest, "INVALID_WEBHOOK", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "registered", "name": req.Name})
}

func (h *Handler) ListTools(w http.ResponseWriter, r *http.Request) {
	agentID := chi.URLParam(r, "agent_id")
	if agentID == "" {
		agentID = "default" // backward compatibility for old routes
	}

	organizationID := getOrganizationID(r)
	_ = setAgentID(r.Context(), agentID) // agent_id stored in context for future use

	tools := h.agent.ListTools(organizationID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tools)
}

func (h *Handler) DeleteTool(w http.ResponseWriter, r *http.Request) {
	agentID := chi.URLParam(r, "agent_id")
	if agentID == "" {
		agentID = "default" // backward compatibility for old routes
	}

	organizationID := getOrganizationID(r)

	name := chi.URLParam(r, "name")
	if name == "" {
		writeJSONError(w, http.StatusBadRequest, "INVALID_NAME", "Tool name is required")
		return
	}

	_ = setAgentID(r.Context(), agentID) // agent_id stored in context for future use

	if ok := h.agent.UnregisterTool(organizationID, name); !ok {
		writeJSONError(w, http.StatusNotFound, "NOT_FOUND", "Tool not found")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "unregistered", "name": name})
}
