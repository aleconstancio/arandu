package httptest

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAssertJSON(t *testing.T) {
	w := httptest.NewRecorder()
	w.WriteHeader(http.StatusOK)
	w.WriteString(`{"name":"test"}`)

	var result struct {
		Name string `json:"name"`
	}
	AssertJSON(t, w, http.StatusOK, &result)
	if result.Name != "test" {
		t.Errorf("Name = %q, want %q", result.Name, "test")
	}
}

func TestNewRequest(t *testing.T) {
	body := map[string]string{"key": "value"}
	req := NewRequest(t, "POST", "/test", body)

	if req.Method != "POST" {
		t.Errorf("Method = %q, want POST", req.Method)
	}
	if req.Header.Get("Content-Type") != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", req.Header.Get("Content-Type"))
	}
}

func TestNewRequestNoBody(t *testing.T) {
	req := NewRequest(t, "GET", "/test", nil)
	if req.Method != "GET" {
		t.Errorf("Method = %q, want GET", req.Method)
	}
}

func TestAssertError(t *testing.T) {
	w := httptest.NewRecorder()
	w.WriteHeader(http.StatusBadRequest)
	w.WriteString(`{"code":"VALIDATION_ERROR","message":"invalid input"}`)

	AssertError(t, w, http.StatusBadRequest, "VALIDATION_ERROR")
}
