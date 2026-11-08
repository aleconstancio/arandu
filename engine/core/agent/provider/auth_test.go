package provider

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestAuthStateMachine(t *testing.T) {
	caps := Capabilities{
		Streaming: Supported,
		AuthModes: []AuthMode{AuthModeAPIKey, AuthModeOAuth},
	}
	tracker := NewAuthTracker(Descriptor{ID: "state-machine", Kind: "fake"}, caps)

	assertState := func(t *testing.T, want AuthState) {
		t.Helper()
		got := tracker.Status()
		if got.State != want {
			t.Fatalf("expected state %q, got %q", want, got.State)
		}
		if got.Instance != "state-machine" {
			t.Errorf("wrong instance in status: %q", got.Instance)
		}
		if got.Kind != "fake" {
			t.Errorf("wrong kind in status: %q", got.Kind)
		}
	}

	assertState(t, AuthRequired)

	if err := tracker.Complete(time.Now()); !errors.Is(err, ErrAuthNotPending) {
		t.Fatalf("complete before start: expected ErrAuthNotPending, got %v", err)
	}

	if err := tracker.Begin(AuthMode("bogus")); !errors.Is(err, ErrInvalidAuthMode) {
		t.Fatalf("invalid mode: expected ErrInvalidAuthMode, got %v", err)
	}
	if err := tracker.Begin(AuthModeDeviceCode); !errors.Is(err, ErrAuthModeUnsupported) {
		t.Fatalf("undeclared mode: expected ErrAuthModeUnsupported, got %v", err)
	}
	assertState(t, AuthRequired)

	if err := tracker.Begin(AuthModeAPIKey); err != nil {
		t.Fatalf("begin: %v", err)
	}
	assertState(t, AuthPending)
	if got := tracker.Status().Mode; got != AuthModeAPIKey {
		t.Errorf("expected pending mode %q, got %q", AuthModeAPIKey, got)
	}

	if err := tracker.Begin(AuthModeOAuth); !errors.Is(err, ErrAuthPending) {
		t.Fatalf("begin twice: expected ErrAuthPending, got %v", err)
	}

	if err := tracker.Complete(time.Now().Add(time.Hour)); err != nil {
		t.Fatalf("complete: %v", err)
	}
	assertState(t, AuthAuthorized)
	if tracker.Status().ExpiresAt.IsZero() {
		t.Error("authorized status lost its expiry")
	}

	if err := tracker.Begin(AuthModeAPIKey); !errors.Is(err, ErrAlreadyAuthorized) {
		t.Fatalf("begin while authorized: expected ErrAlreadyAuthorized, got %v", err)
	}

	tracker.Logout()
	assertState(t, AuthRequired)
	if got := tracker.Status().Mode; got != "" {
		t.Errorf("logout kept auth mode %q", got)
	}
	if got := tracker.Status().ExpiresAt; !got.IsZero() {
		t.Errorf("logout kept expiry %v", got)
	}

	if err := tracker.Begin(AuthModeOAuth); err != nil {
		t.Fatalf("begin after logout: %v", err)
	}
	tracker.Cancel()
	assertState(t, AuthRequired)
	tracker.Cancel() // idempotent
	assertState(t, AuthRequired)

	if err := tracker.Begin(AuthModeAPIKey); err != nil {
		t.Fatalf("begin retry: %v", err)
	}
	if err := tracker.Fail("invalid key"); err != nil {
		t.Fatalf("fail: %v", err)
	}
	assertState(t, AuthFailed)
	if got := tracker.Status().Detail; got != "invalid key" {
		t.Errorf("expected failure detail, got %q", got)
	}
	if err := tracker.Complete(time.Now()); !errors.Is(err, ErrAuthNotPending) {
		t.Fatalf("complete after failure: expected ErrAuthNotPending, got %v", err)
	}
	if err := tracker.Begin(AuthModeAPIKey); err != nil {
		t.Fatalf("begin after failure: %v", err)
	}
	assertState(t, AuthPending)
}

func TestAuthRefreshRequiresPriorCredentials(t *testing.T) {
	caps := Capabilities{AuthModes: []AuthMode{AuthModeAPIKey}}
	tracker := NewAuthTracker(Descriptor{ID: "refresh", Kind: "fake"}, caps)

	if err := tracker.Renew(time.Now().Add(time.Hour)); !errors.Is(err, ErrAuthRequired) {
		t.Fatalf("refresh from required: expected ErrAuthRequired, got %v", err)
	}
	if err := tracker.Begin(AuthModeAPIKey); err != nil {
		t.Fatalf("begin: %v", err)
	}
	if err := tracker.Renew(time.Now().Add(time.Hour)); !errors.Is(err, ErrAuthPending) {
		t.Fatalf("refresh while pending: expected ErrAuthPending, got %v", err)
	}
	if err := tracker.Complete(time.Now().Add(time.Hour)); err != nil {
		t.Fatalf("complete: %v", err)
	}

	renewed := time.Now().Add(3 * time.Hour)
	if err := tracker.Renew(renewed); err != nil {
		t.Fatalf("renew authorized: %v", err)
	}
	if got := tracker.Status(); got.State != AuthAuthorized || !got.ExpiresAt.Equal(renewed) {
		t.Fatalf("renew did not record the new expiry: %+v", got)
	}

	tracker.Expire()
	if got := tracker.Status().State; got != AuthExpired {
		t.Fatalf("expected expired, got %q", got)
	}
	if err := tracker.Renew(renewed.Add(time.Hour)); err != nil {
		t.Fatalf("renew expired: %v", err)
	}
	if got := tracker.Status().State; got != AuthAuthorized {
		t.Fatalf("expected authorized after renew, got %q", got)
	}

	tracker.Logout()
	if err := tracker.Renew(renewed); !errors.Is(err, ErrAuthRequired) {
		t.Fatalf("refresh after logout: expected ErrAuthRequired, got %v", err)
	}
}

func TestNoAuthStartsAuthorized(t *testing.T) {
	tracker := NewAuthTracker(
		Descriptor{ID: "local", Kind: "fake"},
		Capabilities{AuthModes: []AuthMode{AuthModeNone}},
	)
	if got := tracker.Status().State; got != AuthAuthorized {
		t.Fatalf("no-auth provider should start authorized, got %q", got)
	}

	tracker.Logout()
	if got := tracker.Status().State; got != AuthRequired {
		t.Fatalf("expected required after logout, got %q", got)
	}
	if err := tracker.Begin(AuthModeNone); err != nil {
		t.Fatalf("begin no-auth: %v", err)
	}
	if err := tracker.Complete(time.Time{}); err != nil {
		t.Fatalf("complete no-auth: %v", err)
	}
	if got := tracker.Status().State; got != AuthAuthorized {
		t.Fatalf("expected authorized after explicit no-auth setup, got %q", got)
	}
}

func TestAdapterAuthLifecycle(t *testing.T) {
	caps := Capabilities{Streaming: Supported, AuthModes: []AuthMode{AuthModeAPIKey}}
	adapter := newFakeAdapter(Descriptor{ID: "lifecycle", Kind: "fake"}, caps)
	ctx := context.Background()

	status, err := adapter.AuthStatus(ctx)
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if status.State != AuthRequired {
		t.Fatalf("expected initial required state, got %q", status.State)
	}

	challenge, err := adapter.StartAuth(ctx, AuthRequest{Mode: AuthModeAPIKey})
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	if challenge.State != AuthPending || challenge.UserCode == "" {
		t.Fatalf("unexpected challenge: %+v", challenge)
	}

	status, err = adapter.CompleteAuth(ctx, AuthResponse{Params: map[string]string{"api_key": "fake"}})
	if err != nil {
		t.Fatalf("complete: %v", err)
	}
	if status.State != AuthAuthorized {
		t.Fatalf("expected authorized, got %q", status.State)
	}

	status, err = adapter.RefreshAuth(ctx)
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if status.State != AuthAuthorized {
		t.Fatalf("expected authorized after refresh, got %q", status.State)
	}

	if err := adapter.Logout(ctx); err != nil {
		t.Fatalf("logout: %v", err)
	}
	status, err = adapter.AuthStatus(ctx)
	if err != nil {
		t.Fatalf("status after logout: %v", err)
	}
	if status.State != AuthRequired {
		t.Fatalf("expected required after logout, got %q", status.State)
	}

	if _, err := adapter.StartAuth(ctx, AuthRequest{Mode: AuthModeAPIKey}); err != nil {
		t.Fatalf("second start: %v", err)
	}
	if err := adapter.CancelAuth(ctx); err != nil {
		t.Fatalf("cancel: %v", err)
	}
	status, err = adapter.AuthStatus(ctx)
	if err != nil {
		t.Fatalf("status after cancel: %v", err)
	}
	if status.State != AuthRequired {
		t.Fatalf("expected required after cancel, got %q", status.State)
	}

	calls := adapter.snapshot()
	if calls.start != 2 || calls.complete != 1 || calls.refresh != 1 || calls.logout != 1 || calls.cancel != 1 {
		t.Fatalf("unexpected lifecycle call counts: %+v", calls)
	}
}
