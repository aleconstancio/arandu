package ratelimit

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestAllowFirstRequest(t *testing.T) {
	rl := New(10)
	if !rl.Allow("ip-1") {
		t.Fatal("first request should be allowed")
	}
}

func TestAllowWithinLimit(t *testing.T) {
	rl := New(5)
	for i := 0; i < 5; i++ {
		if !rl.Allow("ip-1") {
			t.Fatalf("request %d should be allowed", i+1)
		}
	}
}

func TestBlockAfterBurst(t *testing.T) {
	rl := New(1)
	rl.Allow("ip-1")
	rl.Allow("ip-1") // burst allows 2
	if rl.Allow("ip-1") {
		t.Fatal("third request should be blocked (burst = 2)")
	}
}

func TestDifferentKeysIndependent(t *testing.T) {
	rl := New(3)
	for i := 0; i < 3; i++ {
		rl.Allow("ip-a")
	}
	if !rl.Allow("ip-b") {
		t.Fatal("different IP should not share rate limit")
	}
}

func TestCleanupExpired(t *testing.T) {
	rl := New(10)
	rl.Allow("ip-1")
	if len(rl.entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(rl.entries))
	}

	for _, e := range rl.entries {
		e.windowStart = time.Now().UTC().Add(-3 * time.Minute)
	}

	rl.CleanupExpired()
	if len(rl.entries) != 0 {
		t.Fatalf("expected 0 entries after cleanup, got %d", len(rl.entries))
	}
}

func TestMiddlewareBlocksExcess(t *testing.T) {
	rl := New(1)
	handler := rl.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// First two requests are allowed (burst = 2)
	for i := 0; i < 2; i++ {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", "/", nil)
		handler.ServeHTTP(w, r)
		if w.Code != http.StatusOK {
			t.Fatalf("request %d: status = %d, want 200", i+1, w.Code)
		}
	}

	// Third request should be blocked
	w3 := httptest.NewRecorder()
	r3 := httptest.NewRequest("GET", "/", nil)
	handler.ServeHTTP(w3, r3)
	if w3.Code != http.StatusTooManyRequests {
		t.Errorf("third request: status = %d, want 429", w3.Code)
	}
}

func TestReadClientIP(t *testing.T) {
	tests := []struct {
		name string
		req  *http.Request
		want string
	}{
		{"X-Forwarded-For last", func() *http.Request {
			r := httptest.NewRequest("GET", "/", nil)
			r.Header.Set("X-Forwarded-For", "10.0.0.1, 192.0.2.1")
			return r
		}(), "192.0.2.1"},
		{"X-Real-IP", func() *http.Request {
			r := httptest.NewRequest("GET", "/", nil)
			r.Header.Set("X-Real-IP", "10.0.0.1")
			return r
		}(), "10.0.0.1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := readClientIP(tt.req)
			if got != tt.want {
				t.Errorf("readClientIP = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestTrustedProxies(t *testing.T) {
	rlTrusted := New(10, WithTrustAllProxies(false), WithTrustedProxies("127.0.0.1"))

	rTrusted := httptest.NewRequest("GET", "/", nil)
	rTrusted.RemoteAddr = "127.0.0.1:1234"
	rTrusted.Header.Set("X-Forwarded-For", "203.0.113.195")

	if got := rlTrusted.readClientIP(rTrusted); got != "203.0.113.195" {
		t.Errorf("expected 203.0.113.195 from trusted proxy, got %q", got)
	}

	rUntrusted := httptest.NewRequest("GET", "/", nil)
	rUntrusted.RemoteAddr = "198.51.100.1:1234"
	rUntrusted.Header.Set("X-Forwarded-For", "203.0.113.195")

	if got := rlTrusted.readClientIP(rUntrusted); got != "198.51.100.1" {
		t.Errorf("expected RemoteAddr 198.51.100.1 from untrusted caller, got %q", got)
	}
}
