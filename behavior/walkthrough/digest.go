package walkthrough

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

// digestRange returns the SHA-256 of the inclusive 1-based line range. Content
// line endings are normalized to LF before hashing.
func digestRange(content string, start, end int) (string, error) {
	if start < 1 {
		return "", fmt.Errorf("%w: start line must be at least 1", ErrInvalidAnchor)
	}
	if end < start {
		return "", fmt.Errorf("%w: end line %d is before start line %d", ErrInvalidAnchor, end, start)
	}

	lines := splitContent(content)
	if end > len(lines) {
		return "", fmt.Errorf(
			"%w: line range %d-%d exceeds %d lines",
			ErrInvalidAnchor, start, end, len(lines),
		)
	}
	sum := sha256.Sum256([]byte(strings.Join(lines[start-1:end], "\n")))
	return hex.EncodeToString(sum[:]), nil
}

func splitContent(content string) []string {
	return strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
}
