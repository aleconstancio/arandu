package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/aleconstancio/talos/apps/talos-agentd/api"
	"github.com/aleconstancio/minos/httperror"
)

func (h *Handler) RegisterTool(w http.ResponseWriter, r *http.Request) {
	organizationID := getOrganizationID(r)

	var req api.ToolRegisterRequest
	if err := httperror.DecodeBody(r, 1<<20, &req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request body")
		return
	}

	if req.Name == "" || req.Description == "" || req.Parameters == nil {
		writeJSONError(w, http.StatusBadRequest, "INVALID_TOOL", "Tool name, description, and parameters are required")
		return
	}

	if err := h.agent.RegisterDynamicTool(organizationID, req.Name, req.Description, req.Parameters, req.WebhookURL, req.AuthHeader); err != nil {
		writeJSONError(w, http.StatusBadRequest, "INVALID_WEBHOOK", err.Error())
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
		writeJSONError(w, http.StatusBadRequest, "INVALID_NAME", "Tool name is required")
		return
	}

	if ok := h.agent.UnregisterTool(organizationID, name); !ok {
		writeJSONError(w, http.StatusNotFound, "NOT_FOUND", "Tool not found")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(api.ToolDeleteResponse{Status: "unregistered", Name: name})
}
