package sessionimport

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

// Fingerprint returns a stable SHA-256 digest of a provider session's neutral
// content. It is used to make imports idempotent and to detect changed content.
// Timestamps are normalized to UTC so equivalent instants hash equally.
func Fingerprint(session ProviderSession) string {
	normalized := cloneSession(session)
	normalized.CreatedAt = normalized.CreatedAt.UTC()
	normalized.UpdatedAt = normalized.UpdatedAt.UTC()
	for i := range normalized.Turns {
		normalized.Turns[i].Timestamp = normalized.Turns[i].Timestamp.UTC()
	}

	encoded, err := json.Marshal(normalized)
	if err != nil {
		// ProviderSession only contains JSON-safe fields; a marshal failure is
		// not reachable through the public API.
		return ""
	}
	sum := sha256.Sum256(encoded)
	return hex.EncodeToString(sum[:])
}

func cloneSession(session ProviderSession) ProviderSession {
	cloned := session
	cloned.Metadata = cloneStringMap(session.Metadata)
	cloned.Turns = make([]Turn, len(session.Turns))
	for i, turn := range session.Turns {
		cloned.Turns[i] = turn
		cloned.Turns[i].Metadata = cloneStringMap(turn.Metadata)
	}
	return cloned
}

func cloneStringMap(src map[string]string) map[string]string {
	if src == nil {
		return nil
	}
	dst := make(map[string]string, len(src))
	for key, value := range src {
		dst[key] = value
	}
	return dst
}
