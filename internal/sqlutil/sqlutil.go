// Package sqlutil validates SQL identifiers and provides advisory lock helpers.
package sqlutil

import (
	"fmt"
	"hash/fnv"
	"math"
	"strings"
)

// ValidateIdentifier ensures a SQL table or schema identifier contains only safe characters.
func ValidateIdentifier(name string) error {
	if name == "" || len(name) > 63 {
		return fmt.Errorf("sqlutil: invalid identifier length for %q", name)
	}
	for i, r := range name {
		isLetter := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
		isDigit := r >= '0' && r <= '9'
		if i == 0 && !isLetter && r != '_' {
			return fmt.Errorf("sqlutil: invalid identifier start in %q", name)
		}
		if !isLetter && !isDigit && r != '_' {
			return fmt.Errorf("sqlutil: invalid character %q in identifier %q", r, name)
		}
	}
	return nil
}

// AdvisoryLockKey hashes parts into a deterministic signed 64-bit PostgreSQL advisory lock key.
func AdvisoryLockKey(parts ...string) int64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(strings.Join(parts, "\x00")))
	v := h.Sum64() & 0x7fffffffffffffff
	if v > math.MaxInt64 {
		return 0
	}
	return int64(v)
}
