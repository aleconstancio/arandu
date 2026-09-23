package persona_test

import (
	"testing"

	"github.com/urupedev/arandu/v2/behavior/persona"
	"github.com/urupedev/arandu/v2/domain"
)

func TestModulator_Modulate(t *testing.T) {
	modulator := persona.NewModulator()
	base := persona.GetDefaultPersona()

	stateHighEnergyGamma := domain.BPSTState{
		Bio: domain.BioState{
			DominantFrequency: "gamma",
			EnergyLevel:       0.9,
		},
		Psycho: domain.PsychoState{
			EmotionalState:   "fire",
			IntegrationScore: 0.8,
		},
		Social: domain.SocialState{
			PoliticalConsciousness: 0.8,
		},
		Techno: domain.TechnoState{
			AIInteractionQuality: 0.8,
		},
	}

	modulated := modulator.Modulate(base, stateHighEnergyGamma)

	if modulated.Pace != "fast" {
		t.Errorf("expected pace fast for gamma frequency, got %s", modulated.Pace)
	}
	if modulated.Style != "energetic" {
		t.Errorf("expected style energetic for gamma frequency, got %s", modulated.Style)
	}
	if modulated.ChallengeLevel != "high" {
		t.Errorf("expected challenge level high for energy > 0.7, got %s", modulated.ChallengeLevel)
	}
	if modulated.EmotionalResonance != "fire" {
		t.Errorf("expected emotional resonance fire, got %s", modulated.EmotionalResonance)
	}
	if modulated.FormationDepth != "deep" {
		t.Errorf("expected formation depth deep, got %s", modulated.FormationDepth)
	}

	stateLowEnergyDelta := domain.BPSTState{
		Bio: domain.BioState{
			DominantFrequency: "delta",
			EnergyLevel:       0.2,
		},
		Psycho: domain.PsychoState{
			CognitiveLoad: 0.9,
		},
	}

	modulatedLow := modulator.Modulate(base, stateLowEnergyDelta)
	if modulatedLow.Pace != "slow" {
		t.Errorf("expected pace slow for delta frequency / high cognitive load, got %s", modulatedLow.Pace)
	}
	if modulatedLow.Vocabulary != "simple" {
		t.Errorf("expected vocabulary simple for high cognitive load, got %s", modulatedLow.Vocabulary)
	}
	if modulatedLow.ChallengeLevel != "low" {
		t.Errorf("expected challenge level low for low energy, got %s", modulatedLow.ChallengeLevel)
	}
}
