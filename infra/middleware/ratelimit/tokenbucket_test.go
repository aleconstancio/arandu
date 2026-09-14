package ratelimit

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestTokenBucketAllowFirstRequest(t *testing.T) {
	tb := NewTokenBucketLimiter(10, 5)
	if !tb.Allow("ip-1") {
		t.Fatal("first request should be allowed")
	}
}

func TestTokenBucketBlocksAfterBurst(t *testing.T) {
	tb := NewTokenBucketLimiter(1, 2)
	for i := 0; i < 2; i++ {
		if !tb.Allow("ip-1") {
			t.Fatalf("request %d should be allowed", i+1)
		}
	}
	if tb.Allow("ip-1") {
		t.Fatal("third request should be blocked")
	}
}

func TestTokenBucketMiddleware(t *testing.T) {
	tb := NewTokenBucketLimiter(1, 1)
	handler := tb.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/", nil)
	handler.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("first request: status = %d, want 200", w.Code)
	}

	w2 := httptest.NewRecorder()
	r2 := httptest.NewRequest("GET", "/", nil)
	handler.ServeHTTP(w2, r2)
	if w2.Code != http.StatusTooManyRequests {
		t.Fatalf("second request: status = %d, want 429", w2.Code)
	}
}

func TestTokenBucketCleanupExpired(t *testing.T) {
	tb := NewTokenBucketLimiter(10, 5)
	tb.Allow("old-key")
	tb.Allow("new-key")

	// Manually backdate old-key's last access
	tb.mu.Lock()
	tb.entries["old-key"].last = time.Now().Add(-10 * time.Minute)
	tb.mu.Unlock()

	tb.CleanupExpired(5 * time.Minute)

	tb.mu.Lock()
	defer tb.mu.Unlock()
	if _, exists := tb.entries["old-key"]; exists {
		t.Fatal("old-key should have been cleaned up")
	}
	if _, exists := tb.entries["new-key"]; !exists {
		t.Fatal("new-key should still exist")
	}
}
