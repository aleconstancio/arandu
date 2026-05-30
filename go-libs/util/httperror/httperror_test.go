package httperror

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSendError(t *testing.T) {
	w := httptest.NewRecorder()
	SendError(w, "NOT_FOUND", "resource not found", http.StatusNotFound)

	if w.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", w.Code, http.StatusNotFound)
	}

	var resp ErrorResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Code != "NOT_FOUND" {
		t.Errorf("code = %q, want %q", resp.Code, "NOT_FOUND")
	}
	if resp.Message != "resource not found" {
		t.Errorf("message = %q, want %q", resp.Message, "resource not found")
	}
}

func TestWriteJSON(t *testing.T) {
	w := httptest.NewRecorder()
	data := map[string]string{"key": "value"}
	WriteJSON(w, http.StatusOK, data)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", w.Code, http.StatusOK)
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want %q", ct, "application/json")
	}

	var result map[string]string
	if err := json.NewDecoder(w.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if result["key"] != "value" {
		t.Errorf("key = %q, want %q", result["key"], "value")
	}
}

func TestWithRequestID(t *testing.T) {
	ctx := WithRequestID(context.Background(), "req-123")
	reqID := GetRequestID(ctx)
	if reqID != "req-123" {
		t.Errorf("GetRequestID = %q, want %q", reqID, "req-123")
	}
}

func TestGetRequestIDEmpty(t *testing.T) {
	reqID := GetRequestID(context.Background())
	if reqID != "" {
		t.Errorf("GetRequestID = %q, want empty", reqID)
	}
}

func TestSendErrorContext(t *testing.T) {
	ctx := WithRequestID(context.Background(), "req-abc")
	w := httptest.NewRecorder()
	SendErrorContext(ctx, w, "FORBIDDEN", "access denied", http.StatusForbidden)

	if w.Code != http.StatusForbidden {
		t.Errorf("status = %d, want %d", w.Code, http.StatusForbidden)
	}

	var resp ErrorResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Code != "FORBIDDEN" {
		t.Errorf("code = %q, want %q", resp.Code, "FORBIDDEN")
	}
	if resp.RequestID != "req-abc" {
		t.Errorf("request_id = %q, want %q", resp.RequestID, "req-abc")
	}
}

func TestSendInternalError(t *testing.T) {
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/api/test", nil)
	SendInternalError(w, r, "DB_ERROR", nil, http.StatusInternalServerError)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", w.Code, http.StatusInternalServerError)
	}

	var resp ErrorResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Code != "DB_ERROR" {
		t.Errorf("code = %q, want %q", resp.Code, "DB_ERROR")
	}
}
