package runpg

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/aleconstancio/arandu/run"
)

func validateScope(tenantID, runID string) error {
	if tenantID == "" {
		return fmt.Errorf("%w: tenant id is required", run.ErrInvalidRequest)
	}
	if runID == "" {
		return fmt.Errorf("%w: run id is required", run.ErrInvalidRequest)
	}
	return nil
}

func validateJSON(field string, raw json.RawMessage) error {
	if len(raw) == 0 {
		return nil
	}
	if !json.Valid(raw) {
		return fmt.Errorf("%w: %s must be valid JSON", run.ErrInvalidRequest, field)
	}
	return nil
}

func createFingerprint(req *run.CreateRequest) [sha256.Size]byte {
	digest := sha256.New()
	writeFingerprintField(digest, []byte(req.WorkID))
	writeFingerprintField(digest, []byte(req.Kind))
	writeFingerprintField(digest, []byte(strconv.Itoa(req.MaxAttempts)))
	writeFingerprintField(digest, req.Input)
	writeFingerprintField(digest, req.State)

	var sum [sha256.Size]byte
	copy(sum[:], digest.Sum(nil))
	return sum
}

func writeFingerprintField(dst interface{ Write([]byte) (int, error) }, val []byte) {
	var lenBuf [8]byte
	binary.BigEndian.PutUint64(lenBuf[:], uint64(len(val)))
	_, _ = dst.Write(lenBuf[:])
	_, _ = dst.Write(val)
}

func randomID(prefix string) (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", fmt.Errorf("generate %s id: %w", prefix, err)
	}
	return prefix + hex.EncodeToString(raw[:]), nil
}

func cloneRaw(raw json.RawMessage) json.RawMessage {
	if raw == nil {
		return nil
	}
	return append(json.RawMessage(nil), raw...)
}
