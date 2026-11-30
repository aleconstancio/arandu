package guard

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"sync"

	"github.com/aleconstancio/probat"
)

// TokenVault seals and unseals reversible PII TokenMaps across distributed workers
// so plaintext PII never appears in durable checkpoints or ledger entries.
type TokenVault interface {
	Seal(ctx context.Context, scope probat.Scope, subjectID string, tm *TokenMap) ([]byte, error)
	Unseal(ctx context.Context, scope probat.Scope, subjectID string, sealed []byte) (*TokenMap, error)
}

// AESGCMTokenVault encrypts TokenMaps with AES-256-GCM bound to tenant_id:subject_id AAD.
// Safe for stateless multi-replica cloud workers sharing a 32-byte key.
type AESGCMTokenVault struct {
	key []byte
}

// NewAESGCMTokenVault creates an AES-256-GCM TokenVault using a 32-byte key.
func NewAESGCMTokenVault(key []byte) (*AESGCMTokenVault, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("%w: AES-256-GCM key must be exactly 32 bytes", probat.ErrValidation)
	}
	cp := make([]byte, 32)
	copy(cp, key)
	return &AESGCMTokenVault{key: cp}, nil
}

// Seal encrypts tm into an authenticated ciphertext envelope bound to scope.TenantID and subjectID.
func (v *AESGCMTokenVault) Seal(_ context.Context, scope probat.Scope, subjectID string, tm *TokenMap) ([]byte, error) {
	return sealWithKey(v.key, scope.TenantID+":"+subjectID, tm)
}

// Unseal authenticates and decrypts a sealed TokenMap envelope for scope.TenantID and subjectID.
func (v *AESGCMTokenVault) Unseal(_ context.Context, scope probat.Scope, subjectID string, sealed []byte) (*TokenMap, error) {
	return unsealWithKey(v.key, scope.TenantID+":"+subjectID, sealed)
}

// KeyringVault implements LGPD/GDPR crypto-shredding: each (tenant_id, subject_id) gets its
// own 32-byte AES-256-GCM data-encryption key. Calling Shred destroys the subject key so
// sealed PII becomes permanently unrecoverable while leaving hash-chained ledger entries intact.
type KeyringVault struct {
	mu   sync.RWMutex
	keys map[string][]byte // key: tenantID + "\x00" + subjectID
}

// NewKeyringVault creates an in-memory crypto-shreddable TokenVault.
func NewKeyringVault() *KeyringVault {
	return &KeyringVault{keys: make(map[string][]byte)}
}

// Seal encrypts tm using the subject's dedicated 32-byte key (generated on first use).
func (kv *KeyringVault) Seal(_ context.Context, scope probat.Scope, subjectID string, tm *TokenMap) ([]byte, error) {
	if scope.TenantID == "" || subjectID == "" {
		return nil, fmt.Errorf("%w: tenant_id and subject_id are required", probat.ErrValidation)
	}
	k := scope.TenantID + "\x00" + subjectID
	kv.mu.Lock()
	dek, ok := kv.keys[k]
	if !ok {
		dek = make([]byte, 32)
		if _, err := io.ReadFull(rand.Reader, dek); err != nil {
			kv.mu.Unlock()
			return nil, fmt.Errorf("guard: generate subject key: %w", err)
		}
		kv.keys[k] = dek
	}
	kv.mu.Unlock()
	return sealWithKey(dek, scope.TenantID+":"+subjectID, tm)
}

// Unseal decrypts sealed using the subject's dedicated key, failing closed if shredded.
func (kv *KeyringVault) Unseal(_ context.Context, scope probat.Scope, subjectID string, sealed []byte) (*TokenMap, error) {
	if len(sealed) == 0 {
		return NewTokenMap(), nil
	}
	k := scope.TenantID + "\x00" + subjectID
	kv.mu.RLock()
	dek, ok := kv.keys[k]
	kv.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("%w: subject key shredded or missing", probat.ErrNotFound)
	}
	return unsealWithKey(dek, scope.TenantID+":"+subjectID, sealed)
}

// Shred permanently destroys the subject's encryption key (LGPD/GDPR right to erasure).
func (kv *KeyringVault) Shred(tenantID, subjectID string) bool {
	k := tenantID + "\x00" + subjectID
	kv.mu.Lock()
	defer kv.mu.Unlock()
	dek, ok := kv.keys[k]
	if !ok {
		return false
	}
	clear(dek)
	delete(kv.keys, k)
	return true
}

func sealWithKey(key []byte, aadStr string, tm *TokenMap) ([]byte, error) {
	if tm == nil || tm.Len() == 0 {
		return nil, nil
	}
	plain, err := json.Marshal(tm.Entries())
	if err != nil {
		return nil, fmt.Errorf("guard: marshal token map: %w", err)
	}
	block, err := aes.NewCipher(key)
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
	return gcm.Seal(nonce, nonce, plain, []byte(aadStr)), nil
}

func unsealWithKey(key []byte, aadStr string, sealed []byte) (*TokenMap, error) {
	if len(sealed) == 0 {
		return NewTokenMap(), nil
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("guard: aes cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("guard: gcm: %w", err)
	}
	ns := gcm.NonceSize()
	if len(sealed) < ns {
		return nil, fmt.Errorf("%w: sealed token payload too short", probat.ErrValidation)
	}
	nonce, ciphertext := sealed[:ns], sealed[ns:]
	// #nosec G407 -- nonce is read from the sealed envelope generated via crypto/rand in sealWithKey
	plain, err := gcm.Open(nil, nonce, ciphertext, []byte(aadStr))
	if err != nil {
		return nil, fmt.Errorf("%w: unseal token map: %w", probat.ErrBlocked, err)
	}
	var entries map[string]TokenEntry
	if err := json.Unmarshal(plain, &entries); err != nil {
		return nil, fmt.Errorf("guard: unmarshal token map: %w", err)
	}
	return NewTokenMapFromEntries(entries), nil
}
