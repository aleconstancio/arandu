/*
 * Copyright (c) 2026 Arandu Engine
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package providers

import (
	"context"
	"testing"

	"github.com/aleconstancio/talos/v2/engine/memory"
)

func TestInMemoryProvider(t *testing.T) {
	ctx := context.Background()
	provider := NewInMemoryProvider()

	t.Run("Store and Count", func(t *testing.T) {
		count, _ := provider.Count(ctx)
		if count != 0 {
			t.Errorf("expected 0, got %d", count)
		}

		err := provider.Store(ctx, memory.MemoryUnit{
			ID:        "u1",
			Content:   "hello world",
			MainTopic: "greeting",
			Tier:      memory.TierWorking,
			Salience:  0.8,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		count, _ = provider.Count(ctx)
		if count != 1 {
			t.Errorf("expected 1, got %d", count)
		}
	})

	t.Run("Recall by content", func(t *testing.T) {
		_ = provider.Store(ctx, memory.MemoryUnit{
			ID:        "u2",
			Content:   "goodbye world",
			MainTopic: "farewell",
			Tier:      memory.TierWorking,
			Salience:  0.6,
		})

		results, err := provider.Recall(ctx, "hello", memory.RecallOptions{})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(results) != 1 {
			t.Errorf("expected 1 result, got %d", len(results))
		}
	})

	t.Run("Recall by topic", func(t *testing.T) {
		results, err := provider.Recall(ctx, "farewell", memory.RecallOptions{})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(results) != 1 {
			t.Errorf("expected 1 result, got %d", len(results))
		}
	})

	t.Run("Recall with MinSalience", func(t *testing.T) {
		results, err := provider.Recall(ctx, "world", memory.RecallOptions{MinSalience: 0.7})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(results) != 1 {
			t.Errorf("expected 1 result above salience threshold, got %d", len(results))
		}
	})

	t.Run("Recall with Limit", func(t *testing.T) {
		results, err := provider.Recall(ctx, "world", memory.RecallOptions{Limit: 1})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(results) != 1 {
			t.Errorf("expected 1 result with limit, got %d", len(results))
		}
	})

	t.Run("GetByTier", func(t *testing.T) {
		_ = provider.Store(ctx, memory.MemoryUnit{
			ID:        "u3",
			Content:   "semantic data",
			MainTopic: "knowledge",
			Tier:      memory.TierSemantic,
			Salience:  0.9,
		})

		results, err := provider.GetByTier(ctx, memory.TierSemantic, memory.RecallOptions{})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(results) != 1 {
			t.Errorf("expected 1 semantic unit, got %d", len(results))
		}
	})

	t.Run("Forget", func(t *testing.T) {
		forgotten, err := provider.Forget(ctx, 0.7)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if forgotten == 0 {
			t.Error("expected some units to be forgotten")
		}

		count, _ := provider.Count(ctx)
		if count < 1 {
			t.Errorf("expected at least 1 unit remaining, got %d", count)
		}
	})
}
