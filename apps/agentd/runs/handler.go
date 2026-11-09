package runs

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/urupedev/arandu/v2/behavior/run"
	"github.com/urupedev/arandu/v2/infra/httperror"
	authmw "github.com/urupedev/arandu/v2/infra/middleware/auth"
)

const (
	maxBodyBytes         int64 = 1 << 20
	maxIdempotencyKeyLen       = 255
)

const (
	codeInvalidJSON         = "INVALID_JSON"
	codeRequestTooLarge     = "REQUEST_TOO_LARGE"
	codeValidation          = "VALIDATION_ERROR"
	codeTenantMismatch      = "TENANT_MISMATCH"
	codeTenantRequired      = "ORGANIZATION_REQUIRED"
	codeIdempotencyKeyClash = "IDEMPOTENCY_KEY_CONFLICT"
	codeIdempotencyConflict = "IDEMPOTENCY_CONFLICT"
	codeRunNotFound         = "RUN_NOT_FOUND"
	codeCheckpointNotFound  = "CHECKPOINT_NOT_FOUND"
	codeRunTerminal         = "RUN_TERMINAL"
	codeInvalidTransition   = "INVALID_TRANSITION"
	codeSnapshotChanged     = "SNAPSHOT_CHANGED"
	codeLeaseHeld           = "LEASE_HELD"
	codeAttemptsExhausted   = "ATTEMPTS_EXHAUSTED"
	codeNotImplemented      = "NOT_IMPLEMENTED"
	codeNotFound            = "NOT_FOUND"
	codeMethodNotAllowed    = "METHOD_NOT_ALLOWED"
	codeInternal            = "INTERNAL_ERROR"
)

var (
	errEmptyBody    = errors.New("request body is required")
	errInvalidBody  = errors.New("invalid request body")
	errBodyTooLarge = errors.New("request body too large")
)

// HandlerConfig configures the Runtime API handler.
type HandlerConfig struct {
	Service *Service
	// Goals is the goal engine surface. Nil disables goal endpoints with 503.
	Goals GoalStore
	// Usage is the usage aggregation surface. Nil disables /v1/usage with 503.
	Usage UsageQuerier
	// Providers is the provider registry. Nil disables provider endpoints with
	// 503. Reading providers never starts an authentication flow.
	Providers ProviderRegistry
	Logger    *slog.Logger
}

// Handler implements the HTTP transport for durable runs, goals, usage and
// provider setup.
type Handler struct {
	service   *Service
	goals     GoalStore
	usage     UsageQuerier
	providers ProviderRegistry
}

// NewHandler creates a Runtime API handler. A nil service falls back to an
// in-memory store with no runner.
func NewHandler(cfg HandlerConfig) *Handler {
	logger := cfg.Logger
	if logger == nil {
		logger = slog.Default()
	}
	service := cfg.Service
	if service == nil {
		service = NewService(nil, WithLogger(logger))
	}
	return &Handler{
		service:   service,
		goals:     cfg.Goals,
		usage:     cfg.Usage,
		providers: cfg.Providers,
	}
}

// Create handles POST /v1/runs.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := h.requireTenant(w, r)
	if !ok {
		return
	}

	var req run.CreateRequest
	if err := decodeBody(w, r, &req, true); err != nil {
		sendDecodeError(w, r, err)
		return
	}
	if req.TenantID != "" && req.TenantID != tenantID {
		httperror.SendErrorContext(r.Context(), w, codeTenantMismatch,
			"tenant_id does not match the authenticated tenant", http.StatusForbidden)
		return
	}
	req.TenantID = tenantID

	headerKey := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if headerKey == "" {
		headerKey = strings.TrimSpace(r.Header.Get("X-Idempotency-Key"))
	}
	bodyKey := strings.TrimSpace(req.IdempotencyKey)
	if headerKey != "" && bodyKey != "" && headerKey != bodyKey {
		httperror.SendErrorContext(r.Context(), w, codeIdempotencyKeyClash,
			"Idempotency-Key header and idempotency_key body field disagree", http.StatusBadRequest)
		return
	}
	if headerKey != "" {
		req.IdempotencyKey = headerKey
	} else {
		req.IdempotencyKey = bodyKey
	}
	if len(req.IdempotencyKey) > maxIdempotencyKeyLen {
		httperror.SendErrorContext(r.Context(), w, codeValidation,
			"idempotency key is too long", http.StatusBadRequest)
		return
	}
	if req.MaxAttempts < 0 {
		httperror.SendErrorContext(r.Context(), w, codeValidation,
			"max_attempts cannot be negative", http.StatusBadRequest)
		return
	}

	result, err := h.service.Create(r.Context(), &req)
	if err != nil {
		h.sendRunError(w, r, err)
		return
	}
	if result.Run == nil {
		httperror.SendInternalError(w, r, codeInternal, errors.New("run store returned no run"), http.StatusInternalServerError)
		return
	}

	status := http.StatusCreated
	if !result.Created {
		status = http.StatusOK
		w.Header().Set("Idempotency-Replayed", "true")
	}
	w.Header().Set("Location", "/v1/runs/"+result.Run.ID)
	writeJSON(w, status, result.Run)
}

// Get handles GET /v1/runs/{id}.
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := h.requireTenant(w, r)
	if !ok {
		return
	}
	runID, ok := h.requireRunID(w, r)
	if !ok {
		return
	}

	item, err := h.service.Get(r.Context(), tenantID, runID)
	if err != nil {
		h.sendRunError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

// Cancel handles POST /v1/runs/{id}/cancel.
func (h *Handler) Cancel(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := h.requireTenant(w, r)
	if !ok {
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

	item, err := h.service.Cancel(r.Context(), tenantID, runID)
	if err != nil {
		h.sendRunError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

// Resume handles POST /v1/runs/{id}/resume.
func (h *Handler) Resume(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := h.requireTenant(w, r)
	if !ok {
		return
	}
	runID, ok := h.requireRunID(w, r)
	if !ok {
		return
	}
	var req run.ResumeRequest
	if err := decodeBody(w, r, &req, false); err != nil {
		sendDecodeError(w, r, err)
		return
	}

	item, err := h.service.Resume(r.Context(), tenantID, runID, req)
	if err != nil {
		h.sendRunError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

// Steer handles POST /v1/runs/{id}/steer. Steering is a declared contract but
// is not implemented, so the endpoint validates the body and answers 501.
func (h *Handler) Steer(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := h.requireTenant(w, r)
	if !ok {
		return
	}
	runID, ok := h.requireRunID(w, r)
	if !ok {
		return
	}
	var req SteerRequest
	if err := decodeBody(w, r, &req, false); err != nil {
		sendDecodeError(w, r, err)
		return
	}
	if _, err := h.service.Get(r.Context(), tenantID, runID); err != nil {
		h.sendRunError(w, r, err)
		return
	}

	httperror.SendErrorContext(r.Context(), w, codeNotImplemented,
		"steer is not implemented; send {instruction, payload} or cancel and create a new run",
		http.StatusNotImplemented)
}

// Checkpoints handles GET /v1/runs/{id}/checkpoints.
func (h *Handler) Checkpoints(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := h.requireTenant(w, r)
	if !ok {
		return
	}
	runID, ok := h.requireRunID(w, r)
	if !ok {
		return
	}

	checkpoints, err := h.service.Checkpoints(r.Context(), tenantID, runID)
	if err != nil {
		h.sendRunError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, checkpoints)
}

// NotFound renders the stable error envelope for unknown runtime API paths.
func (h *Handler) NotFound(w http.ResponseWriter, r *http.Request) {
	httperror.SendErrorContext(r.Context(), w, codeNotFound, "runtime API endpoint not found", http.StatusNotFound)
}

// MethodNotAllowed renders the stable error envelope for wrong methods.
func (h *Handler) MethodNotAllowed(w http.ResponseWriter, r *http.Request) {
	httperror.SendErrorContext(r.Context(), w, codeMethodNotAllowed, "method not allowed", http.StatusMethodNotAllowed)
}

func (h *Handler) requireTenant(w http.ResponseWriter, r *http.Request) (string, bool) {
	tenantID := authmw.GetOrganizationID(r.Context())
	if tenantID == "" {
		httperror.SendErrorContext(r.Context(), w, codeTenantRequired,
			"Organization ID not found in token", http.StatusUnauthorized)
		return "", false
	}
	return tenantID, true
}

func (h *Handler) requireRunID(w http.ResponseWriter, r *http.Request) (string, bool) {
	runID := chi.URLParam(r, "runID")
	if runID == "" {
		httperror.SendErrorContext(r.Context(), w, codeValidation, "run id is required", http.StatusBadRequest)
		return "", false
	}
	return runID, true
}

func (h *Handler) sendRunError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrTenantRequired):
		httperror.SendErrorContext(r.Context(), w, codeTenantRequired, "tenant is required", http.StatusUnauthorized)
	case errors.Is(err, run.ErrRunNotFound):
		httperror.SendErrorContext(r.Context(), w, codeRunNotFound, "run not found", http.StatusNotFound)
	case errors.Is(err, run.ErrCheckpointNotFound):
		httperror.SendErrorContext(r.Context(), w, codeCheckpointNotFound, "checkpoint not found", http.StatusNotFound)
	case errors.Is(err, run.ErrIdempotencyConflict):
		httperror.SendErrorContext(r.Context(), w, codeIdempotencyConflict, err.Error(), http.StatusConflict)
	case errors.Is(err, run.ErrRunTerminal):
		httperror.SendErrorContext(r.Context(), w, codeRunTerminal, err.Error(), http.StatusConflict)
	case errors.Is(err, run.ErrInvalidTransition):
		httperror.SendErrorContext(r.Context(), w, codeInvalidTransition, err.Error(), http.StatusConflict)
	case errors.Is(err, run.ErrSnapshotChanged):
		httperror.SendErrorContext(r.Context(), w, codeSnapshotChanged, err.Error(), http.StatusConflict)
	case errors.Is(err, run.ErrLeaseHeld):
		httperror.SendErrorContext(r.Context(), w, codeLeaseHeld, err.Error(), http.StatusConflict)
	case errors.Is(err, run.ErrAttemptsExhausted):
		httperror.SendErrorContext(r.Context(), w, codeAttemptsExhausted, err.Error(), http.StatusConflict)
	case errors.Is(err, run.ErrInvalidRequest),
		errors.Is(err, run.ErrInvalidStatus),
		errors.Is(err, run.ErrInvalidLease),
		errors.Is(err, run.ErrInvalidCheckpoint),
		errors.Is(err, run.ErrInvalidEvent):
		httperror.SendErrorContext(r.Context(), w, codeValidation, err.Error(), http.StatusBadRequest)
	case errors.Is(err, ErrNotImplemented):
		httperror.SendErrorContext(r.Context(), w, codeNotImplemented, err.Error(), http.StatusNotImplemented)
	default:
		httperror.SendInternalError(w, r, codeInternal, err, http.StatusInternalServerError)
	}
}

func sendDecodeError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, errBodyTooLarge):
		httperror.SendErrorContext(r.Context(), w, codeRequestTooLarge, "request body is too large", http.StatusRequestEntityTooLarge)
	case errors.Is(err, errEmptyBody):
		httperror.SendErrorContext(r.Context(), w, codeInvalidJSON, "request body is required", http.StatusBadRequest)
	default:
		httperror.SendErrorContext(r.Context(), w, codeInvalidJSON, "invalid request body", http.StatusBadRequest)
	}
}

// decodeBody reads a size-limited JSON body. When required is false an empty
// body is accepted and dst is left untouched.
func decodeBody(w http.ResponseWriter, r *http.Request, dst any, required bool) error {
	if r.Body == nil {
		if required {
			return errEmptyBody
		}
		return nil
	}
	limited := http.MaxBytesReader(w, r.Body, maxBodyBytes)
	body, err := io.ReadAll(limited)
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return errBodyTooLarge
		}
		return errInvalidBody
	}
	body = bytes.TrimSpace(body)
	if len(body) == 0 {
		if required {
			return errEmptyBody
		}
		return nil
	}
	if bytes.Equal(body, []byte("null")) || !json.Valid(body) {
		return errInvalidBody
	}
	if err := json.Unmarshal(body, dst); err != nil {
		return errInvalidBody
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		slog.Error("encode run api response", "error", err)
	}
}
