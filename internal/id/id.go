// Package id generates cryptographically random prefixed identifiers using stdlib crypto/rand.
package id

import (
	"crypto/rand"
	"encoding/hex"
)

// New returns a random identifier prefixed with prefix (e.g. "ev_a1b2...").
func New(prefix string) string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return prefix + hex.EncodeToString(b[:])
}
