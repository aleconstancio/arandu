package provider

import (
	"context"
	"fmt"
	"strings"
)

// Kind is a driver kind: the adapter implementation family. It is deliberately
// not unique inside a registry. Use InstanceID to address a configured provider.
type Kind string

// InstanceID identifies one configured provider instance inside a Registry.
// Instances are the unit of configuration, credential ownership and isolation.
type InstanceID string

// Descriptor identifies an adapter instance. ID and Kind are separate concepts:
// several instances with distinct IDs may share one driver Kind.
type Descriptor struct {
	ID   InstanceID `json:"id"`
	Kind Kind       `json:"kind"`
	Name string     `json:"name,omitempty"`
}

func (d Descriptor) validate() error {
	if strings.TrimSpace(string(d.ID)) == "" {
		return fmt.Errorf("%w: empty instance id", ErrInvalidInstance)
	}
	if strings.TrimSpace(string(d.Kind)) == "" {
		return fmt.Errorf("%w: empty driver kind", ErrInvalidInstance)
	}
	return nil
}

// Adapter is the protocol every configured provider instance implements.
//
// Descriptor, Capabilities and AuthStatus are observation methods: they must
// not start authentication, probe the network or otherwise mutate provider
// state. Authentication begins only with StartAuth. Implementations keep
// credentials per instance; status detail must never contain secret material.
type Adapter interface {
	// Descriptor returns the instance identity and its driver kind.
	Descriptor() Descriptor
	// Capabilities returns the feature matrix for this instance.
	Capabilities() Capabilities
	// AuthStatus reports the current auth lifecycle state without side effects.
	AuthStatus(ctx context.Context) (AuthStatus, error)
	// StartAuth explicitly begins setup for the requested mode.
	StartAuth(ctx context.Context, req AuthRequest) (AuthChallenge, error)
	// CompleteAuth finishes a pending setup with the user's response.
	CompleteAuth(ctx context.Context, resp AuthResponse) (AuthStatus, error)
	// CancelAuth aborts a pending setup and returns to AuthRequired.
	CancelAuth(ctx context.Context) error
	// Logout clears credentials and returns to AuthRequired.
	Logout(ctx context.Context) error
	// RefreshAuth renews existing credentials. It must not create them.
	RefreshAuth(ctx context.Context) (AuthStatus, error)
}
