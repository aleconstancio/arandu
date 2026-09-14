package auth

import (
	"testing"
)

func TestHashAndCheck(t *testing.T) {
	hash, err := HashPassword("my-secret-password")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if hash == "" {
		t.Fatal("expected non-empty hash")
	}

	if !CheckPassword("my-secret-password", hash) {
		t.Error("CheckPassword with correct password: expected true, got false")
	}

	if CheckPassword("wrong-password", hash) {
		t.Error("CheckPassword with wrong password: expected false, got true")
	}
}

func TestHashIsDifferentEachTime(t *testing.T) {
	h1, _ := HashPassword("same")
	h2, _ := HashPassword("same")
	if h1 == h2 {
		t.Error("bcrypt should produce different hashes each time")
	}
}

func TestCheckPasswordWithInvalidHash(t *testing.T) {
	if CheckPassword("pass", "not-a-hash") {
		t.Error("expected false for invalid hash")
	}
}
