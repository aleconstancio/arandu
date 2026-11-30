package memorypg

import (
	"database/sql"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/aleconstancio/probat"
	"github.com/aleconstancio/probat/memory"
)

func canonicalText(s string) string {
	return strings.Join(strings.Fields(strings.ToLower(s)), " ")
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
func mergeRRFClaims(lexical, semantic []memory.Claim, queryEmbedding []float32, limit int) []memory.Claim {
	const kRRF = 60.0
	type scored struct {
		claim memory.Claim
		score float64
	}
	byID := make(map[string]*scored, len(lexical)+len(semantic))
	for i := range lexical {
		c := lexical[i]
		byID[c.ID] = &scored{claim: c, score: 1.0 / (kRRF + float64(i))}
	}
	vecRanked := make([]memory.Claim, 0, len(semantic))
	for i := range semantic {
		if cosineSim(queryEmbedding, semantic[i].Embedding) > 0 {
			vecRanked = append(vecRanked, semantic[i])
		}
	}
	sort.Slice(vecRanked, func(i, j int) bool {
		return cosineSim(queryEmbedding, vecRanked[i].Embedding) > cosineSim(queryEmbedding, vecRanked[j].Embedding)
	})
	for i := range vecRanked {
		c := vecRanked[i]
		if existing, ok := byID[c.ID]; ok {
			existing.score += 1.0 / (kRRF + float64(i))
		} else {
			byID[c.ID] = &scored{claim: c, score: 1.0 / (kRRF + float64(i))}
		}
	}
	merged := make([]scored, 0, len(byID))
	for _, entry := range byID {
		merged = append(merged, *entry)
	}
	sort.Slice(merged, func(i, j int) bool { return merged[i].score > merged[j].score })
	if limit > 0 && len(merged) > limit {
		merged = merged[:limit]
	}
	out := make([]memory.Claim, len(merged))
	for i := range merged {
		out[i] = merged[i].claim
	}
	return out
}

func toPGTextArray(s []string) string {
	if len(s) == 0 {
		return "{}"
	}
	escaped := make([]string, len(s))
	for i, v := range s {
		v = strings.ReplaceAll(v, `\`, `\\`)
		v = strings.ReplaceAll(v, `"`, `\"`)
		escaped[i] = `"` + v + `"`
	}
	return "{" + strings.Join(escaped, ",") + "}"
}

func formatPGFloatArray(fs []float32) string {
	if len(fs) == 0 {
		return "{}"
	}
	var b strings.Builder
	b.WriteByte('{')
	for i, f := range fs {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(strconv.FormatFloat(float64(f), 'g', -1, 32))
	}
	b.WriteByte('}')
	return b.String()
}

func parsePGFloatArray(raw string) []float32 {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "{}" {
		return nil
	}
	raw = strings.TrimPrefix(raw, "{")
	raw = strings.TrimSuffix(raw, "}")
	parts := strings.Split(raw, ",")
	out := make([]float32, 0, len(parts))
	for _, p := range parts {
		if v, err := strconv.ParseFloat(strings.TrimSpace(p), 32); err == nil {
			out = append(out, float32(v))
		}
	}
	return out
}

func clampTrust(v int) probat.TrustLevel {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return probat.TrustLevel(v)
}

func clampUint16(v int) uint16 {
	if v < 0 {
		return 0
	}
	if v > 65535 {
		return 65535
	}
	return uint16(v)
}

func scanClaims(tenantID string, rows *sql.Rows) ([]memory.Claim, error) {
	var out []memory.Claim
	for rows.Next() {
		var (
			c          memory.Claim
			evHash     []byte
			trustVal   int
			precVal    int
			statusStr  string
			validUntil sql.NullTime
			embRaw     sql.NullString
		)
		c.Scope.TenantID = tenantID
		if err := rows.Scan(
			&c.ID, &c.Scope.SpaceID, &c.Scope.AgentID, &c.Proof.EvidenceID, &evHash,
			&c.Proof.ByteStart, &c.Proof.ByteEnd, &c.Proof.Quote,
			&c.SubjectCanonical, &c.Predicate, &c.ObjectCanonical, &c.NaturalText,
			&trustVal, &precVal, &statusStr,
			&c.ValidFrom, &validUntil, &c.IngestedAt,
			&c.SupersededByID, &c.ConflictGroupID, &c.CitedCount, &embRaw,
		); err != nil {
			return nil, fmt.Errorf("scan claim: %w", err)
		}
		if len(evHash) == 32 {
			copy(c.Proof.EvidenceHash[:], evHash)
		}
		c.Trust = clampTrust(trustVal)
		c.SourcePrecedence = clampUint16(precVal)
		c.Status = memory.ClaimStatus(statusStr)
		if validUntil.Valid {
			t := validUntil.Time
			c.ValidUntil = &t
		}
		if embRaw.Valid {
			c.Embedding = parsePGFloatArray(embRaw.String)
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows claims: %w", err)
	}
	return out, nil
}
