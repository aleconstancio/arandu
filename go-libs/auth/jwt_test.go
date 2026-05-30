package auth

import (
	"testing"
	"time"

	golangJwt "github.com/golang-jwt/jwt/v5"
)

func TestGenerateAndValidate(t *testing.T) {
	secret := []byte("test-secret-32-chars-long-for-hmac!!")
	claims := NewClaims("user_1", "tenant_a", "admin")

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
	if parsed.TenantID != "tenant_a" {
		t.Errorf("TenantID = %q, want %q", parsed.TenantID, "tenant_a")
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
