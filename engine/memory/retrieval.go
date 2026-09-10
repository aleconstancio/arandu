/*
 * Copyright (c) 2026 Arandu Engine
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package memory

import "strings"

// RetrievalScorer scores memory units for retrieval relevance.
type RetrievalScorer struct{}

// Score computes a retrieval score for a capsule.
// keywordHits*3 + openLoopBoost(1.5 if has open loops) + recencyBoost.
// Summary capsules get keywordHits*4 + recencyBoost + 0.5 (+ 0.25 for category summaries).
// capture_slice kind gets a very low base score.
func (s *RetrievalScorer) Score(capsule MemoryUnit, keywords []string, index int, total int) float64 {
	keywordHits := countKeywordHits(capsule, keywords)
	recencyBoost := float64(index+1) / float64(total+1)

	if capsule.Kind == KindCaptureSlice {
		return float64(keywordHits) + recencyBoost*0.1
	}

	switch capsule.Kind {
	case KindTopicSummary, KindDailySummary:
		return float64(keywordHits)*4 + recencyBoost + 0.5
	case KindCategorySummary:
		return float64(keywordHits)*4 + recencyBoost + 0.75
	default:
		openLoopBoost := 0.0
		if len(capsule.OpenLoops) > 0 {
			openLoopBoost = 1.5
		}
		return float64(keywordHits)*3 + openLoopBoost + recencyBoost
	}
}

func countKeywordHits(capsule MemoryUnit, keywords []string) int {
	if len(keywords) == 0 {
		return 0
	}
	hits := 0
	content := strings.ToLower(capsule.Content)
	topic := strings.ToLower(capsule.MainTopic)

	for _, kw := range keywords {
		lower := strings.ToLower(kw)
		if strings.Contains(content, lower) || strings.Contains(topic, lower) {
			hits++
		}
	}
	return hits
}
