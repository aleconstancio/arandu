package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	authmw "github.com/aleconstancio/thoth/go-libs/util/middleware/auth"
)

type toolRegisterRequest struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
	WebhookURL  string         `json:"webhook_url,omitempty"`
	AuthHeader  string         `json:"auth_header,omitempty"`
}

func (h *Handler) RegisterTool(w http.ResponseWriter, r *http.Request) {
	tenantID := authmw.GetTenantID(r.Context())
	if tenantID == "" {
		writeJSONError(w, http.StatusUnauthorized, "TENANT_REQUIRED", "Tenant ID not found")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req toolRegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request body")
		return
	}

	if req.Name == "" || req.Description == "" || req.Parameters == nil {
		writeJSONError(w, http.StatusBadRequest, "INVALID_TOOL", "Tool name, description, and parameters are required")
		return
	}

	if err := h.agent.RegisterDynamicTool(tenantID, req.Name, req.Description, req.Parameters, req.WebhookURL, req.AuthHeader); err != nil {
		writeJSONError(w, http.StatusBadRequest, "INVALID_WEBHOOK", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "registered", "name": req.Name})
}

func (h *Handler) ListTools(w http.ResponseWriter, r *http.Request) {
	tenantID := authmw.GetTenantID(r.Context())
	if tenantID == "" {
		writeJSONError(w, http.StatusUnauthorized, "TENANT_REQUIRED", "Tenant ID not found")
		return
	}

	tools := h.agent.ListTools(tenantID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tools)
}

func (h *Handler) DeleteTool(w http.ResponseWriter, r *http.Request) {
	tenantID := authmw.GetTenantID(r.Context())
	if tenantID == "" {
		writeJSONError(w, http.StatusUnauthorized, "TENANT_REQUIRED", "Tenant ID not found")
		return
	}

	name := chi.URLParam(r, "name")
	if name == "" {
		writeJSONError(w, http.StatusBadRequest, "INVALID_NAME", "Tool name is required")
		return
	}

	if ok := h.agent.UnregisterTool(tenantID, name); !ok {
		writeJSONError(w, http.StatusNotFound, "NOT_FOUND", "Tool not found")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "unregistered", "name": name})
}
