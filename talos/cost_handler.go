package talos

import (
	"encoding/json"
	"net/http"
	"time"
)

// CostResponse is the response for cost-related endpoints.
type CostResponse struct {
	OrganizationID  string  `json:"organization_id"`
	TotalCost float64 `json:"total_cost"`
	Period    string  `json:"period"`
}

// BudgetResponse is the response for the budget check endpoint.
type BudgetResponse struct {
	OrganizationID    string  `json:"organization_id"`
	TotalCost   float64 `json:"total_cost"`
	Limit       float64 `json:"limit"`
	Exceeded    bool    `json:"exceeded"`
	PeriodStart string  `json:"period_start"`
	PeriodEnd   string  `json:"period_end"`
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
		writeError(w, NewBadRequestError("invalid period format"))
		return
	}

	total, err := s.config.CostTracker.GetTenantCost(r.Context(), organizationID, period)
	if err != nil {
		writeError(w, NewInternalError("failed to get cost"))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(CostResponse{
		OrganizationID:  organizationID,
		TotalCost: total,
		Period:    periodStr,
	})
}

// handleCheckBudget checks the budget status for the default organization.
func (s *Server) handleCheckBudget(w http.ResponseWriter, r *http.Request) {
	organizationID := DefaultOrganizationID

	status, err := s.config.CostTracker.CheckBudget(r.Context(), organizationID)
	if err != nil {
		writeError(w, NewInternalError("failed to check budget"))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(BudgetResponse{
		OrganizationID:    status.OrganizationID,
		TotalCost:   status.TotalCost,
		Limit:       status.Limit,
		Exceeded:    status.Exceeded,
		PeriodStart: status.PeriodStart.Format(time.RFC3339),
		PeriodEnd:   status.PeriodEnd.Format(time.RFC3339),
	})
}
