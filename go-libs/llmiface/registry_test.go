package llmiface

import (
	"context"
	"testing"
)

type mockClient struct{}

func (m *mockClient) Complete(ctx context.Context, msgs []Message, stop []string, opts RequestOptions) (Completion, error) {
	return Completion{}, nil
}

func (m *mockClient) CompleteStream(ctx context.Context, msgs []Message, stop []string, opts RequestOptions) (<-chan StreamChunk, error) {
	ch := make(chan StreamChunk, 1)
	close(ch)
	return ch, nil
}

func resetRegistry() {
	registryMu.Lock()
	registry = make(map[string]ProviderFactory)
	registryMu.Unlock()
}

func TestRegisterAndNewProvider(t *testing.T) {
	resetRegistry()
	defer resetRegistry()

	RegisterProvider("mock", func(cfg ProviderConfig) (LLMClient, error) {
		return &mockClient{}, nil
	})

	client, err := NewProvider(ProviderConfig{Type: "mock"})
	if err != nil {
		t.Fatalf("NewProvider: %v", err)
	}
	if client == nil {
		t.Fatal("NewProvider returned nil client")
	}
}

func TestNewProviderUnknown(t *testing.T) {
	resetRegistry()
	defer resetRegistry()

	_, err := NewProvider(ProviderConfig{Type: "nonexistent"})
	if err == nil {
		t.Fatal("expected error for unknown provider type")
	}
}

func TestRegisterDuplicate(t *testing.T) {
	resetRegistry()
	defer resetRegistry()

	RegisterProvider("dup", func(cfg ProviderConfig) (LLMClient, error) {
		return &mockClient{}, nil
	})

	RegisterProvider("dup", func(cfg ProviderConfig) (LLMClient, error) {
		return &mockClient{}, nil
	})

	client, err := NewProvider(ProviderConfig{Type: "dup"})
	if err != nil {
		t.Fatalf("NewProvider: %v", err)
	}
	if client == nil {
		t.Fatal("NewProvider returned nil client")
	}
}
