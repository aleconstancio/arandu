/*
 * Copyright (c) 2026 Arandu Engine
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package memory

import (
	"testing"
	"time"
)

func TestExponentialDecay(t *testing.T) {
	decay := DefaultExponentialDecay()

	t.Run("score calculation", func(t *testing.T) {
		now := time.Now()
		unit := MemoryUnit{
			Salience:    1.0,
			CreatedAt:   now.Add(-24 * time.Hour),
			AccessedAt:  now.Add(-12 * time.Hour),
			AccessCount: 3,
		}
		score := decay.Score(unit, now)
		if score <= 0 {
			t.Errorf("expected positive score, got %f", score)
		}
		if score > 2.0 {
			t.Errorf("expected score < 2.0, got %f", score)
		}
	})

	t.Run("fresh unit scores higher", func(t *testing.T) {
		now := time.Now()
		fresh := MemoryUnit{
			Salience:    1.0,
			CreatedAt:   now,
			AccessedAt:  now,
			AccessCount: 1,
		}
		old := MemoryUnit{
			Salience:    1.0,
			CreatedAt:   now.Add(-30 * 24 * time.Hour),
			AccessedAt:  now.Add(-30 * 24 * time.Hour),
			AccessCount: 1,
		}
		sFresh := decay.Score(fresh, now)
		sOld := decay.Score(old, now)
		if sFresh <= sOld {
			t.Errorf("expected fresh unit to score higher: fresh=%f old=%f", sFresh, sOld)
		}
	})

	t.Run("accessed unit scores higher", func(t *testing.T) {
		now := time.Now()
		base := now.Add(-30 * 24 * time.Hour)
		recentlyAccessed := MemoryUnit{
			Salience:    1.0,
			CreatedAt:   base,
			AccessedAt:  now,
			AccessCount: 5,
		}
		neverAccessed := MemoryUnit{
			Salience:    1.0,
			CreatedAt:   base,
			AccessedAt:  base,
			AccessCount: 0,
		}
		sAccessed := decay.Score(recentlyAccessed, now)
		sNever := decay.Score(neverAccessed, now)
		if sAccessed <= sNever {
			t.Errorf("expected recently accessed to score higher: accessed=%f never=%f", sAccessed, sNever)
		}
	})

	t.Run("eviction low score", func(t *testing.T) {
		now := time.Now()
		unit := MemoryUnit{
			Salience:    0.1,
			CreatedAt:   now.Add(-365 * 24 * time.Hour),
			AccessedAt:  now.Add(-365 * 24 * time.Hour),
			AccessCount: 0,
		}
		if !decay.ShouldEvict(unit, now) {
			t.Error("expected eviction for low-score unit")
		}
	})

	t.Run("eviction hard delete", func(t *testing.T) {
		now := time.Now()
		unit := MemoryUnit{
			Salience:    1.0,
			CreatedAt:   now.Add(-200 * 24 * time.Hour),
			AccessedAt:  now.Add(-200 * 24 * time.Hour),
			AccessCount: 0,
		}
		if !decay.ShouldEvict(unit, now) {
			t.Error("expected eviction for unit past hard delete days with no access")
		}
	})

	t.Run("no eviction for accessed unit past hard delete", func(t *testing.T) {
		now := time.Now()
		unit := MemoryUnit{
			Salience:    1.0,
			CreatedAt:   now.Add(-200 * 24 * time.Hour),
			AccessedAt:  now.Add(-10 * 24 * time.Hour),
			AccessCount: 5,
		}
		if decay.ShouldEvict(unit, now) {
			t.Error("expected no eviction for accessed unit with sufficient salience")
		}
	})
}
