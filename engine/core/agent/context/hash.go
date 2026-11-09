package context

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"hash"
	"sort"
)

// hashVersion versions the canonical snapshot encoding. Changing the encoding
// requires bumping it so old and new hashes cannot collide by accident.
const hashVersion = "arandu.context/v1"

// SnapshotHash returns a stable hash of the context segments. It covers each
// segment's kind, ID and content; token counts are derived and excluded. The
// order of segments does not matter, so the same context assembled in a
// different order produces the same hash.
//
// The hash identifies a context revision, not a security boundary. Record it in
// checkpoints or artifact revisions to detect when the context changed.
func SnapshotHash(segments []Segment) string {
	ordered := make([]Segment, len(segments))
	copy(ordered, segments)
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].Kind != ordered[j].Kind {
			return ordered[i].Kind < ordered[j].Kind
		}
		if ordered[i].ID != ordered[j].ID {
			return ordered[i].ID < ordered[j].ID
		}
		return ordered[i].Content < ordered[j].Content
	})

	h := sha256.New()
	writeField(h, []byte(hashVersion))
	for _, segment := range ordered {
		writeField(h, []byte(segment.Kind))
		writeField(h, []byte(segment.ID))
		writeField(h, []byte(segment.Content))
	}
	return hex.EncodeToString(h.Sum(nil))
}

func writeField(h hash.Hash, value []byte) {
	var length [8]byte
	binary.BigEndian.PutUint64(length[:], uint64(len(value)))
	_, _ = h.Write(length[:])
	_, _ = h.Write(value)
}
