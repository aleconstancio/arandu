package runs

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/urupedev/arandu/v2/engine/core/agent/provider"
	"github.com/urupedev/arandu/v2/infra/httperror"
)

const (
	codeProviderNotFound        = "PROVIDER_NOT_FOUND"
	codeProvidersDisabled       = "PROVIDERS_DISABLED"
	codeAuthPending             = "AUTH_PENDING"
	codeAuthAlreadyAuthorized   = "AUTH_ALREADY_AUTHORIZED"
	codeAuthNotPending          = "AUTH_NOT_PENDING"
	codeAuthRequired            = "AUTH_REQUIRED"
	codeAuthStateInvalid        = "AUTH_STATE_INVALID"
	codeAuthModeUnsupported     = "AUTH_MODE_UNSUPPORTED"
	codeInvalidAuthMode         = "INVALID_AUTH_MODE"
	codeCapabilityUnsupported   = "CAPABILITY_UNSUPPORTED"
	codeProviderStatusFailed    = "PROVIDER_STATUS_FAILED"
	codeProviderOperationFailed = "PROVIDER_OPERATION_FAILED"
)

// ProviderRegistry is the consumer-side provider registry surface. A
// *provider.Registry satisfies it.
//
// Listing and reading an instance use only the observation methods on the
// adapter. Authentication begins only through the explicit auth endpoints.
type ProviderRegistry interface {
	Get(id provider.InstanceID) (provider.Adapter, error)
	List() []provider.Adapter
}

// ProviderState is the safe view of one configured provider instance. It never
// includes credentials or adapter parameters.
type ProviderState struct {
	ID           provider.InstanceID   `json:"id"`
	Kind         provider.Kind         `json:"kind"`
	Name         string                `json:"name,omitempty"`
	Capabilities provider.Capabilities `json:"capabilities"`
	Auth         provider.AuthStatus   `json:"auth"`
}

// ProviderList is the configured provider inventory.
type ProviderList struct {
	Providers []ProviderState `json:"providers"`
}

// ListProviders handles GET /v1/providers. It reports descriptors,
// capabilities and side-effect-free auth status. It never starts a login flow
// and performs no network I/O itself.
func (h *Handler) ListProviders(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireTenant(w, r); !ok {
		return
	}
	if h.providers == nil {
		httperror.SendErrorContext(r.Context(), w, codeProvidersDisabled,
			"provider registry is not configured", http.StatusServiceUnavailable)
		return
	}

	adapters := h.providers.List()
	providers := make([]ProviderState, 0, len(adapters))
	for _, adapter := range adapters {
		desc := adapter.Descriptor()
		status, err := adapter.AuthStatus(r.Context())
		if err != nil {
			httperror.SendInternalError(w, r, codeProviderStatusFailed, err, http.StatusInternalServerError)
			return
		}
		providers = append(providers, ProviderState{
			ID:           desc.ID,
			Kind:         desc.Kind,
			Name:         desc.Name,
			Capabilities: adapter.Capabilities(),
			Auth:         status,
		})
	}
	writeJSON(w, http.StatusOK, ProviderList{Providers: providers})
}

// StartProviderAuth handles POST /v1/providers/{instance}/auth/start. This is
// the only endpoint that begins a setup flow.
func (h *Handler) StartProviderAuth(w http.ResponseWriter, r *http.Request) {
	adapter, ok := h.requireProvider(w, r)
	if !ok {
		return
	}

	var req provider.AuthRequest
	if err := decodeBody(w, r, &req, false); err != nil {
		sendDecodeError(w, r, err)
		return
	}
	if req.Mode == "" {
		httperror.SendErrorContext(r.Context(), w, codeInvalidAuthMode,
			"auth mode is required", http.StatusBadRequest)
		return
	}

	challenge, err := adapter.StartAuth(r.Context(), req)
	if err != nil {
		h.sendProviderError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, challenge)
}

// CompleteProviderAuth handles POST /v1/providers/{instance}/auth/complete.
func (h *Handler) CompleteProviderAuth(w http.ResponseWriter, r *http.Request) {
	adapter, ok := h.requireProvider(w, r)
	if !ok {
		return
	}

	var req provider.AuthResponse
	if err := decodeBody(w, r, &req, false); err != nil {
		sendDecodeError(w, r, err)
		return
	}

	status, err := adapter.CompleteAuth(r.Context(), req)
	if err != nil {
		h.sendProviderError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, status)
}

// CancelProviderAuth handles POST /v1/providers/{instance}/auth/cancel. It is
// idempotent and never logs out an authorized instance.
func (h *Handler) CancelProviderAuth(w http.ResponseWriter, r *http.Request) {
	adapter, ok := h.requireProvider(w, r)
	if !ok {
		return
	}
	var ignored json.RawMessage
	if err := decodeBody(w, r, &ignored, false); err != nil {
		sendDecodeError(w, r, err)
		return
	}

	if err := adapter.CancelAuth(r.Context()); err != nil {
		h.sendProviderError(w, r, err)
		return
	}
	h.writeProviderStatus(w, r, adapter)
}

// LogoutProvider handles POST /v1/providers/{instance}/logout. It is
// idempotent and clears the instance credentials.
func (h *Handler) LogoutProvider(w http.ResponseWriter, r *http.Request) {
	adapter, ok := h.requireProvider(w, r)
	if !ok {
		return
	}
	var ignored json.RawMessage
	if err := decodeBody(w, r, &ignored, false); err != nil {
		sendDecodeError(w, r, err)
		return
	}

	if err := adapter.Logout(r.Context()); err != nil {
		h.sendProviderError(w, r, err)
		return
	}
	h.writeProviderStatus(w, r, adapter)
}

func (h *Handler) requireProvider(w http.ResponseWriter, r *http.Request) (provider.Adapter, bool) {
	if _, ok := h.requireTenant(w, r); !ok {
		return nil, false
	}
	if h.providers == nil {
		httperror.SendErrorContext(r.Context(), w, codeProvidersDisabled,
			"provider registry is not configured", http.StatusServiceUnavailable)
		return nil, false
	}

	instance := chi.URLParam(r, "instance")
	if instance == "" {
		httperror.SendErrorContext(r.Context(), w, codeValidation,
			"provider instance is required", http.StatusBadRequest)
		return nil, false
	}
	adapter, err := h.providers.Get(provider.InstanceID(instance))
	if err != nil {
		h.sendProviderError(w, r, err)
		return nil, false
	}
	return adapter, true
}

func (h *Handler) writeProviderStatus(w http.ResponseWriter, r *http.Request, adapter provider.Adapter) {
	status, err := adapter.AuthStatus(r.Context())
	if err != nil {
		httperror.SendInternalError(w, r, codeProviderStatusFailed, err, http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, status)
}

func (h *Handler) sendProviderError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, provider.ErrUnknownInstance):
		httperror.SendErrorContext(r.Context(), w, codeProviderNotFound, "provider not found", http.StatusNotFound)
	case errors.Is(err, provider.ErrAuthPending):
		httperror.SendErrorContext(r.Context(), w, codeAuthPending, err.Error(), http.StatusConflict)
	case errors.Is(err, provider.ErrAlreadyAuthorized):
		httperror.SendErrorContext(r.Context(), w, codeAuthAlreadyAuthorized, err.Error(), http.StatusConflict)
	case errors.Is(err, provider.ErrAuthNotPending):
		httperror.SendErrorContext(r.Context(), w, codeAuthNotPending, err.Error(), http.StatusConflict)
	case errors.Is(err, provider.ErrAuthRequired):
		httperror.SendErrorContext(r.Context(), w, codeAuthRequired, err.Error(), http.StatusConflict)
	case errors.Is(err, provider.ErrInvalidAuthState):
		httperror.SendErrorContext(r.Context(), w, codeAuthStateInvalid, err.Error(), http.StatusConflict)
	case errors.Is(err, provider.ErrAuthModeUnsupported):
		httperror.SendErrorContext(r.Context(), w, codeAuthModeUnsupported, err.Error(), http.StatusBadRequest)
	case errors.Is(err, provider.ErrInvalidAuthMode):
		httperror.SendErrorContext(r.Context(), w, codeInvalidAuthMode, err.Error(), http.StatusBadRequest)
	case errors.Is(err, provider.ErrInvalidInstance):
		httperror.SendErrorContext(r.Context(), w, codeValidation, err.Error(), http.StatusBadRequest)
	case errors.Is(err, provider.ErrCapabilityUnsupported):
		httperror.SendErrorContext(r.Context(), w, codeCapabilityUnsupported, err.Error(), http.StatusBadRequest)
	default:
		httperror.SendInternalError(w, r, codeProviderOperationFailed, err, http.StatusInternalServerError)
	}
}
