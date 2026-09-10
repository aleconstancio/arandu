/*
 * Copyright (c) 2026 Arandu Engine
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package memory

import (
	"math"
	"time"
)

var _ DecayStrategy = (*ExponentialDecay)(nil)

// ExponentialDecay implements DecayStrategy with exponential decay.
type ExponentialDecay struct {
	Lambda         float64
	Sigma          float64
	Mu             float64
	ColdThreshold  float64
	HardDeleteDays int
}

// DefaultExponentialDecay returns an ExponentialDecay with standard parameters.
func DefaultExponentialDecay() *ExponentialDecay {
	return &ExponentialDecay{
		Lambda:         0.02,
		Sigma:          0.6,
		Mu:             0.04,
		ColdThreshold:  0.20,
		HardDeleteDays: 180,
	}
}

// Score computes the decay score for a memory unit.
// Formula: salience * exp(-lambda * ageDays) + sigma * log(1 + accessCount) * exp(-mu * daysSinceAccess)
func (d *ExponentialDecay) Score(unit MemoryUnit, now time.Time) float64 {
	ageDays := now.Sub(unit.CreatedAt).Hours() / 24
	daysSinceAccess := now.Sub(unit.AccessedAt).Hours() / 24

	ageTerm := unit.Salience * math.Exp(-d.Lambda*ageDays)
	accessTerm := d.Sigma * math.Log(1+float64(unit.AccessCount)) * math.Exp(-d.Mu*daysSinceAccess)

	return ageTerm + accessTerm
}

// ShouldEvict returns true if the memory unit should be evicted.
func (d *ExponentialDecay) ShouldEvict(unit MemoryUnit, now time.Time) bool {
	score := d.Score(unit, now)
	if score < d.ColdThreshold {
		return true
	}
	daysSinceCreation := now.Sub(unit.CreatedAt).Hours() / 24
	if daysSinceCreation > float64(d.HardDeleteDays) && unit.AccessCount == 0 {
		return true
	}
	return false
}
