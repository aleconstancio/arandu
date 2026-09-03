// Package dedup provides deduplication of context items across layers.
package dedup

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strings"

	"github.com/aleconstancio/arandu/v2/engine/core/prompt/promptcore"
)

var wordRe = regexp.MustCompile(`\b\w+\b`)

// DefaultJaccardThreshold is the default similarity threshold for fuzzy deduplication.
const DefaultJaccardThreshold = 0.85

// Deduplicator removes duplicate context items across layers using a 3-tier
// strategy: exact ID match, content hash, and Jaccard token similarity.
type Deduplicator struct {
	// JaccardThreshold controls semantic similarity cutoff (0.0-1.0).
	// Items with Jaccard similarity >= this value are considered duplicates.
	JaccardThreshold float64
}

// NewDeduplicator creates a deduplicator with the given Jaccard threshold.
func NewDeduplicator(threshold float64) *Deduplicator {
	if threshold <= 0 || threshold > 1 {
		threshold = DefaultJaccardThreshold
	}
	return &Deduplicator{JaccardThreshold: threshold}
}

// Deduplicate removes duplicates across layers. Layers must be sorted by
// priority descending — items in higher-priority layers are kept.
func (d *Deduplicator) Deduplicate(layers []promptcore.Layer, retrieved map[string][]promptcore.ContextItem) map[string][]promptcore.ContextItem {
	seenIDs := make(map[string]bool)
	seenHashes := make(map[string]bool)
	var seenWordSets []map[string]bool

	result := make(map[string][]promptcore.ContextItem, len(layers))

	for _, layer := range layers {
		items := retrieved[layer.Name]
		var kept []promptcore.ContextItem

		for _, item := range items {
			// 1. Exact ID dedup.
			if seenIDs[item.ID] {
				continue
			}

			// 2. Content hash dedup.
			normalized := strings.Join(strings.Fields(item.Content), " ")
			hash := sha256sum(normalized)
			if seenHashes[hash] {
				continue
			}

			// 3. Jaccard similarity dedup.
			wordSet := tokenize(normalized)
			if d.isSemanticallyDuplicate(wordSet, seenWordSets) {
				continue
			}

			// Keep.
			seenIDs[item.ID] = true
			seenHashes[hash] = true
			if len(wordSet) > 0 {
				seenWordSets = append(seenWordSets, wordSet)
			}
			kept = append(kept, item)
		}

		result[layer.Name] = kept
	}

	return result
}

func (d *Deduplicator) isSemanticallyDuplicate(wordSet map[string]bool, existing []map[string]bool) bool {
	for _, other := range existing {
		if jaccard(wordSet, other) >= d.JaccardThreshold {
			return true
		}
	}
	return false
}

func jaccard(a, b map[string]bool) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	intersection := 0
	for word := range a {
		if b[word] {
			intersection++
		}
	}
	union := len(a) + len(b) - intersection
	if union == 0 {
		return 0
	}
	return float64(intersection) / float64(union)
}

func tokenize(text string) map[string]bool {
	words := wordRe.FindAllString(strings.ToLower(text), -1)
	set := make(map[string]bool, len(words))
	for _, w := range words {
		set[w] = true
	}
	return set
}

func sha256sum(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}
