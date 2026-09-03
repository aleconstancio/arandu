package arandu

import (
	"encoding/json"
	"net/http"
	"time"
)

// CostResponse is the response for cost-related endpoints.
type CostResponse struct {
	OrganizationID string  `json:"organization_id"`
	TotalCost      float64 `json:"total_cost"`
	Period         string  `json:"period"`
}

// BudgetResponse is the response for the budget check endpoint.
type BudgetResponse struct {
	OrganizationID string  `json:"organization_id"`
	Current        float64 `json:"current"`
	Remaining      float64 `json:"remaining"`
	Limit          float64 `json:"limit"`
	Exceeded       bool    `json:"exceeded"`
	AlertFired     bool    `json:"alert_fired"`
}

// handleGetCosts returns the total cost for the default organization over a period.
// Query params: period (default "24h")
func (s *Server) handleGetCosts(w http.ResponseWriter, r *http.Request) {
	organizationID := DefaultOrganizationID

	periodStr := r.URL.Query().Get("period")
	if periodStr == "" {
		periodStr = "24h"
	}
	period, err := time.ParseDuration(periodStr)
	if err != nil {
		writeError(w, r, NewBadRequestError("invalid period format"))
		return
	}

	total, err := s.config.CostTracker.GetOrganizationCost(r.Context(), organizationID, period)
	if err != nil {
		writeError(w, r, NewInternalError("failed to get cost"))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(CostResponse{
		OrganizationID: organizationID,
		TotalCost:      total,
		Period:         periodStr,
	})
}

// handleCheckBudget checks the budget status for the default organization.
func (s *Server) handleCheckBudget(w http.ResponseWriter, r *http.Request) {
	organizationID := DefaultOrganizationID

	status, err := s.config.CostTracker.CheckBudget(r.Context(), organizationID)
	if err != nil {
		writeError(w, r, NewInternalError("failed to check budget"))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(BudgetResponse{
		OrganizationID: organizationID,
		Current:        status.Current,
		Remaining:      status.Remaining,
		Limit:          status.Limit.MaxCostUSD,
		Exceeded:       status.Exceeded,
		AlertFired:     status.AlertFired,
	})
}
