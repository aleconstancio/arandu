package resilience

import (
	"testing"
	"time"
)

func TestTokenBucket_Allow(t *testing.T) {
	tb := NewTokenBucket("test", 10, 10)

	for i := 0; i < 10; i++ {
		if !tb.Allow() {
			t.Fatalf("expected Allow() true at iteration %d", i)
		}
	}

	if tb.Allow() {
		t.Fatal("expected Allow() false after exhausting tokens")
	}
}

func TestTokenBucket_Refill(t *testing.T) {
	tb := NewTokenBucket("test", 100, 5)

	for i := 0; i < 5; i++ {
		tb.Allow()
	}

	if tb.Allow() {
		t.Fatal("expected false after exhausting")
	}

	time.Sleep(50 * time.Millisecond)

	if !tb.Allow() {
		t.Fatal("expected true after refill period")
	}
}

func TestTokenBucket_AllowN(t *testing.T) {
	tb := NewTokenBucket("test", 10, 10)

	if !tb.AllowN(5) {
		t.Fatal("expected AllowN(5) true")
	}

	if !tb.AllowN(5) {
		t.Fatal("expected AllowN(5) true")
	}

	if tb.AllowN(1) {
		t.Fatal("expected AllowN(1) false")
	}
}

func TestTokenBucket_Tokens(t *testing.T) {
	tb := NewTokenBucket("test", 100, 10)

	tokens := tb.Tokens()
	if tokens < 9.9 || tokens > 10.0 {
		t.Fatalf("expected ~10 tokens, got %f", tokens)
	}

	tb.Allow()
	tokens = tb.Tokens()
	if tokens < 8.9 || tokens > 9.1 {
		t.Fatalf("expected ~9 tokens, got %f", tokens)
	}
}

func TestTokenBucket_Key(t *testing.T) {
	tb := NewTokenBucket("my-key", 10, 10)
	if tb.Key() != "my-key" {
		t.Fatalf("expected 'my-key', got %s", tb.Key())
	}
}
