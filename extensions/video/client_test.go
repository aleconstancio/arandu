package video_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/aleconstancio/arandu/v2/extensions/video"
)

func TestCreateTask(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/video", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("expected Content-Type application/json, got %s", r.Header.Get("Content-Type"))
		}
		if r.Header.Get("x-api-key") != "test-key" {
			t.Errorf("expected x-api-key test-key, got %s", r.Header.Get("x-api-key"))
		}

		var req video.VideoRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		if req.VideoSubject != "test topic" {
			t.Errorf("expected video_subject 'test topic', got %s", req.VideoSubject)
		}

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(video.VideoResponse{
			TaskID: "test-123",
			Status: "pending",
		})
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	client := video.NewClient(server.URL, "test-key")
	result, err := client.CreateTask(context.Background(), video.VideoRequest{
		VideoSubject: "test topic",
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.TaskID != "test-123" {
		t.Errorf("expected task ID test-123, got %s", result.TaskID)
	}
	if result.Status != "pending" {
		t.Errorf("expected status pending, got %s", result.Status)
	}
}

func TestCreateTask_APIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"internal failure"}`))
	}))
	defer server.Close()

	client := video.NewClient(server.URL, "test-key")
	_, err := client.CreateTask(context.Background(), video.VideoRequest{
		VideoSubject: "test",
	})

	if err == nil {
		t.Fatal("expected error for 500 status")
	}
	if !strings.Contains(err.Error(), "500") {
		t.Errorf("error should mention status code, got: %v", err)
	}
}

func TestGetTask(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/video/test-123", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-api-key") != "test-key" {
			t.Errorf("expected x-api-key test-key, got %s", r.Header.Get("x-api-key"))
		}
		json.NewEncoder(w).Encode(video.VideoResponse{
			TaskID:   "test-123",
			Status:   "completed",
			VideoURL: "http://example.com/video.mp4",
		})
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	client := video.NewClient(server.URL, "test-key")
	result, err := client.GetTask(context.Background(), "test-123")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.VideoURL != "http://example.com/video.mp4" {
		t.Errorf("unexpected video URL: %s", result.VideoURL)
	}
	if result.Status != "completed" {
		t.Errorf("expected status completed, got %s", result.Status)
	}
}

func TestGetTask_NotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"task not found"}`))
	}))
	defer server.Close()

	client := video.NewClient(server.URL, "test-key")
	_, err := client.GetTask(context.Background(), "nonexistent")

	if err == nil {
		t.Fatal("expected error for 404 status")
	}
	if !strings.Contains(err.Error(), "404") {
		t.Errorf("error should mention status code, got: %v", err)
	}
}

func TestStreamProgress(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/video/test-123/progress", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Accept") != "text/event-stream" {
			t.Errorf("expected Accept text/event-stream, got %s", r.Header.Get("Accept"))
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Write([]byte("data: {\"stage\":\"downloading\",\"progress\":0.3,\"message\":\"Downloading assets\"}\n\n"))
		w.Write([]byte("data: {\"stage\":\"composing\",\"progress\":0.7,\"message\":\"Composing video\"}\n\n"))
		w.Write([]byte("data: {\"stage\":\"done\",\"progress\":1.0,\"message\":\"Complete\"}\n\n"))
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	client := video.NewClient(server.URL, "test-key")
	ch, err := client.StreamProgress(context.Background(), "test-123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var events []video.ProgressEvent
	for event := range ch {
		events = append(events, event)
	}

	if len(events) != 3 {
		t.Fatalf("expected 3 events, got %d", len(events))
	}
	if events[0].Stage != "downloading" {
		t.Errorf("expected stage 'downloading', got %s", events[0].Stage)
	}
	if events[2].Progress != 1.0 {
		t.Errorf("expected progress 1.0, got %f", events[2].Progress)
	}
}

func TestWaitForCompletion(t *testing.T) {
	callCount := 0
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/video/wait-test", func(w http.ResponseWriter, r *http.Request) {
		callCount++
		status := "processing"
		if callCount >= 2 {
			status = "completed"
		}
		json.NewEncoder(w).Encode(video.VideoResponse{
			TaskID:   "wait-test",
			Status:   status,
			VideoURL: "http://example.com/final.mp4",
		})
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	client := video.NewClient(server.URL, "test-key")
	result, err := client.WaitForCompletion(context.Background(), "wait-test", 10*time.Second)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != "completed" {
		t.Errorf("expected status completed, got %s", result.Status)
	}
	if result.VideoURL != "http://example.com/final.mp4" {
		t.Errorf("unexpected video URL: %s", result.VideoURL)
	}
}

func TestWaitForCompletion_Failed(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(video.VideoResponse{
			TaskID: "fail-test",
			Status: "failed",
			Error:  "generation error",
		})
	}))
	defer server.Close()

	client := video.NewClient(server.URL, "test-key")
	_, err := client.WaitForCompletion(context.Background(), "fail-test", 10*time.Second)

	if err == nil {
		t.Fatal("expected error for failed task")
	}
	if !strings.Contains(err.Error(), "task failed") {
		t.Errorf("error should mention task failed, got: %v", err)
	}
}

func TestWaitForCompletion_Timeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(video.VideoResponse{
			TaskID: "timeout-test",
			Status: "processing",
		})
	}))
	defer server.Close()

	client := video.NewClient(server.URL, "test-key")
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	_, err := client.WaitForCompletion(ctx, "timeout-test", 10*time.Second)

	if err == nil {
		t.Fatal("expected error for context timeout")
	}
}

func TestNewClient_TrimsTrailingSlash(t *testing.T) {
	client := video.NewClient("http://example.com/", "key")
	if client.BaseURL() != "http://example.com" {
		t.Errorf("expected baseURL without trailing slash, got %s", client.BaseURL())
	}
}
