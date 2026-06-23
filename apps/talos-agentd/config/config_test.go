package config

import (
	"errors"
	"testing"

	"github.com/aleconstancio/talos/engine/providers/llmiface"
)

func TestValidate_MissingJWTSecret(t *testing.T) {
	cfg := &AgentConfig{
		Providers: map[string]llmiface.ProviderConfig{
			"openrouter": {Name: "openrouter"},
		},
	}
	if err := cfg.Validate(); !errors.Is(err, ErrMissingJWTSecret) {
		t.Errorf("expected ErrMissingJWTSecret, got %v", err)
	}
}

func TestValidate_NoProviders(t *testing.T) {
	cfg := &AgentConfig{
		JWTSecret: []byte("secret"),
	}
	if err := cfg.Validate(); !errors.Is(err, ErrNoProviders) {
		t.Errorf("expected ErrNoProviders, got %v", err)
	}
}

func TestValidate_DefaultProviderNotInProviders(t *testing.T) {
	cfg := &AgentConfig{
		JWTSecret:       []byte("secret"),
		DefaultProvider: "openrouter",
		Providers: map[string]llmiface.ProviderConfig{
			"gemini": {Name: "gemini"},
		},
	}
	if err := cfg.Validate(); err == nil {
		t.Error("expected error for default_provider not in providers")
	}
}

func TestValidate_Success(t *testing.T) {
	cfg := &AgentConfig{
		JWTSecret:       []byte("secret"),
		DefaultProvider: "openrouter",
		Providers: map[string]llmiface.ProviderConfig{
			"openrouter": {Name: "openrouter"},
		},
	}
	if err := cfg.Validate(); err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}

func TestApplyDefaults_MaxTurns(t *testing.T) {
	cfg := &AgentConfig{}
	cfg.applyDefaults()
	if cfg.MaxTurns != 100 {
		t.Errorf("MaxTurns: got %d, want 100", cfg.MaxTurns)
	}
	if cfg.MaxSessionAge != "24h" {
		t.Errorf("MaxSessionAge: got %q, want 24h", cfg.MaxSessionAge)
	}
}
