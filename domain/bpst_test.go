package domain_test

import (
	"testing"

	"github.com/urupedev/arandu/v2/domain"
)

func TestBPSTState_InitialAndMutators(t *testing.T) {
	state := domain.InitialBPSTState()

	if state.Bio.DominantFrequency != "beta" {
		t.Errorf("expected initial frequency beta, got %s", state.Bio.DominantFrequency)
	}

	state = state.UpdateEnergy(1.5) // should clamp to 1.0
	if state.Bio.EnergyLevel != 1.0 {
		t.Errorf("expected energy level clamped to 1.0, got %f", state.Bio.EnergyLevel)
	}

	state = state.UpdateEmotionalState("fire")
	if state.Psycho.EmotionalState != "fire" {
		t.Errorf("expected emotional state fire, got %s", state.Psycho.EmotionalState)
	}

	state = state.UpdatePoliticalConsciousness(-0.2) // should clamp to 0.0
	if state.Social.PoliticalConsciousness != 0.0 {
		t.Errorf("expected political consciousness clamped to 0.0, got %f", state.Social.PoliticalConsciousness)
	}

	state = state.UpdateToolProficiency("go", 0.9)
	if state.Techno.ToolProficiency["go"] != 0.9 {
		t.Errorf("expected tool proficiency for go = 0.9, got %f", state.Techno.ToolProficiency["go"])
	}
}
