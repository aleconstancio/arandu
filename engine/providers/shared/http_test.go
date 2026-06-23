package shared

import (
	"testing"
	"time"
)

func TestNewHTTPClient(t *testing.T) {
	client := NewHTTPClient(30 * time.Second)
	if client == nil {
		t.Fatal("NewHTTPClient returned nil")
	}
	if client.Timeout != 30*time.Second {
		t.Errorf("expected timeout 30s, got %v", client.Timeout)
	}
}

func TestNewHTTPClientDefault(t *testing.T) {
	client := NewHTTPClient(0)
	if client == nil {
		t.Fatal("NewHTTPClient returned nil")
	}
	if client.Timeout != 0 {
		t.Errorf("expected timeout 0s, got %v", client.Timeout)
	}
}
