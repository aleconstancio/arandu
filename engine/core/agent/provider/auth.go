package provider

import (
	"fmt"
	"sync"
	"time"
)

// AuthMode names an authentication mechanism declared in Capabilities.
type AuthMode string

const (
	// AuthModeNone means the provider needs no credentials.
	AuthModeNone AuthMode = "none"
	// AuthModeAPIKey means setup accepts a static API key.
	AuthModeAPIKey AuthMode = "api_key"
	// AuthModeOAuth means setup uses an OAuth redirect flow.
	AuthModeOAuth AuthMode = "oauth"
	// AuthModeDeviceCode means setup uses a device or user code flow.
	AuthModeDeviceCode AuthMode = "device_code"
	// AuthModeExternal means authentication is delegated to an external client.
	AuthModeExternal AuthMode = "external"
)

// Valid reports whether the mode is part of the adapter protocol.
func (m AuthMode) Valid() bool {
	switch m {
	case AuthModeNone, AuthModeAPIKey, AuthModeOAuth, AuthModeDeviceCode, AuthModeExternal:
		return true
	default:
		return false
	}
}

// AuthState is the lifecycle state of one provider instance's credentials.
type AuthState string

const (
	// AuthRequired is the initial state: no usable credentials and no setup in
	// progress. Reaching it again requires an explicit StartAuth.
	AuthRequired AuthState = "required"
	// AuthPending means an explicit setup flow is in progress.
	AuthPending AuthState = "pending"
	// AuthAuthorized means the instance holds usable credentials.
	AuthAuthorized AuthState = "authorized"
	// AuthExpired means credentials existed but are no longer usable.
	AuthExpired AuthState = "expired"
	// AuthFailed means the last explicit setup attempt failed.
	AuthFailed AuthState = "failed"
)

// Valid reports whether the state is part of the auth lifecycle.
func (s AuthState) Valid() bool {
	switch s {
	case AuthRequired, AuthPending, AuthAuthorized, AuthExpired, AuthFailed:
		return true
	default:
		return false
	}
}

// AuthStatus is a side-effect-free snapshot of an instance's auth lifecycle.
// Detail is human-readable adapter context and must never contain secrets.
type AuthStatus struct {
	Instance  InstanceID `json:"instance"`
	Kind      Kind       `json:"kind"`
	State     AuthState  `json:"state"`
	Mode      AuthMode   `json:"mode,omitempty"`
	ExpiresAt time.Time  `json:"expires_at,omitzero"`
	Detail    string     `json:"detail,omitempty"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// AuthRequest begins an explicit setup flow. Params carries adapter-specific
// values; adapters must write credential material to their own per-instance
// store rather than retaining it in shared protocol structures.
type AuthRequest struct {
	Mode   AuthMode          `json:"mode"`
	Params map[string]string `json:"params,omitempty"`
}

// AuthChallenge tells the caller how to complete a pending setup flow.
type AuthChallenge struct {
	State        AuthState `json:"state"`
	URL          string    `json:"url,omitempty"`
	UserCode     string    `json:"user_code,omitempty"`
	Instructions string    `json:"instructions,omitempty"`
	ExpiresAt    time.Time `json:"expires_at,omitzero"`
}

// AuthResponse carries the user's answer to a pending challenge.
type AuthResponse struct {
	Params map[string]string `json:"params,omitempty"`
}

// AuthTracker is a concurrency-safe auth state machine that adapters may embed.
// It stores no credentials. Adapters remain responsible for credential storage,
// refresh I/O and clearing secrets on Logout.
//
// Transitions:
//
//	required|expired|failed --Begin--> pending
//	pending                 --Complete--> authorized
//	pending                 --Fail--> failed
//	pending                 --Cancel--> required
//	authorized              --Expire--> expired
//	authorized|expired      --Renew--> authorized
//	any                     --Logout--> required
//
// Complete, Cancel, Renew and Logout never create credentials on their own, so
// only Begin starts setup.
type AuthTracker struct {
	mu     sync.RWMutex
	desc   Descriptor
	caps   Capabilities
	status AuthStatus
}

// NewAuthTracker starts an instance in AuthRequired, except when the capability
// declaration says no setup is needed (AuthModeNone), in which case it starts
// authorized. That state derives from the explicit declaration, not from a
// setup side effect.
func NewAuthTracker(desc Descriptor, caps Capabilities) *AuthTracker {
	state := AuthRequired
	if caps.requiresNoAuth() {
		state = AuthAuthorized
	}
	return &AuthTracker{
		desc: desc,
		caps: caps,
		status: AuthStatus{
			Instance:  desc.ID,
			Kind:      desc.Kind,
			State:     state,
			UpdatedAt: time.Now(),
		},
	}
}

// Status returns the current snapshot.
func (t *AuthTracker) Status() AuthStatus {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.status
}

// Begin moves a credential-less instance into AuthPending for the given mode.
// It rejects modes the instance does not declare.
func (t *AuthTracker) Begin(mode AuthMode) error {
	if !mode.Valid() {
		return fmt.Errorf("%w: %q", ErrInvalidAuthMode, mode)
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	if !t.caps.SupportsAuth(mode) {
		return fmt.Errorf("%w: provider %q does not declare %q", ErrAuthModeUnsupported, t.desc.ID, mode)
	}

	switch t.status.State {
	case AuthPending:
		return fmt.Errorf("%w: provider %q", ErrAuthPending, t.desc.ID)
	case AuthAuthorized:
		return fmt.Errorf("%w: provider %q", ErrAlreadyAuthorized, t.desc.ID)
	case AuthRequired, AuthExpired, AuthFailed:
		// Allowed: a fresh or retried explicit setup.
	default:
		return fmt.Errorf("%w: %q", ErrInvalidAuthState, t.status.State)
	}

	t.status.State = AuthPending
	t.status.Mode = mode
	t.status.Detail = ""
	t.status.ExpiresAt = time.Time{}
	t.touchLocked()
	return nil
}

// Complete moves a pending setup to AuthAuthorized.
func (t *AuthTracker) Complete(expiresAt time.Time) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.status.State != AuthPending {
		return fmt.Errorf("%w: provider %q", ErrAuthNotPending, t.desc.ID)
	}

	t.status.State = AuthAuthorized
	t.status.ExpiresAt = expiresAt
	t.status.Detail = ""
	t.touchLocked()
	return nil
}

// Fail marks a pending setup as failed. A later Begin may retry it.
func (t *AuthTracker) Fail(detail string) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.status.State != AuthPending {
		return fmt.Errorf("%w: provider %q", ErrAuthNotPending, t.desc.ID)
	}

	t.status.State = AuthFailed
	t.status.Detail = detail
	t.status.ExpiresAt = time.Time{}
	t.touchLocked()
	return nil
}

// Cancel aborts a pending setup. It is idempotent and never logs out an
// authorized instance.
func (t *AuthTracker) Cancel() {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.status.State != AuthPending {
		return
	}
	t.resetLocked()
}

// Logout clears the lifecycle back to AuthRequired. It is idempotent. Adapters
// must clear their credential store before or while calling it.
func (t *AuthTracker) Logout() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.resetLocked()
}

// Expire marks authorized credentials as expired. Other states are unchanged.
func (t *AuthTracker) Expire() {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.status.State != AuthAuthorized {
		return
	}
	t.status.State = AuthExpired
	t.touchLocked()
}

// Renew records renewed credentials. It requires a prior authorization or an
// expired authorization; it refuses to invent credentials from AuthRequired.
func (t *AuthTracker) Renew(expiresAt time.Time) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	switch t.status.State {
	case AuthAuthorized, AuthExpired:
		t.status.State = AuthAuthorized
		t.status.ExpiresAt = expiresAt
		t.status.Detail = ""
		t.touchLocked()
		return nil
	case AuthPending:
		return fmt.Errorf("%w: provider %q", ErrAuthPending, t.desc.ID)
	default:
		return fmt.Errorf("%w: provider %q", ErrAuthRequired, t.desc.ID)
	}
}

func (t *AuthTracker) resetLocked() {
	t.status.State = AuthRequired
	t.status.Mode = ""
	t.status.ExpiresAt = time.Time{}
	t.status.Detail = ""
	t.touchLocked()
}

func (t *AuthTracker) touchLocked() {
	t.status.UpdatedAt = time.Now()
}
