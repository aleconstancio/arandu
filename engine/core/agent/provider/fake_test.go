package provider

import (
	"context"
	"sync"
	"time"
)

type fakeCalls struct {
	start    int
	complete int
	cancel   int
	logout   int
	refresh  int
	status   int
}

type fakeAdapter struct {
	desc Descriptor
	caps Capabilities
	auth *AuthTracker

	mu    sync.Mutex
	calls fakeCalls
}

func newFakeAdapter(desc Descriptor, caps Capabilities) *fakeAdapter {
	return &fakeAdapter{
		desc: desc,
		caps: caps,
		auth: NewAuthTracker(desc, caps),
	}
}

func (f *fakeAdapter) Descriptor() Descriptor { return f.desc }

func (f *fakeAdapter) Capabilities() Capabilities { return f.caps }

func (f *fakeAdapter) AuthStatus(context.Context) (AuthStatus, error) {
	f.mu.Lock()
	f.calls.status++
	f.mu.Unlock()
	return f.auth.Status(), nil
}

func (f *fakeAdapter) StartAuth(_ context.Context, req AuthRequest) (AuthChallenge, error) {
	f.mu.Lock()
	f.calls.start++
	f.mu.Unlock()

	if err := f.auth.Begin(req.Mode); err != nil {
		return AuthChallenge{}, err
	}
	return AuthChallenge{
		State:        AuthPending,
		UserCode:     "fake-code",
		Instructions: "complete the fake challenge",
	}, nil
}

func (f *fakeAdapter) CompleteAuth(context.Context, AuthResponse) (AuthStatus, error) {
	f.mu.Lock()
	f.calls.complete++
	f.mu.Unlock()

	if err := f.auth.Complete(time.Now().Add(time.Hour)); err != nil {
		return AuthStatus{}, err
	}
	return f.auth.Status(), nil
}

func (f *fakeAdapter) CancelAuth(context.Context) error {
	f.mu.Lock()
	f.calls.cancel++
	f.mu.Unlock()

	f.auth.Cancel()
	return nil
}

func (f *fakeAdapter) Logout(context.Context) error {
	f.mu.Lock()
	f.calls.logout++
	f.mu.Unlock()

	f.auth.Logout()
	return nil
}

func (f *fakeAdapter) RefreshAuth(context.Context) (AuthStatus, error) {
	f.mu.Lock()
	f.calls.refresh++
	f.mu.Unlock()

	if err := f.auth.Renew(time.Now().Add(2 * time.Hour)); err != nil {
		return AuthStatus{}, err
	}
	return f.auth.Status(), nil
}

func (f *fakeAdapter) snapshot() fakeCalls {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}
