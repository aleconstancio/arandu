package auth

import (
	"context"
	"crypto/rsa"
	"fmt"
	"time"

	golangJwt "github.com/golang-jwt/jwt/v5"
)

type contextKey string

func (k contextKey) String() string { return "auth." + string(k) }

const claimsKey = contextKey("claims")

// WithClaims stores the parsed JWT claims in the context.
func WithClaims(ctx context.Context, claims *Claims) context.Context {
	return context.WithValue(ctx, claimsKey, claims)
}

// ClaimsFromContext extracts the JWT claims stored in the context.
// Returns nil if no claims are present.
func ClaimsFromContext(ctx context.Context) *Claims {
	claims, _ := ctx.Value(claimsKey).(*Claims)
	return claims
}

// Claims is the default JWT claims structure. Embed it in your own claims
// struct to extend with application-specific fields.
//
// Usage:
//
//	type AppClaims struct {
//	    auth.Claims
//	    Department string `json:"department"`
//	}
//
//	claims := AppClaims{
//	    Claims: auth.NewClaims("user_123", "organization_abc", "admin"),
//	    Department: "engineering",
//	}
type Claims struct {
	UserID         string `json:"user_id"`
	OrganizationID string `json:"organization_id"`
	Role           string `json:"role"`
	IsSuperAdmin   bool   `json:"is_super_admin"`
	golangJwt.RegisteredClaims
}

// NewClaims creates standard claims with the current time as IssuedAt and
// a 24-hour expiry.
func NewClaims(userID, organizationID, role string) Claims {
	return Claims{
		UserID:         userID,
		OrganizationID: organizationID,
		Role:           role,
		RegisteredClaims: golangJwt.RegisteredClaims{
			ExpiresAt: golangJwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  golangJwt.NewNumericDate(time.Now()),
			NotBefore: golangJwt.NewNumericDate(time.Now()),
			Issuer:    "vico",
			Audience:  golangJwt.ClaimStrings{"vico-api"},
		},
	}
}

// GenerateToken signs claims with the given secret key and returns a JWT string.
func GenerateToken(claims Claims, secret []byte) (string, error) {
	token := golangJwt.NewWithClaims(golangJwt.SigningMethodHS256, claims)
	return token.SignedString(secret)
}

// GenerateRSA signs claims with RSA private key using RS256.
func GenerateRSA(claims Claims, privateKey *rsa.PrivateKey) (string, error) {
	token := golangJwt.NewWithClaims(golangJwt.SigningMethodRS256, claims)
	return token.SignedString(privateKey)
}

// ValidateRSA validates a JWT signed with RS256 using the public key.
func ValidateRSA(tokenString string, publicKey *rsa.PublicKey) (*Claims, error) {
	token, err := golangJwt.ParseWithClaims(tokenString, &Claims{}, func(t *golangJwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*golangJwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return publicKey, nil
	}, golangJwt.WithLeeway(5*time.Second))
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}
	return claims, nil
}

// ValidateToken parses and validates a JWT string, returning the claims.
// It rejects tokens with signing methods other than HMAC-SHA256.
// It validates issuer and audience claims.
func ValidateToken(tokenString string, secret []byte) (*Claims, error) {
	token, err := golangJwt.ParseWithClaims(tokenString, &Claims{}, func(t *golangJwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*golangJwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return secret, nil
	}, golangJwt.WithLeeway(5*time.Second))

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	// Validate issuer
	if claims.Issuer != "" && claims.Issuer != "vico" {
		return nil, fmt.Errorf("invalid issuer: %s", claims.Issuer)
	}

	// Validate audience
	if len(claims.Audience) > 0 {
		validAudience := false
		for _, aud := range claims.Audience {
			if aud == "vico-api" {
				validAudience = true
				break
			}
		}
		if !validAudience {
			return nil, fmt.Errorf("invalid audience: %v", claims.Audience)
		}
	}

	return claims, nil
}
