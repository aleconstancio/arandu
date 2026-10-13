/*
 * Copyright (c) 2026 Arandu Engine
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */

package jev

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/urupedev/arandu/v2/engine/core/prompt/gating"
)

// Ensure Client satisfies gating.DecisionDecider.
var _ gating.DecisionDecider = (*Client)(nil)

func TestClient_DecideNoul(t *testing.T) {
	var receivedReq Request
	var receivedHeaders http.Header

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedHeaders = r.Header
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/v1/systemone" {
			t.Errorf("expected /v1/systemone, got %s", r.URL.Path)
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		if err := json.Unmarshal(body, &receivedReq); err != nil {
			t.Fatalf("unmarshal body: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{
			"model": "typesafe/jev-1.13",
			"answers": {
				"q": {
					"type": "noul",
					"noul": 0.85
				}
			},
			"usage": {
				"input_tokens": 150,
				"output_tokens": 10
			}
		}`))
	}))
	defer server.Close()

	client := NewClient(
		WithBaseURL(server.URL),
		WithAPIKey("test-api-key"),
		WithModel("test-model"),
		WithHTTPClient(server.Client()),
	)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	prob, err := client.DecideNoul(ctx, "sample state", "Is this state valid?")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if prob != 0.85 {
		t.Errorf("expected probability 0.85, got %f", prob)
	}

	if receivedReq.Model != "test-model" {
		t.Errorf("expected model 'test-model', got %s", receivedReq.Model)
	}
	if receivedReq.State != "sample state" {
		t.Errorf("expected state 'sample state', got %v", receivedReq.State)
	}
	q, ok := receivedReq.Questions["q"]
	if !ok || q.Type != QuestionNoul || q.Instructions != "Is this state valid?" {
		t.Errorf("unexpected questions map: %+v", receivedReq.Questions)
	}

	if auth := receivedHeaders.Get("Authorization"); auth != "Bearer test-api-key" {
		t.Errorf("expected Authorization 'Bearer test-api-key', got %s", auth)
	}
	if ct := receivedHeaders.Get("Content-Type"); ct != "application/json" {
		t.Errorf("expected Content-Type 'application/json', got %s", ct)
	}
}

func TestClient_DecideChoice(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{
			"model": "typesafe/jev-1.13",
			"answers": {
				"q": {
					"type": "choice",
					"choice": "debate",
					"probabilities": {
						"debate": 0.90,
						"casual": 0.10
					},
					"confidence": 0.95
				}
			},
			"usage": {
				"input_tokens": 200,
				"output_tokens": 15
			}
		}`))
	}))
	defer server.Close()

	client := NewClient(
		WithBaseURL(server.URL),
		WithHTTPClient(server.Client()),
	)

	options := map[string]string{
		"debate": "Deep discussion",
		"casual": "Small talk",
	}

	choice, conf, err := client.DecideChoice(context.Background(), "dialogue text", "What is the vibe?", options)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if choice != "debate" {
		t.Errorf("expected choice 'debate', got %s", choice)
	}
	if conf != 0.95 {
		t.Errorf("expected confidence 0.95, got %f", conf)
	}
}

func TestClient_Evaluate_OpenRouterEndpoint(t *testing.T) {
	var calledPath string
	var receivedHeaders http.Header

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calledPath = r.URL.Path
		receivedHeaders = r.Header
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{
			"model": "typesafe/jev-1.13",
			"answers": {}
		}`))
	}))
	defer server.Close()

	// Base URL that includes openrouter.ai (simulate with custom host or override)
	// Testing OpenRouter path resolution:
	// When baseURL contains openrouter.ai:
	c := NewClient(
		WithBaseURL("https://openrouter.ai"),
	)
	// Test path logic without sending request over internet:
	if c.baseURL != "https://openrouter.ai" {
		t.Fatalf("expected baseURL https://openrouter.ai, got %s", c.baseURL)
	}

	// Verify headers and path behavior using a mock server where base URL has openrouter.ai in domain/path
	mockOpenRouterServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calledPath = r.URL.Path
		receivedHeaders = r.Header
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"model": "typesafe/jev-1.13", "answers": {}}`))
	}))
	defer mockOpenRouterServer.Close()

	// Use custom client pointing to mock server with openrouter.ai in URL
	clientWithOpenRouter := NewClient(
		WithBaseURL(mockOpenRouterServer.URL + "/openrouter.ai"),
		WithHTTPClient(mockOpenRouterServer.Client()),
	)

	_, err := clientWithOpenRouter.Evaluate(context.Background(), Request{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.HasSuffix(calledPath, "/api/v1/systemone") {
		t.Errorf("expected openrouter path ending with /api/v1/systemone, got %s", calledPath)
	}
	if receivedHeaders.Get("HTTP-Referer") != "https://urupedev.org" {
		t.Errorf("expected HTTP-Referer header, got %s", receivedHeaders.Get("HTTP-Referer"))
	}
	if receivedHeaders.Get("X-Title") != "Arandu" {
		t.Errorf("expected X-Title header, got %s", receivedHeaders.Get("X-Title"))
	}
}

func TestClient_Evaluate_ErrorHandling(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error": "invalid_api_key"}`))
	}))
	defer server.Close()

	client := NewClient(
		WithBaseURL(server.URL),
		WithHTTPClient(server.Client()),
	)

	_, err := client.DecideNoul(context.Background(), "state", "question?")
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	expectedSub := "jev evaluate status 401: {\"error\": \"invalid_api_key\"}"
	if !strings.Contains(err.Error(), expectedSub) {
		t.Errorf("expected error containing %q, got %q", expectedSub, err.Error())
	}
}
