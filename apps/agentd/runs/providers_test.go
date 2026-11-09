package runs_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/urupedev/arandu/v2/apps/agentd/runs"
	"github.com/urupedev/arandu/v2/engine/core/agent/provider"
)

type runtimeFakeAdapter struct {
	desc      provider.Descriptor
	caps      provider.Capabilities
	auth      *provider.AuthTracker
	statusErr error

	mu    sync.Mutex
	calls map[string]int
}

func newRuntimeFakeAdapter(desc provider.Descriptor, caps provider.Capabilities) *runtimeFakeAdapter {
	return &runtimeFakeAdapter{
		desc:  desc,
		caps:  caps,
		auth:  provider.NewAuthTracker(desc, caps),
		calls: make(map[string]int),
	}
}

func (f *runtimeFakeAdapter) Descriptor() provider.Descriptor { return f.desc }

func (f *runtimeFakeAdapter) Capabilities() provider.Capabilities { return f.caps }

func (f *runtimeFakeAdapter) AuthStatus(context.Context) (provider.AuthStatus, error) {
	f.count("status")
	if f.statusErr != nil {
		return provider.AuthStatus{}, f.statusErr
	}
	return f.auth.Status(), nil
}

func (f *runtimeFakeAdapter) StartAuth(_ context.Context, req provider.AuthRequest) (provider.AuthChallenge, error) {
	f.count("start")
	if err := f.auth.Begin(req.Mode); err != nil {
		return provider.AuthChallenge{}, err
	}
	return provider.AuthChallenge{
		State:        provider.AuthPending,
		UserCode:     "runtime-code",
		Instructions: "paste the runtime code",
	}, nil
}

func (f *runtimeFakeAdapter) CompleteAuth(context.Context, provider.AuthResponse) (provider.AuthStatus, error) {
	f.count("complete")
	if err := f.auth.Complete(time.Now().Add(time.Hour)); err != nil {
		return provider.AuthStatus{}, err
	}
	return f.auth.Status(), nil
}

func (f *runtimeFakeAdapter) CancelAuth(context.Context) error {
	f.count("cancel")
	f.auth.Cancel()
	return nil
}

func (f *runtimeFakeAdapter) Logout(context.Context) error {
	f.count("logout")
	f.auth.Logout()
	return nil
}

func (f *runtimeFakeAdapter) RefreshAuth(context.Context) (provider.AuthStatus, error) {
	f.count("refresh")
	if err := f.auth.Renew(time.Now().Add(2 * time.Hour)); err != nil {
		return provider.AuthStatus{}, err
	}
	return f.auth.Status(), nil
}

func (f *runtimeFakeAdapter) count(call string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls[call]++
}

func (f *runtimeFakeAdapter) callCount(call string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls[call]
}

func newProviderEnv(t *testing.T, caps provider.Capabilities) (*testEnv, *runtimeFakeAdapter) {
	t.Helper()
	adapter := newRuntimeFakeAdapter(provider.Descriptor{
		ID:   "openrouter-primary",
		Kind: "openrouter",
		Name: "Primary OpenRouter",
	}, caps)
	registry := provider.NewRegistry()
	if err := registry.Register(adapter); err != nil {
		t.Fatalf("register provider: %v", err)
	}
	e := newTestEnvWithHandler(t, runs.HandlerConfig{Providers: registry})
	return e, adapter
}

func authCaps() provider.Capabilities {
	return provider.Capabilities{
		Streaming: provider.Supported,
		Tools:     provider.Supported,
		AuthModes: []provider.AuthMode{provider.AuthModeAPIKey, provider.AuthModeOAuth},
	}
}

func TestProviderListNeverStartsAuth(t *testing.T) {
	e, adapter := newProviderEnv(t, authCaps())

	rec := e.do(t, tenantA, http.MethodGet, "/v1/providers", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list providers: status %d body %s", rec.Code, rec.Body.String())
	}
	var body runs.ProviderList
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode providers: %v (body %s)", err, rec.Body.String())
	}
	if len(body.Providers) != 1 {
		t.Fatalf("providers = %d, want 1", len(body.Providers))
	}
	item := body.Providers[0]
	if item.ID != "openrouter-primary" || item.Kind != "openrouter" {
		t.Errorf("provider = %+v", item)
	}
	if item.Auth.State != provider.AuthRequired {
		t.Errorf("auth state = %q, want required", item.Auth.State)
	}
	if item.Capabilities.Streaming != provider.Supported {
		t.Errorf("capabilities = %+v", item.Capabilities)
	}

	// Reading the inventory is an observation: it must never begin, complete,
	// cancel or log out a flow.
	for _, call := range []string{"start", "complete", "cancel", "logout", "refresh"} {
		if got := adapter.callCount(call); got != 0 {
			t.Errorf("%s calls after list = %d, want 0", call, got)
		}
	}
	if got := adapter.callCount("status"); got != 1 {
		t.Errorf("status calls = %d, want 1", got)
	}

	// A second read is still side-effect-free.
	rec = e.do(t, tenantA, http.MethodGet, "/v1/providers", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("second list: status %d body %s", rec.Code, rec.Body.String())
	}
	if got := adapter.callCount("status"); got != 2 {
		t.Errorf("status calls after second list = %d, want 2", got)
	}
	for _, call := range []string{"start", "complete", "cancel", "logout", "refresh"} {
		if got := adapter.callCount(call); got != 0 {
			t.Errorf("%s calls after second list = %d, want 0", call, got)
		}
	}
}

func TestProviderAuthLifecycle(t *testing.T) {
	e, adapter := newProviderEnv(t, authCaps())

	rec := e.do(t, tenantA, http.MethodPost, "/v1/providers/openrouter-primary/auth/start", map[string]any{
		"mode":   "api_key",
		"params": map[string]string{"api_key": "secret-api-key"},
	}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("start auth: status %d body %s", rec.Code, rec.Body.String())
	}
	var challenge provider.AuthChallenge
	if err := json.Unmarshal(rec.Body.Bytes(), &challenge); err != nil {
		t.Fatalf("decode challenge: %v", err)
	}
	if challenge.State != provider.AuthPending {
		t.Errorf("challenge state = %q, want pending", challenge.State)
	}
	if strings.Contains(rec.Body.String(), "secret-api-key") {
		t.Error("start response echoed credential params")
	}
	if got := adapter.callCount("start"); got != 1 {
		t.Errorf("start calls = %d, want 1", got)
	}

	rec = e.do(t, tenantA, http.MethodGet, "/v1/providers", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list pending: status %d body %s", rec.Code, rec.Body.String())
	}
	var inventory runs.ProviderList
	if err := json.Unmarshal(rec.Body.Bytes(), &inventory); err != nil {
		t.Fatalf("decode pending inventory: %v", err)
	}
	if len(inventory.Providers) != 1 || inventory.Providers[0].Auth.State != provider.AuthPending {
		t.Errorf("pending inventory = %+v", inventory.Providers)
	}

	rec = e.do(t, tenantA, http.MethodPost, "/v1/providers/openrouter-primary/auth/complete", map[string]any{
		"params": map[string]string{"code": "secret-code"},
	}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("complete auth: status %d body %s", rec.Code, rec.Body.String())
	}
	var status provider.AuthStatus
	if err := json.Unmarshal(rec.Body.Bytes(), &status); err != nil {
		t.Fatalf("decode status: %v", err)
	}
	if status.State != provider.AuthAuthorized {
		t.Errorf("complete state = %q, want authorized", status.State)
	}
	if strings.Contains(rec.Body.String(), "secret-code") {
		t.Error("complete response echoed credential params")
	}

	rec = e.do(t, tenantA, http.MethodGet, "/v1/providers", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list authorized: status %d body %s", rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &inventory); err != nil {
		t.Fatalf("decode authorized inventory: %v", err)
	}
	if len(inventory.Providers) != 1 || inventory.Providers[0].Auth.State != provider.AuthAuthorized {
		t.Errorf("authorized inventory = %+v", inventory.Providers)
	}

	// Starting a new flow while authorized is a conflict.
	rec = e.do(t, tenantA, http.MethodPost, "/v1/providers/openrouter-primary/auth/start", map[string]any{
		"mode": "api_key",
	}, nil)
	wantError(t, rec, http.StatusConflict, "AUTH_ALREADY_AUTHORIZED")

	rec = e.do(t, tenantA, http.MethodPost, "/v1/providers/openrouter-primary/logout", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("logout: status %d body %s", rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &status); err != nil {
		t.Fatalf("decode logout status: %v", err)
	}
	if status.State != provider.AuthRequired {
		t.Errorf("logout state = %q, want required", status.State)
	}

	// Start then cancel returns to required and is idempotent.
	rec = e.do(t, tenantA, http.MethodPost, "/v1/providers/openrouter-primary/auth/start", map[string]any{
		"mode": "oauth",
	}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("start oauth: status %d body %s", rec.Code, rec.Body.String())
	}
	rec = e.do(t, tenantA, http.MethodPost, "/v1/providers/openrouter-primary/auth/cancel", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("cancel auth: status %d body %s", rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &status); err != nil {
		t.Fatalf("decode cancel status: %v", err)
	}
	if status.State != provider.AuthRequired {
		t.Errorf("cancel state = %q, want required", status.State)
	}

	rec = e.do(t, tenantA, http.MethodPost, "/v1/providers/openrouter-primary/auth/cancel", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("repeat cancel: status %d body %s", rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &status); err != nil {
		t.Fatalf("decode repeat cancel status: %v", err)
	}
	if status.State != provider.AuthRequired {
		t.Errorf("repeat cancel state = %q, want required", status.State)
	}
}

func TestProviderAuthErrors(t *testing.T) {
	t.Run("complete without pending", func(t *testing.T) {
		e, _ := newProviderEnv(t, authCaps())
		rec := e.do(t, tenantA, http.MethodPost,
			"/v1/providers/openrouter-primary/auth/complete", map[string]any{}, nil)
		wantError(t, rec, http.StatusConflict, "AUTH_NOT_PENDING")
	})

	t.Run("unsupported mode", func(t *testing.T) {
		e, _ := newProviderEnv(t, provider.Capabilities{
			AuthModes: []provider.AuthMode{provider.AuthModeAPIKey},
		})
		rec := e.do(t, tenantA, http.MethodPost,
			"/v1/providers/openrouter-primary/auth/start", map[string]any{"mode": "oauth"}, nil)
		wantError(t, rec, http.StatusBadRequest, "AUTH_MODE_UNSUPPORTED")
	})

	t.Run("invalid mode", func(t *testing.T) {
		e, _ := newProviderEnv(t, authCaps())
		rec := e.do(t, tenantA, http.MethodPost,
			"/v1/providers/openrouter-primary/auth/start", map[string]any{"mode": "carrier-pigeon"}, nil)
		wantError(t, rec, http.StatusBadRequest, "INVALID_AUTH_MODE")
	})

	t.Run("missing mode", func(t *testing.T) {
		e, _ := newProviderEnv(t, authCaps())
		rec := e.do(t, tenantA, http.MethodPost,
			"/v1/providers/openrouter-primary/auth/start", nil, nil)
		wantError(t, rec, http.StatusBadRequest, "INVALID_AUTH_MODE")
	})

	t.Run("invalid json", func(t *testing.T) {
		e, _ := newProviderEnv(t, authCaps())
		rec := e.do(t, tenantA, http.MethodPost,
			"/v1/providers/openrouter-primary/auth/start", `{`, nil)
		wantError(t, rec, http.StatusBadRequest, "INVALID_JSON")
	})

	t.Run("unknown instance", func(t *testing.T) {
		e, _ := newProviderEnv(t, authCaps())
		cases := []struct {
			method string
			path   string
			body   any
		}{
			{http.MethodPost, "/v1/providers/missing/auth/start", map[string]any{"mode": "api_key"}},
			{http.MethodPost, "/v1/providers/missing/auth/complete", map[string]any{}},
			{http.MethodPost, "/v1/providers/missing/auth/cancel", nil},
			{http.MethodPost, "/v1/providers/missing/logout", nil},
		}
		for _, tc := range cases {
			rec := e.do(t, tenantA, tc.method, tc.path, tc.body, nil)
			wantError(t, rec, http.StatusNotFound, "PROVIDER_NOT_FOUND")
		}
	})

	t.Run("status failure", func(t *testing.T) {
		e, adapter := newProviderEnv(t, authCaps())
		adapter.statusErr = provider.ErrInvalidAuthState
		rec := e.do(t, tenantA, http.MethodGet, "/v1/providers", nil, nil)
		wantError(t, rec, http.StatusInternalServerError, "PROVIDER_STATUS_FAILED")
	})

	t.Run("empty registry", func(t *testing.T) {
		e := newTestEnvWithHandler(t, runs.HandlerConfig{Providers: provider.NewRegistry()})
		rec := e.do(t, tenantA, http.MethodGet, "/v1/providers", nil, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("empty registry: status %d body %s", rec.Code, rec.Body.String())
		}
		var body runs.ProviderList
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode empty registry: %v", err)
		}
		if body.Providers == nil || len(body.Providers) != 0 {
			t.Errorf("providers = %v, want empty array", body.Providers)
		}
	})

	t.Run("disabled", func(t *testing.T) {
		e := newTestEnv(t)
		rec := e.do(t, tenantA, http.MethodGet, "/v1/providers", nil, nil)
		wantError(t, rec, http.StatusServiceUnavailable, "PROVIDERS_DISABLED")

		rec = e.do(t, tenantA, http.MethodPost,
			"/v1/providers/openrouter-primary/auth/start", map[string]any{"mode": "api_key"}, nil)
		wantError(t, rec, http.StatusServiceUnavailable, "PROVIDERS_DISABLED")
	})

	t.Run("unauthenticated", func(t *testing.T) {
		e, _ := newProviderEnv(t, authCaps())
		rec := e.do(t, "-", http.MethodGet, "/v1/providers", nil, nil)
		wantError(t, rec, http.StatusUnauthorized, "ORGANIZATION_REQUIRED")
	})
}
