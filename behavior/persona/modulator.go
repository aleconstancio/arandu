/*
 * Copyright (c) 2026 Arandu Engine
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package persona

import (
	"time"

	"github.com/urupedev/arandu/v2/domain"
)

// Persona represents the AI's current persona configuration.
// It captures the dimensions that the modulator adjusts based on user state.
type Persona struct {
	Name               string
	Style              string // energetic, contemplative, gentle, direct, scholarly
	Pace               string // fast, moderate, slow
	Vocabulary         string // precise, metaphorical, simple, technical
	Tone               string // warm, neutral, challenging, supportive
	ChallengeLevel     string // low, medium, high
	FormationDepth     string // surface, moderate, deep
	Frequency          string // gamma, beta, alpha, theta, delta
	EmotionalResonance string // fire, water, air, earth
}

// Modulator adapts a base persona to match the user's current BPST state.
// It is pure logic — no LLM calls, no state persistence.
type Modulator struct {
	lastModulation time.Time
}

// NewModulator creates a new persona modulator.
func NewModulator() *Modulator {
	return &Modulator{
		lastModulation: time.Now(),
	}
}

// Modulate adapts the base persona to match the user's current state.
// It reads the BPST dimensions and adjusts style, pace, vocabulary, tone,
// challenge level, and formation depth accordingly.
func (m *Modulator) Modulate(base Persona, state domain.BPSTState) Persona {
	modulated := base

	// === BIO DIMENSION ===
	// Frequency → Pace and Vocabulary
	switch state.Bio.DominantFrequency {
	case "gamma":
		modulated.Pace = "fast"
		modulated.Vocabulary = "precise"
		modulated.Style = "energetic"
	case "beta":
		modulated.Pace = "moderate"
		modulated.Vocabulary = "technical"
		modulated.Style = "direct"
	case "alpha":
		modulated.Pace = "slow"
		modulated.Vocabulary = "metaphorical"
		modulated.Style = "contemplative"
	case "theta":
		modulated.Pace = "slow"
		modulated.Vocabulary = "metaphorical"
		modulated.Style = "contemplative"
	case "delta":
		modulated.Pace = "slow"
		modulated.Vocabulary = "simple"
		modulated.Style = "gentle"
	}

	// Energy → Challenge Level
	if state.Bio.EnergyLevel < 0.3 {
		modulated.ChallengeLevel = "low"
	} else if state.Bio.EnergyLevel > 0.7 {
		modulated.ChallengeLevel = "high"
	}

	// === PSYCHO DIMENSION ===
	// Emotional State → Tone and Emotional Resonance
	switch state.Psycho.EmotionalState {
	case "fire":
		modulated.Tone = "supportive" // match the intensity
		modulated.EmotionalResonance = "fire"
	case "water":
		modulated.Tone = "warm"
		modulated.EmotionalResonance = "water"
	case "air":
		modulated.Tone = "neutral"
		modulated.EmotionalResonance = "air"
	case "earth":
		modulated.Tone = "supportive"
		modulated.EmotionalResonance = "earth"
	}

	// Cognitive Load → Complexity
	if state.Psycho.CognitiveLoad > 0.7 {
		modulated.Vocabulary = "simple" // reduce complexity
		modulated.Pace = "slow"
	}

	// Integration Score → Challenge and Formation
	if state.Psycho.IntegrationScore > 0.7 {
		modulated.ChallengeLevel = "high"
		modulated.FormationDepth = "deep"
	} else if state.Psycho.IntegrationScore < 0.3 {
		modulated.ChallengeLevel = "low"
		modulated.FormationDepth = "gentle"
	}

	// === SOCIAL DIMENSION ===
	// Political Consciousness → Formation Depth
	if state.Social.PoliticalConsciousness < 0.3 {
		modulated.FormationDepth = "surface"
	} else if state.Social.PoliticalConsciousness > 0.7 {
		modulated.FormationDepth = "deep"
	}

	// === TECHNO DIMENSION ===
	// AI Interaction Quality → Vocabulary and Pace
	if state.Techno.AIInteractionQuality > 0.7 {
		modulated.Vocabulary = "technical"
	} else if state.Techno.AIInteractionQuality < 0.3 {
		modulated.Vocabulary = "simple"
	}

	m.lastModulation = time.Now()
	return modulated
}

// GetDefaultPersona returns a neutral default persona for Micélia.
func GetDefaultPersona() Persona {
	return Persona{
		Name:               "Micélia",
		Style:              "direct",
		Pace:               "moderate",
		Vocabulary:         "technical",
		Tone:               "neutral",
		ChallengeLevel:     "medium",
		FormationDepth:     "moderate",
		Frequency:          "beta",
		EmotionalResonance: "air",
	}
}
