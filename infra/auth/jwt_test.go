package auth

import (
	"crypto/rand"
	"crypto/rsa"
	"testing"
	"time"

	golangJwt "github.com/golang-jwt/jwt/v5"
)

func TestGenerateAndValidate(t *testing.T) {
	secret := []byte("test-secret-32-chars-long-for-hmac!!")
	claims := NewClaims("user_1", "organization_a", "admin")

	token, err := GenerateToken(claims, secret)
	if err != nil {
		t.Fatalf("GenerateToken: %v", err)
	}
	if token == "" {
		t.Fatal("expected non-empty token")
	}

	parsed, err := ValidateToken(token, secret)
	if err != nil {
		t.Fatalf("ValidateToken: %v", err)
	}
	if parsed.UserID != "user_1" {
		t.Errorf("UserID = %q, want %q", parsed.UserID, "user_1")
	}
	if parsed.OrganizationID != "organization_a" {
		t.Errorf("OrganizationID = %q, want %q", parsed.OrganizationID, "organization_a")
	}
}

func TestValidateWithWrongSecret(t *testing.T) {
	secret := []byte("correct-secret-32-chars-long-for-hm")
	claims := NewClaims("u1", "t1", "admin")

	token, err := GenerateToken(claims, secret)
	if err != nil {
		t.Fatalf("GenerateToken: %v", err)
	}

	_, err = ValidateToken(token, []byte("wrong-secret-32-chars-long-for-hmac"))
	if err == nil {
		t.Fatal("expected error validating with wrong secret")
	}
}

func TestValidateExpiredToken(t *testing.T) {
	secret := []byte("test-secret-32-chars-long-for-hmac!!")
	claims := NewClaims("u1", "t1", "admin")
	claims.ExpiresAt = golangJwt.NewNumericDate(time.Now().Add(-1 * time.Hour))

	token, err := GenerateToken(claims, secret)
	if err != nil {
		t.Fatalf("GenerateToken: %v", err)
	}

	_, err = ValidateToken(token, secret)
	if err == nil {
		t.Fatal("expected error for expired token")
	}
}

func TestValidateMalformedToken(t *testing.T) {
	secret := []byte("test-secret-32-chars-long-for-hmac!!")
	_, err := ValidateToken("not-a-jwt", secret)
	if err == nil {
		t.Fatal("expected error for malformed token")
	}
}

func TestNewClaimsDefaultExpiry(t *testing.T) {
	claims := NewClaims("u1", "t1", "admin")
	if claims.ExpiresAt == nil {
		t.Fatal("expected ExpiresAt to be set")
	}
	if claims.IssuedAt == nil {
		t.Fatal("expected IssuedAt to be set")
	}
}

func TestGenerateAndValidateRSA(t *testing.T) {
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}

	claims := NewClaims("user_rsa", "organization_rsa", "editor")
	token, err := GenerateRSA(claims, priv)
	if err != nil {
		t.Fatalf("GenerateRSA: %v", err)
	}
	if token == "" {
		t.Fatal("expected non-empty token")
	}

	parsed, err := ValidateRSA(token, &priv.PublicKey)
	if err != nil {
		t.Fatalf("ValidateRSA: %v", err)
	}
	if parsed.UserID != "user_rsa" {
		t.Errorf("UserID = %q, want %q", parsed.UserID, "user_rsa")
	}
	if parsed.OrganizationID != "organization_rsa" {
		t.Errorf("OrganizationID = %q, want %q", parsed.OrganizationID, "organization_rsa")
	}
	if parsed.Role != "editor" {
		t.Errorf("Role = %q, want %q", parsed.Role, "editor")
	}
}

func TestValidateRSAWrongKey(t *testing.T) {
	key1, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate key1: %v", err)
	}
	key2, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate key2: %v", err)
	}

	claims := NewClaims("u1", "t1", "admin")
	token, err := GenerateRSA(claims, key1)
	if err != nil {
		t.Fatalf("GenerateRSA: %v", err)
	}

	_, err = ValidateRSA(token, &key2.PublicKey)
	if err == nil {
		t.Fatal("expected error validating with wrong public key")
	}
}
