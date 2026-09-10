/*
 * Copyright (c) 2026 Arandu Engine
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package memory

import "testing"

func TestRetrievalScorer(t *testing.T) {
	scorer := &RetrievalScorer{}

	t.Run("keyword hits boost score", func(t *testing.T) {
		capsule := MemoryUnit{
			Kind:      KindEpisodeSnapshot,
			Content:   "the quick brown fox jumps over the lazy dog",
			MainTopic: "animals",
		}
		keywords := []string{"quick", "brown", "fox"}
		score := scorer.Score(capsule, keywords, 0, 5)
		if score < 9.0 {
			t.Errorf("expected score >= 9.0 for 3 keyword hits, got %f", score)
		}
	})

	t.Run("open loop boost", func(t *testing.T) {
		withLoops := MemoryUnit{
			Kind:      KindEpisodeSnapshot,
			Content:   "test content here",
			OpenLoops: []OpenLoop{{Label: "loop1"}},
		}
		withoutLoops := MemoryUnit{
			Kind:    KindEpisodeSnapshot,
			Content: "test content here",
		}
		keywords := []string{"test"}
		s1 := scorer.Score(withLoops, keywords, 0, 5)
		s2 := scorer.Score(withoutLoops, keywords, 0, 5)
		if s1-s2 < 1.4 {
			t.Errorf("expected open loop boost ~1.5, got difference %f", s1-s2)
		}
	})

	t.Run("recency boost", func(t *testing.T) {
		capsule := MemoryUnit{
			Kind:    KindEpisodeSnapshot,
			Content: "test content",
		}
		keywords := []string{"test"}
		sEarly := scorer.Score(capsule, keywords, 0, 5)
		sLate := scorer.Score(capsule, keywords, 4, 5)
		if sLate <= sEarly {
			t.Errorf("expected later index to have higher recency boost")
		}
	})

	t.Run("summary boost", func(t *testing.T) {
		summary := MemoryUnit{
			Kind:    KindTopicSummary,
			Content: "test content",
		}
		regular := MemoryUnit{
			Kind:    KindEpisodeSnapshot,
			Content: "test content",
		}
		keywords := []string{"test"}
		sSummary := scorer.Score(summary, keywords, 2, 5)
		sRegular := scorer.Score(regular, keywords, 2, 5)
		if sSummary <= sRegular {
			t.Errorf("expected summary to score higher than regular, got summary=%f regular=%f", sSummary, sRegular)
		}
	})

	t.Run("category summary extra boost", func(t *testing.T) {
		catSummary := MemoryUnit{
			Kind:    KindCategorySummary,
			Content: "test content",
		}
		topicSummary := MemoryUnit{
			Kind:    KindTopicSummary,
			Content: "test content",
		}
		keywords := []string{"test"}
		sCat := scorer.Score(catSummary, keywords, 2, 5)
		sTopic := scorer.Score(topicSummary, keywords, 2, 5)
		if sCat-sTopic < 0.24 {
			t.Errorf("expected category summary extra boost ~0.25, got difference %f", sCat-sTopic)
		}
	})

	t.Run("capture_slice very low base", func(t *testing.T) {
		capture := MemoryUnit{
			Kind:    KindCaptureSlice,
			Content: "test content",
		}
		keywords := []string{"test"}
		score := scorer.Score(capture, keywords, 0, 5)
		if score > 2.0 {
			t.Errorf("expected capture_slice to have very low score, got %f", score)
		}
	})
}
