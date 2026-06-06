/*
 * Copyright (c) 2026 Maze Project
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package providers

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/aleconstancio/thoth/go-libs/memory"
)

// InMemoryProvider implements MemoryProvider with in-memory storage.
type InMemoryProvider struct {
	mu    sync.RWMutex
	units []memory.MemoryUnit
}

// NewInMemoryProvider creates a new InMemoryProvider.
func NewInMemoryProvider() *InMemoryProvider {
	return &InMemoryProvider{}
}

// Store appends a memory unit to storage.
func (p *InMemoryProvider) Store(_ context.Context, unit memory.MemoryUnit) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.units = append(p.units, unit)
	return nil
}

// Recall does simple string matching on Content and MainTopic.
func (p *InMemoryProvider) Recall(_ context.Context, query string, opts memory.RecallOptions) ([]memory.MemoryUnit, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	var result []memory.MemoryUnit
	lower := strings.ToLower(query)

	for _, u := range p.units {
		if !strings.Contains(strings.ToLower(u.Content), lower) &&
			!strings.Contains(strings.ToLower(u.MainTopic), lower) {
			continue
		}
		if opts.MinSalience > 0 && u.Salience < opts.MinSalience {
			continue
		}
		if len(opts.Tiers) > 0 {
			matched := false
			for _, t := range opts.Tiers {
				if u.Tier == t {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}
		result = append(result, u)
	}

	if opts.Limit > 0 && len(result) > opts.Limit {
		result = result[:opts.Limit]
	}
	return result, nil
}

// GetByTier filters memory units by tier.
func (p *InMemoryProvider) GetByTier(_ context.Context, tier memory.MemoryTier, opts memory.RecallOptions) ([]memory.MemoryUnit, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	var result []memory.MemoryUnit
	for _, u := range p.units {
		if u.Tier != tier {
			continue
		}
		if opts.MinSalience > 0 && u.Salience < opts.MinSalience {
			continue
		}
		result = append(result, u)
	}
	if opts.Limit > 0 && len(result) > opts.Limit {
		result = result[:opts.Limit]
	}
	return result, nil
}

// Forget removes memory units below the given salience threshold.
func (p *InMemoryProvider) Forget(_ context.Context, threshold float64) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	before := len(p.units)
	var kept []memory.MemoryUnit
	for _, u := range p.units {
		if u.Salience >= threshold {
			kept = append(kept, u)
		}
	}
	p.units = kept
	return before - len(kept), nil
}

// Count returns the number of stored memory units.
func (p *InMemoryProvider) Count(_ context.Context) (int64, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return int64(len(p.units)), nil
}

// DeleteByID removes a single memory unit by its ID.
func (p *InMemoryProvider) DeleteByID(_ context.Context, id string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	for i, u := range p.units {
		if u.ID == id {
			p.units = append(p.units[:i], p.units[i+1:]...)
			return nil
		}
	}
	return nil
}

// Ensure InMemoryProvider implements MemoryProvider.
var _ memory.MemoryProvider = (*InMemoryProvider)(nil)

// helper to suppress unused import
var _ = time.Now
