package video_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/aleconstancio/arandu/v2/extensions/video"
)

func TestVideoGenerationTool(t *testing.T) {
	callCount := 0
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/v1/video", func(w http.ResponseWriter, r *http.Request) {
		var req video.VideoRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		if req.VideoSubject != "test subject" {
			t.Errorf("expected video_subject 'test subject', got %s", req.VideoSubject)
		}
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(video.VideoResponse{
			TaskID: "gen-001",
			Status: "pending",
		})
	})

	mux.HandleFunc("GET /api/v1/video/gen-001", func(w http.ResponseWriter, r *http.Request) {
		callCount++
		status := "processing"
		var url string
		if callCount >= 2 {
			status = "completed"
			url = "http://example.com/output.mp4"
		}
		json.NewEncoder(w).Encode(video.VideoResponse{
			TaskID:   "gen-001",
			Status:   status,
			VideoURL: url,
		})
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	client := video.NewClient(server.URL, "test-key")
	tool := video.NewVideoGenerationTool(client)

	if tool.Name() != "video_generation" {
		t.Errorf("expected name 'video_generation', got %s", tool.Name())
	}

	input, _ := json.Marshal(video.ToolInput{
		VideoSubject: "test subject",
		Timeout:      5,
	})

	result, err := tool.Execute(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.IsError {
		t.Fatalf("tool returned error: %s", string(result.Output))
	}

	var syncResult video.SyncResult
	if err := json.Unmarshal(result.Output, &syncResult); err != nil {
		t.Fatalf("decode result: %v", err)
	}
	if syncResult.VideoURL != "http://example.com/output.mp4" {
		t.Errorf("unexpected video URL: %s", syncResult.VideoURL)
	}
	if syncResult.Status != "completed" {
		t.Errorf("expected status completed, got %s", syncResult.Status)
	}
}

func TestVideoGenerationAsyncTool(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/video", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(video.VideoResponse{
			TaskID: "async-001",
			Status: "pending",
		})
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	client := video.NewClient(server.URL, "test-key")
	tool := video.NewVideoGenerationAsyncTool(client)

	if tool.Name() != "video_generation_async" {
		t.Errorf("expected name 'video_generation_async', got %s", tool.Name())
	}

	input, _ := json.Marshal(video.ToolInput{
		VideoSubject: "async test",
	})

	result, err := tool.Execute(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.IsError {
		t.Fatalf("tool returned error: %s", string(result.Output))
	}

	var asyncResult video.AsyncResult
	if err := json.Unmarshal(result.Output, &asyncResult); err != nil {
		t.Fatalf("decode result: %v", err)
	}
	if asyncResult.TaskID != "async-001" {
		t.Errorf("expected task ID async-001, got %s", asyncResult.TaskID)
	}
	if asyncResult.Status != "pending" {
		t.Errorf("expected status pending, got %s", asyncResult.Status)
	}
}

func TestVideoTaskStatusTool(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/video/status-001", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(video.VideoResponse{
			TaskID:   "status-001",
			Status:   "completed",
			VideoURL: "http://example.com/done.mp4",
		})
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	client := video.NewClient(server.URL, "test-key")
	tool := video.NewVideoTaskStatusTool(client)

	if tool.Name() != "video_task_status" {
		t.Errorf("expected name 'video_task_status', got %s", tool.Name())
	}

	input, _ := json.Marshal(video.TaskStatusInput{
		TaskID: "status-001",
	})

	result, err := tool.Execute(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.IsError {
		t.Fatalf("tool returned error: %s", string(result.Output))
	}

	var syncResult video.SyncResult
	if err := json.Unmarshal(result.Output, &syncResult); err != nil {
		t.Fatalf("decode result: %v", err)
	}
	if syncResult.VideoURL != "http://example.com/done.mp4" {
		t.Errorf("unexpected video URL: %s", syncResult.VideoURL)
	}
}

func TestVideoGenerationTool_InvalidInput(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("should not reach server")
	}))
	defer server.Close()

	client := video.NewClient(server.URL, "test-key")
	tool := video.NewVideoGenerationTool(client)

	result, err := tool.Execute(context.Background(), []byte(`{invalid json`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Error("expected error for invalid input")
	}
}

func TestVideoGenerationTool_APIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"internal failure"}`))
	}))
	defer server.Close()

	client := video.NewClient(server.URL, "test-key")
	tool := video.NewVideoGenerationTool(client)

	input, _ := json.Marshal(video.ToolInput{
		VideoSubject: "test",
		Timeout:      2,
	})

	result, err := tool.Execute(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Error("expected error for API failure")
	}
}

func TestVideoGenerationTool_Timeout(t *testing.T) {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/v1/video", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(video.VideoResponse{
			TaskID: "timeout-001",
			Status: "pending",
		})
	})

	mux.HandleFunc("GET /api/v1/video/timeout-001", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(video.VideoResponse{
			TaskID: "timeout-001",
			Status: "processing",
		})
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	client := video.NewClient(server.URL, "test-key")
	tool := video.NewVideoGenerationTool(client)

	input, _ := json.Marshal(video.ToolInput{
		VideoSubject: "timeout test",
		Timeout:      2,
	})

	result, err := tool.Execute(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Error("expected error for timeout")
	}
}

func TestVideoGenerationTool_ContextCancellation(t *testing.T) {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/v1/video", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(video.VideoResponse{
			TaskID: "ctx-001",
			Status: "pending",
		})
	})

	mux.HandleFunc("GET /api/v1/video/ctx-001", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(video.VideoResponse{
			TaskID: "ctx-001",
			Status: "processing",
		})
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	client := video.NewClient(server.URL, "test-key")
	tool := video.NewVideoGenerationTool(client)

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	input, _ := json.Marshal(video.ToolInput{
		VideoSubject: "cancel test",
		Timeout:      30,
	})

	result, err := tool.Execute(ctx, input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Error("expected error for context cancellation")
	}
}

func TestToolInputToVideoRequest(t *testing.T) {
	input := video.ToolInput{
		VideoSubject:     "test",
		VideoAspect:      "9:16",
		VoiceName:        "alice",
		VoiceVolume:      0.8,
		BGMType:          "lofi",
		BGMVolume:        0.5,
		SubtitleEnabled:  true,
		SubtitlePosition: "bottom",
		VideoSource:      "pixabay",
		VideoMaterials:   `["url1","url2"]`,
		VideoCount:       3,
		VideoDuration:    "60",
		Timeout:          120,
	}

	req := input.ToVideoRequest()

	if req.VideoSubject != "test" {
		t.Errorf("expected VideoSubject 'test', got %s", req.VideoSubject)
	}
	if req.VideoAspect != "9:16" {
		t.Errorf("expected VideoAspect '9:16', got %s", req.VideoAspect)
	}
	if req.VoiceName != "alice" {
		t.Errorf("expected VoiceName 'alice', got %s", req.VoiceName)
	}
	if req.VoiceVolume != 0.8 {
		t.Errorf("expected VoiceVolume 0.8, got %f", req.VoiceVolume)
	}
	if req.BGMType != "lofi" {
		t.Errorf("expected BGMType 'lofi', got %s", req.BGMType)
	}
	if req.BGMVolume != 0.5 {
		t.Errorf("expected BGMVolume 0.5, got %f", req.BGMVolume)
	}
	if !req.SubtitleEnabled {
		t.Error("expected SubtitleEnabled true")
	}
	if req.SubtitlePosition != "bottom" {
		t.Errorf("expected SubtitlePosition 'bottom', got %s", req.SubtitlePosition)
	}
	if req.VideoSource != "pixabay" {
		t.Errorf("expected VideoSource 'pixabay', got %s", req.VideoSource)
	}
	if req.VideoCount != 3 {
		t.Errorf("expected VideoCount 3, got %d", req.VideoCount)
	}
	if req.VideoDuration != "60" {
		t.Errorf("expected VideoDuration '60', got %s", req.VideoDuration)
	}
}
