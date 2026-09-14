// Package httptest provides HTTP test helpers for handlers and middleware.
package httptest

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// AssertJSON checks that the response has the expected status code and
// decodes the JSON body into target.
func AssertJSON(t *testing.T, w *httptest.ResponseRecorder, status int, target any) {
	t.Helper()
	if w.Code != status {
		t.Errorf("status = %d, want %d", w.Code, status)
	}
	if target != nil {
		if err := json.NewDecoder(w.Body).Decode(target); err != nil {
			t.Errorf("failed to decode JSON response: %v", err)
		}
	}
}

// AssertError checks that the response has the expected status code and
// contains a JSON error body with the given code.
func AssertError(t *testing.T, w *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if w.Code != status {
		t.Errorf("status = %d, want %d", w.Code, status)
	}
	var resp struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Errorf("failed to decode error response: %v", err)
		return
	}
	if resp.Code != code {
		t.Errorf("error code = %q, want %q", resp.Code, code)
	}
}

// NewRequest creates an *http.Request for testing. If body is non-nil,
// it is JSON-encoded as the request body.
func NewRequest(t *testing.T, method, path string, body any) *http.Request {
	t.Helper()
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("failed to marshal request body: %v", err)
		}
		reader = bytes.NewReader(data)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return req
}
