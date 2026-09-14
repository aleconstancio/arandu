package security

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHeadersMiddleware(t *testing.T) {
	handler := Headers(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	expected := map[string]string{
		"X-Content-Type-Options":              "nosniff",
		"X-Frame-Options":                     "DENY",
		"Referrer-Policy":                     "strict-origin-when-cross-origin",
		"X-Permitted-Cross-Domain-Policies":   "none",
		"Cross-Origin-Resource-Policy":        "same-origin",
		"X-DNS-Prefetch-Control":              "off",
		"Cache-Control":                       "no-store, max-age=0",
	}

	for key, want := range expected {
		got := rec.Header().Get(key)
		if got != want {
			t.Errorf("Header %q = %q, want %q", key, got, want)
		}
	}

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}
}

func TestHeadersMiddlewareAfterHandler(t *testing.T) {
	// Verify the next handler is actually called
	called := false
	handler := Headers(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if !called {
		t.Error("expected next handler to be called")
	}
}

func TestRequestIDFromHeader(t *testing.T) {
	newID := func() string {
		return "should-not-be-called"
	}
	handler := RequestID(newID)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("X-Request-ID", "existing-id")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if got := rec.Header().Get("X-Request-ID"); got != "existing-id" {
		t.Errorf("X-Request-ID = %q, want %q", got, "existing-id")
	}
}

func TestRequestIDGenerateWhenMissing(t *testing.T) {
	generated := "generated-id"
	newID := func() string {
		return generated
	}
	handler := RequestID(newID)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if got := rec.Header().Get("X-Request-ID"); got != generated {
		t.Errorf("X-Request-ID = %q, want %q", got, generated)
	}
}

func TestRequestIDNilGenerator(t *testing.T) {
	handler := RequestID(nil)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if got := rec.Header().Get("X-Request-ID"); got != "" {
		t.Errorf("expected no X-Request-ID when generator is nil, got %q", got)
	}
}

func TestRequestIDExistingAndGenerator(t *testing.T) {
	// When the header already exists and is valid, the generator should NOT be called
	called := false
	newID := func() string {
		called = true
		return "should-not-be-used"
	}
	handler := RequestID(newID)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("X-Request-ID", "from-client")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if called {
		t.Error("generator should not be called when header already exists")
	}
	if got := rec.Header().Get("X-Request-ID"); got != "from-client" {
		t.Errorf("X-Request-ID = %q, want %q", got, "from-client")
	}
}

func TestIsValidRequestID(t *testing.T) {
	tests := []struct {
		id    string
		valid bool
	}{
		{"", false},
		{"abc-123_def", true},
		{"550e8400-e29b-41d4-a716-446655440000", true},
		{"UPPER-case_123", true},
		{"has space", false},
		{"has@special!", false},
		{"has/dot.exe", false},
		{"a", true},
		{string(make([]byte, 129)), false},
		{"a1234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567", true},
	}

	for _, tt := range tests {
		if got := isValidRequestID(tt.id); got != tt.valid {
			t.Errorf("isValidRequestID(%q) = %v, want %v", truncateID(tt.id), got, tt.valid)
		}
	}
}

func truncateID(id string) string {
	if len(id) > 20 {
		return id[:20] + "..."
	}
	return id
}

func TestRequestIDInvalidClientIDFallsBackToGenerator(t *testing.T) {
	generated := "generated-id"
	newID := func() string {
		return generated
	}
	handler := RequestID(newID)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("X-Request-ID", "has spaces and @special!")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if got := rec.Header().Get("X-Request-ID"); got != generated {
		t.Errorf("X-Request-ID = %q, want %q (should fall back to generator for invalid ID)", got, generated)
	}
}

func TestRequestIDTooLongClientIDFallsBackToGenerator(t *testing.T) {
	generated := "generated-id"
	newID := func() string {
		return generated
	}
	handler := RequestID(newID)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	longID := string(make([]byte, 200))
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("X-Request-ID", longID)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if got := rec.Header().Get("X-Request-ID"); got != generated {
		t.Errorf("X-Request-ID = %q, want %q (should fall back to generator for too-long ID)", got, generated)
	}
}

func TestRequestIDEmptyClientIDGenerates(t *testing.T) {
	generated := "generated-id"
	newID := func() string {
		return generated
	}
	handler := RequestID(newID)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("X-Request-ID", "")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if got := rec.Header().Get("X-Request-ID"); got != generated {
		t.Errorf("X-Request-ID = %q, want %q", got, generated)
	}
}
