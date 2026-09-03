//go:build !vcr

package gemini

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
		expected := "/models/gemini-2.0-flash:generateContent"
		if !strings.HasSuffix(r.URL.Path, expected) {
			t.Errorf("expected path ending with %s, got %s", expected, r.URL.Path)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("expected Content-Type application/json, got %s", r.Header.Get("Content-Type"))
		}
		if r.Header.Get("x-goog-api-key") != "test-key" {
			t.Errorf("expected x-goog-api-key test-key, got %s", r.Header.Get("x-goog-api-key"))
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"candidates":[{"content":{"parts":[{"text":"Hello back"}]}}]}`))
	}))
	defer server.Close()

	client := &Client{
		BaseHTTPClient: shared.BaseHTTPClient{
			BaseURL:    server.URL,
			APIKey:     "test-key",
			HTTPClient: server.Client(),
		},
	}

	resp, err := client.doRequest(context.Background(), "gemini-2.0-flash", geminiRequest{})
	if err != nil {
		t.Fatalf("doRequest: %v", err)
	}
	if !strings.Contains(resp.Text, "Hello back") {
		t.Errorf("expected response to contain 'Hello back', got %s", resp.Text)
	}
}

func TestClient_InvalidAPIKey(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"error":{"message":"API key not valid"}}`))
	}))
	defer server.Close()

	client := &Client{
		BaseHTTPClient: shared.BaseHTTPClient{
			BaseURL:    server.URL,
			APIKey:     "invalid-key",
			HTTPClient: server.Client(),
		},
	}

	_, err := client.doRequest(context.Background(), "gemini-2.0-flash", geminiRequest{})
	if err == nil {
		t.Fatal("expected error for invalid API key")
	}
	if !strings.Contains(err.Error(), "API key not valid") {
		t.Errorf("error should mention body, got: %v", err)
	}
}

func TestClient_ErrorWrapping_EmptyResponse(t *testing.T) {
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

	resp, err := client.doRequest(context.Background(), "gemini-2.0-flash", geminiRequest{})
	if err != nil {
		t.Fatalf("doRequest: %v", err)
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

	_, err := client.doRequest(context.Background(), "gemini-2.0-flash", geminiRequest{})
	if err == nil {
		t.Fatal("expected error for rate limit")
	}
	if !errors.Is(err, shared.ErrRateLimited) {
		t.Errorf("expected rate limited error, got: %v", err)
	}
}
