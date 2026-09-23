package auth

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"sync"
	"time"

	golangJwt "github.com/golang-jwt/jwt/v5"
)

type SupabaseConfig struct {
	URL     string
	AnonKey string
}

type JwksResponse struct {
	Keys []JwksKey `json:"keys"`
}

type JwksKey struct {
	Kty string `json:"kty"`
	Use string `json:"use"`
	Alg string `json:"alg"`
	Kid string `json:"kid"`
	N   string `json:"n"`
	E   string `json:"e"`
	Crv string `json:"crv"`
	X   string `json:"x"`
	Y   string `json:"y"`
}

type supabaseValidator struct {
	cfg        SupabaseConfig
	jwksURL    string
	mu         sync.RWMutex
	cachedKeys map[string]*rsa.PublicKey
	ecKeys     map[string]*ecdsa.PublicKey
	lastFetch  time.Time
	cacheTTL   time.Duration
	client     *http.Client
}

type SupabaseValidator struct {
	v *supabaseValidator
}

func NewSupabaseValidator(cfg SupabaseConfig) *SupabaseValidator {
	return &SupabaseValidator{
		v: &supabaseValidator{
			cfg:        cfg,
			jwksURL:    cfg.URL + "/auth/v1/.well-known/jwks.json",
			cachedKeys: make(map[string]*rsa.PublicKey),
			ecKeys:     make(map[string]*ecdsa.PublicKey),
			cacheTTL:   15 * time.Minute,
			client:     &http.Client{Timeout: 10 * time.Second},
		},
	}
}

func (sv *SupabaseValidator) ValidateToken(tokenString string) (*golangJwt.MapClaims, error) {
	rsaKeys, ecKeys, err := sv.v.getKeys()
	if err != nil {
		return nil, fmt.Errorf("failed to get JWKS keys: %w", err)
	}

	token, err := golangJwt.Parse(tokenString, func(token *golangJwt.Token) (interface{}, error) {
		switch token.Method.(type) {
		case *golangJwt.SigningMethodRSA:
			kid, ok := token.Header["kid"].(string)
			if !ok {
				return nil, fmt.Errorf("token missing kid header")
			}
			key, exists := rsaKeys[kid]
			if !exists {
				return nil, fmt.Errorf("unknown kid: %s", kid)
			}
			return key, nil
		case *golangJwt.SigningMethodECDSA:
			kid, ok := token.Header["kid"].(string)
			if !ok {
				return nil, fmt.Errorf("token missing kid header")
			}
			ecKey, exists := ecKeys[kid]
			if !exists {
				return nil, fmt.Errorf("unknown EC kid: %s", kid)
			}
			return ecKey, nil
		default:
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
	}, golangJwt.WithLeeway(5*time.Second))

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(golangJwt.MapClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	return &claims, nil
}

func (v *supabaseValidator) getKeys() (map[string]*rsa.PublicKey, map[string]*ecdsa.PublicKey, error) {
	v.mu.RLock()
	if time.Since(v.lastFetch) < v.cacheTTL && (len(v.cachedKeys) > 0 || len(v.ecKeys) > 0) {
		defer v.mu.RUnlock()
		return v.cachedKeys, v.ecKeys, nil
	}
	v.mu.RUnlock()

	return v.fetchKeys()
}

func (v *supabaseValidator) fetchKeys() (map[string]*rsa.PublicKey, map[string]*ecdsa.PublicKey, error) {
	v.mu.Lock()
	defer v.mu.Unlock()

	if time.Since(v.lastFetch) < v.cacheTTL && (len(v.cachedKeys) > 0 || len(v.ecKeys) > 0) {
		return v.cachedKeys, v.ecKeys, nil
	}

	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, v.jwksURL, nil)
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("apikey", v.cfg.AnonKey)

	resp, err := v.client.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, nil, fmt.Errorf("jwks request failed: %s", resp.Status)
	}

	var jwks JwksResponse
	if err := json.NewDecoder(resp.Body).Decode(&jwks); err != nil {
		return nil, nil, err
	}

	keys := make(map[string]*rsa.PublicKey)
	ecKeys := make(map[string]*ecdsa.PublicKey)
	for _, jwk := range jwks.Keys {
		if jwk.Kty == "RSA" {
			key, err := jwk.toRSAPublicKey()
			if err != nil {
				continue
			}
			keys[jwk.Kid] = key
		} else if jwk.Kty == "EC" {
			key, err := jwk.toECDSAPublicKey()
			if err != nil {
				continue
			}
			ecKeys[jwk.Kid] = key
		}
	}

	v.cachedKeys = keys
	v.ecKeys = ecKeys
	v.lastFetch = time.Now()
	return keys, ecKeys, nil
}

func (k JwksKey) toRSAPublicKey() (*rsa.PublicKey, error) {
	nBytes, err := base64.RawURLEncoding.DecodeString(k.N)
	if err != nil {
		return nil, err
	}
	eBytes, err := base64.RawURLEncoding.DecodeString(k.E)
	if err != nil {
		return nil, err
	}

	n := new(big.Int).SetBytes(nBytes)
	e := new(big.Int).SetBytes(eBytes)

	return &rsa.PublicKey{
		N: n,
		E: int(e.Int64()),
	}, nil
}

func (k JwksKey) toECDSAPublicKey() (*ecdsa.PublicKey, error) {
	var curve elliptic.Curve
	switch k.Crv {
	case "P-256":
		curve = elliptic.P256()
	case "P-384":
		curve = elliptic.P384()
	case "P-521":
		curve = elliptic.P521()
	default:
		return nil, fmt.Errorf("unsupported curve: %s", k.Crv)
	}

	xBytes, err := base64.RawURLEncoding.DecodeString(k.X)
	if err != nil {
		return nil, err
	}
	yBytes, err := base64.RawURLEncoding.DecodeString(k.Y)
	if err != nil {
		return nil, err
	}

	x := new(big.Int).SetBytes(xBytes)
	y := new(big.Int).SetBytes(yBytes)

	return &ecdsa.PublicKey{
		Curve: curve,
		X:     x,
		Y:     y,
	}, nil
}
