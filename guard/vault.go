package guard

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"

	"github.com/aleconstancio/arandu"
)

// TokenVault seals and unseals reversible PII TokenMaps across distributed workers
// so plaintext PII never appears in durable checkpoints.
type TokenVault interface {
	Seal(ctx context.Context, scope arandu.Scope, runID string, tm *TokenMap) ([]byte, error)
	Unseal(ctx context.Context, scope arandu.Scope, runID string, sealed []byte) (*TokenMap, error)
}

// AESGCMTokenVault encrypts TokenMaps with AES-256-GCM bound to tenant_id:run_id AAD.
// Safe for stateless multi-replica cloud workers sharing a 32-byte key.
type AESGCMTokenVault struct {
	key []byte
}

// NewAESGCMTokenVault creates an AES-256-GCM TokenVault using a 32-byte key.
func NewAESGCMTokenVault(key []byte) (*AESGCMTokenVault, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("%w: AES-256-GCM key must be exactly 32 bytes", arandu.ErrValidation)
	}
	cp := make([]byte, 32)
	copy(cp, key)
	return &AESGCMTokenVault{key: cp}, nil
}

// Seal encrypts tm into an authenticated ciphertext envelope bound to scope.TenantID and runID.
func (v *AESGCMTokenVault) Seal(_ context.Context, scope arandu.Scope, runID string, tm *TokenMap) ([]byte, error) {
	if tm == nil || tm.Len() == 0 {
		return nil, nil
	}
	plain, err := json.Marshal(tm.Entries())
	if err != nil {
		return nil, fmt.Errorf("guard: marshal token map: %w", err)
	}
	block, err := aes.NewCipher(v.key)
	if err != nil {
		return nil, fmt.Errorf("guard: aes cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("guard: gcm: %w", err)
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("guard: nonce: %w", err)
	}
	aad := []byte(scope.TenantID + ":" + runID)
	sealed := gcm.Seal(nonce, nonce, plain, aad)
	return sealed, nil
}

// Unseal authenticates and decrypts a sealed TokenMap envelope for scope.TenantID and runID.
func (v *AESGCMTokenVault) Unseal(_ context.Context, scope arandu.Scope, runID string, sealed []byte) (*TokenMap, error) {
	if len(sealed) == 0 {
		return NewTokenMap(), nil
	}
	block, err := aes.NewCipher(v.key)
	if err != nil {
		return nil, fmt.Errorf("guard: aes cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("guard: gcm: %w", err)
	}
	ns := gcm.NonceSize()
	if len(sealed) < ns {
		return nil, fmt.Errorf("%w: sealed token payload too short", arandu.ErrValidation)
	}
	nonce, ciphertext := sealed[:ns], sealed[ns:]
	aad := []byte(scope.TenantID + ":" + runID)
	// #nosec G407 -- nonce is read from the sealed envelope generated via crypto/rand in Seal
	plain, err := gcm.Open(nil, nonce, ciphertext, aad)
	if err != nil {
		return nil, fmt.Errorf("%w: unseal token map: %w", arandu.ErrBlocked, err)
	}
	var entries map[string]TokenEntry
	if err := json.Unmarshal(plain, &entries); err != nil {
		return nil, fmt.Errorf("guard: unmarshal token map: %w", err)
	}
	return NewTokenMapFromEntries(entries), nil
}
