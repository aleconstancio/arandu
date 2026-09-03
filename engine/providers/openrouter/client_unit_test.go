//go:build !vcr

package openrouter

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aleconstancio/arandu/v2/engine/providers/internal/shared"
)

func TestClient_BuildRequest_Endpoint(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if !strings.HasSuffix(r.URL.Path, "/chat/completions") {
			t.Errorf("expected path ending with /chat/completions, got %s", r.URL.Path)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("expected Content-Type application/json, got %s", r.Header.Get("Content-Type"))
		}
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Errorf("expected Authorization Bearer test-key, got %s", r.Header.Get("Authorization"))
		}
		if r.Header.Get("HTTP-Referer") == "" {
			t.Error("expected HTTP-Referer header")
		}
		if r.Header.Get("X-Title") == "" {
			t.Error("expected X-Title header")
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"choices":[{"message":{"content":"Hello back"},"finish_reason":"stop"}]}`))
	}))
	defer server.Close()

	client := &Client{
		BaseHTTPClient: shared.BaseHTTPClient{
			BaseURL:    server.URL,
			APIKey:     "test-key",
			HTTPClient: server.Client(),
		},
	}

	resp, err := client.completeSync(context.Background(), openaiChatRequest{})
	if err != nil {
		t.Fatalf("completeSync: %v", err)
	}
	if !strings.Contains(resp.Text, "Hello back") {
		t.Errorf("expected response to contain 'Hello back', got %s", resp.Text)
	}
	if resp.FinishReason != "stop" {
		t.Errorf("expected finish_reason stop, got %s", resp.FinishReason)
	}
}

func TestClient_InvalidAPIKey(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":{"message":"Invalid API key"}}`))
	}))
	defer server.Close()

	client := &Client{
		BaseHTTPClient: shared.BaseHTTPClient{
			BaseURL:    server.URL,
			APIKey:     "invalid-key",
			HTTPClient: server.Client(),
		},
	}

	_, err := client.completeSync(context.Background(), openaiChatRequest{})
	if err == nil {
		t.Fatal("expected error for invalid API key")
	}
	if !errors.Is(err, shared.ErrAuthFailed) {
		t.Errorf("expected auth failed error, got: %v", err)
	}
}

func TestClient_EmptyResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{}`))
	}))
	defer server.Close()

	client := &Client{
		BaseHTTPClient: shared.BaseHTTPClient{
			BaseURL:    server.URL,
			APIKey:     "test-key",
			HTTPClient: server.Client(),
		},
	}

	resp, err := client.completeSync(context.Background(), openaiChatRequest{})
	if err != nil {
		t.Fatalf("completeSync: %v", err)
	}
	if resp.Text != "" {
		t.Errorf("expected empty text for empty response, got %s", resp.Text)
	}
}

func TestClient_RateLimited(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusTooManyRequests)
		w.Write([]byte(`{"error":{"message":"rate limit exceeded"}}`))
	}))
	defer server.Close()

	client := &Client{
		BaseHTTPClient: shared.BaseHTTPClient{
			BaseURL:    server.URL,
			APIKey:     "test-key",
			HTTPClient: server.Client(),
		},
	}

	_, err := client.completeSync(context.Background(), openaiChatRequest{})
	if err == nil {
		t.Fatal("expected error for rate limit")
	}
	if !errors.Is(err, shared.ErrRateLimited) {
		t.Errorf("expected rate limited error, got: %v", err)
	}
}
