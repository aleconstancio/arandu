package handler

import (
	"encoding/json"
	"net/http"

	"github.com/urupedev/arandu/v2/infra/httperror"
	"github.com/go-chi/chi/v5"
	"github.com/urupedev/arandu/v2/apps/talos-agentd/api"
)

func (h *Handler) RegisterTool(w http.ResponseWriter, r *http.Request) {
	organizationID := getOrganizationID(r)

	var req api.ToolRegisterRequest
	if err := httperror.DecodeBody(w, r, 1<<20, &req); err != nil {
		httperror.SendError(w, api.ErrCodeInvalidJSON, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Name == "" || req.Description == "" || req.Parameters == nil {
		httperror.SendError(w, api.ErrCodeInvalidTool, "Tool name, description, and parameters are required", http.StatusBadRequest)
		return
	}

	if err := h.agent.RegisterDynamicTool(organizationID, req.Name, req.Description, req.Parameters, req.WebhookURL, req.AuthHeader); err != nil {
		httperror.SendError(w, api.ErrCodeInvalidWebhook, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(api.ToolRegisterResponse{Status: "registered", Name: req.Name})
}

func (h *Handler) ListTools(w http.ResponseWriter, r *http.Request) {
	organizationID := getOrganizationID(r)

	tools := h.agent.ListTools(organizationID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tools)
}

func (h *Handler) DeleteTool(w http.ResponseWriter, r *http.Request) {
	organizationID := getOrganizationID(r)

	name := chi.URLParam(r, "name")
	if name == "" {
		httperror.SendError(w, api.ErrCodeInvalidName, "Tool name is required", http.StatusBadRequest)
		return
	}

	if ok := h.agent.UnregisterTool(organizationID, name); !ok {
		httperror.SendError(w, api.ErrCodeNotFound, "Tool not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(api.ToolDeleteResponse{Status: "unregistered", Name: name})
}
