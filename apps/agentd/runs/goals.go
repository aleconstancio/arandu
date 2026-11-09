package runs

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/urupedev/arandu/v2/behavior/goal"
	"github.com/urupedev/arandu/v2/infra/httperror"
)

const (
	codeGoalNotFound  = "GOAL_NOT_FOUND"
	codeGoalTerminal  = "GOAL_TERMINAL"
	codeGoalsDisabled = "GOALS_DISABLED"
)

// GoalStore is the consumer-side goal engine surface the Runtime API exposes.
// *goal.Engine satisfies it; hosts may supply another implementation as long
// as it keeps the tenant and lifecycle rules.
//
// The Runtime API never creates a goal. A host starts the goal when it
// dispatches a goal run; the API only reads, pauses and resumes it.
type GoalStore interface {
	// Get returns the goal attached to runID for tenantID.
	Get(ctx context.Context, tenantID, runID string) (*goal.Goal, error)
	// Pause stops the goal loop without terminating the goal.
	Pause(ctx context.Context, tenantID, runID string) (*goal.Goal, error)
	// Resume returns a paused or blocked goal to active.
	Resume(ctx context.Context, tenantID, runID string) (*goal.Goal, error)
}

// GetGoal handles GET /v1/goals/{runID}.
func (h *Handler) GetGoal(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := h.requireTenant(w, r)
	if !ok {
		return
	}
	if !h.requireGoals(w, r) {
		return
	}
	runID, ok := h.requireRunID(w, r)
	if !ok {
		return
	}

	item, err := h.goals.Get(r.Context(), tenantID, runID)
	if err != nil {
		h.sendGoalError(w, r, err)
		return
	}
	h.writeGoal(w, r, item)
}

// PauseGoal handles POST /v1/goals/{runID}/pause. Pausing an already paused
// goal is idempotent; a terminal goal returns 409 GOAL_TERMINAL.
func (h *Handler) PauseGoal(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := h.requireTenant(w, r)
	if !ok {
		return
	}
	if !h.requireGoals(w, r) {
		return
	}
	runID, ok := h.requireRunID(w, r)
	if !ok {
		return
	}
	var ignored json.RawMessage
	if err := decodeBody(w, r, &ignored, false); err != nil {
		sendDecodeError(w, r, err)
		return
	}

	item, err := h.goals.Pause(r.Context(), tenantID, runID)
	if err != nil {
		h.sendGoalError(w, r, err)
		return
	}
	h.writeGoal(w, r, item)
}

// ResumeGoal handles POST /v1/goals/{runID}/resume. Resuming an active goal is
// idempotent; a terminal goal returns 409 GOAL_TERMINAL.
func (h *Handler) ResumeGoal(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := h.requireTenant(w, r)
	if !ok {
		return
	}
	if !h.requireGoals(w, r) {
		return
	}
	runID, ok := h.requireRunID(w, r)
	if !ok {
		return
	}
	var ignored json.RawMessage
	if err := decodeBody(w, r, &ignored, false); err != nil {
		sendDecodeError(w, r, err)
		return
	}

	item, err := h.goals.Resume(r.Context(), tenantID, runID)
	if err != nil {
		h.sendGoalError(w, r, err)
		return
	}
	h.writeGoal(w, r, item)
}

func (h *Handler) writeGoal(w http.ResponseWriter, r *http.Request, item *goal.Goal) {
	if item == nil {
		httperror.SendInternalError(w, r, codeInternal, errors.New("goal engine returned no goal"), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) requireGoals(w http.ResponseWriter, r *http.Request) bool {
	if h.goals == nil {
		httperror.SendErrorContext(r.Context(), w, codeGoalsDisabled,
			"goal engine is not configured", http.StatusServiceUnavailable)
		return false
	}
	return true
}

func (h *Handler) sendGoalError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrTenantRequired):
		httperror.SendErrorContext(r.Context(), w, codeTenantRequired, "tenant is required", http.StatusUnauthorized)
	case errors.Is(err, goal.ErrGoalNotFound):
		httperror.SendErrorContext(r.Context(), w, codeGoalNotFound, "goal not found", http.StatusNotFound)
	case errors.Is(err, goal.ErrGoalTerminal):
		httperror.SendErrorContext(r.Context(), w, codeGoalTerminal, err.Error(), http.StatusConflict)
	case errors.Is(err, goal.ErrInvalidRequest):
		httperror.SendErrorContext(r.Context(), w, codeValidation, err.Error(), http.StatusBadRequest)
	default:
		httperror.SendInternalError(w, r, codeInternal, err, http.StatusInternalServerError)
	}
}
