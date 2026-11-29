package memory

import (
	"math"
	"strings"
	"time"

	"github.com/aleconstancio/arandu"
)

func scopedKey(tenantID, id string) string {
	return tenantID + "\x00" + id
}

func matchesScope(item, query arandu.Scope) bool {
	if item.TenantID != query.TenantID {
		return false
	}
	if query.SpaceID != "" && item.SpaceID != "" && item.SpaceID != query.SpaceID {
		return false
	}
	if query.AgentID != "" && item.AgentID != "" && item.AgentID != query.AgentID {
		return false
	}
	return true
}

func matchesBiTemporal(c Claim, asOf *time.Time) bool {
	if asOf == nil {
		return c.ValidUntil == nil
	}
	if c.IngestedAt.After(*asOf) {
		return false
	}
	if c.ValidFrom.After(*asOf) {
		return false
	}
	if c.ValidUntil != nil && !c.ValidUntil.After(*asOf) {
		return false
	}
	return true
}

func lexicalMatchScore(c Claim, queryTokens []string, subjSet map[string]bool) float64 {
	var score float64
	if subjSet[c.SubjectCanonical] {
		score += 2.0
	}
	if len(queryTokens) == 0 {
		return score
	}
	hay := c.SubjectCanonical + " " + c.Predicate + " " + c.ObjectCanonical + " " + c.NaturalText
	hits := tokenMatchCount(hay, queryTokens)
	return score + float64(hits)/float64(len(queryTokens))
}

func tokenMatchCount(text string, queryTokens []string) int {
	if len(queryTokens) == 0 {
		return 0
	}
	lower := strings.ToLower(text)
	hits := 0
	for _, tok := range queryTokens {
		if strings.Contains(lower, tok) {
			hits++
		}
	}
	return hits
}

func cosineSim(a, b []float32) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return 0
	}
	var dot, normA, normB float64
	for i := range a {
		dot += float64(a[i]) * float64(b[i])
		normA += float64(a[i]) * float64(a[i])
		normB += float64(b[i]) * float64(b[i])
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}

// mergeRRFClaims fuses lexically-matched claims with embedding-similar candidates
// using Reciprocal Rank Fusion (k=60), returning up to limit deduplicated claims.
