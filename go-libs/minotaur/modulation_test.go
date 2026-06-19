package minotaur

import (
	"strings"
	"testing"
)

func TestGetStateModulationConflict(t *testing.T) {
	mod := GetStateModulation("conflict", 0)
	if mod == "" {
		t.Fatal("expected non-empty modulation for conflict")
	}
	if !strings.Contains(mod, "MODERADOR") && !strings.Contains(mod, "moderador") {
		t.Error("expected conflict modulation to mention moderation")
	}
}

func TestGetStateModulationPhilosophy(t *testing.T) {
	mod := GetStateModulation("philosophy", 0)
	if mod == "" {
		t.Fatal("expected non-empty modulation for philosophy")
	}
	if !strings.Contains(mod, "dialetico") {
		t.Error("expected philosophy modulation to mention dialectic")
	}
}

func TestGetStateModulationQuestion(t *testing.T) {
	mod := GetStateModulation("question", 0)
	if mod == "" {
		t.Fatal("expected non-empty modulation for question")
	}
	if !strings.Contains(mod, "pedagogico") {
		t.Error("expected question modulation to mention pedagogical")
	}
}

func TestGetStateModulationCoordination(t *testing.T) {
	mod := GetStateModulation("coordination", 0)
	if mod == "" {
		t.Fatal("expected non-empty modulation for coordination")
	}
	if !strings.Contains(mod, "facilitador") {
		t.Error("expected coordination modulation to mention facilitator")
	}
}

func TestGetStateModulationCasual(t *testing.T) {
	mod := GetStateModulation("casual", 0)
	if mod == "" {
		t.Fatal("expected non-empty modulation for casual")
	}
	if !strings.Contains(mod, "social") {
		t.Error("expected casual modulation to mention social")
	}
}

func TestGetStateModulationDefault(t *testing.T) {
	mod := GetStateModulation("unknown-kind", 0)
	if mod == "" {
		t.Fatal("expected non-empty modulation for unknown kind")
	}
	if !strings.Contains(mod, "equilibrio") {
		t.Error("expected default modulation to mention equilibrio")
	}
}

func TestGetStateModulationCaseInsensitive(t *testing.T) {
	modLower := GetStateModulation("conflict", 0)
	modUpper := GetStateModulation("CONFLICT", 0)
	modMixed := GetStateModulation("Conflict", 0)
	if modLower != modUpper || modUpper != modMixed {
		t.Error("modulation should be case-insensitive")
	}
}

func TestGetStateModulationTrimmed(t *testing.T) {
	mod := GetStateModulation("  conflict  ", 0)
	if mod == "" {
		t.Fatal("expected non-empty modulation for trimmed kind")
	}
}

func TestGetStateModulationEmpty(t *testing.T) {
	mod := GetStateModulation("", 0)
	if mod == "" {
		t.Fatal("expected non-empty modulation for empty kind (should default)")
	}
}

func TestGetStateModulationHighPressure(t *testing.T) {
	mod := GetStateModulation("casual", 7.0)
	if !strings.Contains(mod, "SINAL DE PRESSAO") && !strings.Contains(mod, "PRESSAO") {
		t.Error("expected pressure signal in modulation when pressure > 6")
	}
}

func TestGetStateModulationLowPressure(t *testing.T) {
	mod := GetStateModulation("casual", 3.0)
	if strings.Contains(mod, "PRESSAO") {
		t.Error("expected no pressure signal when pressure <= 6")
	}
}

func TestGetStateModulationHighPressureBoundary(t *testing.T) {
	mod := GetStateModulation("casual", 6.0)
	if strings.Contains(mod, "PRESSAO") {
		t.Error("expected no pressure signal at exactly 6.0 (not >)")
	}
}

func TestGetStateModulationPressureWithConflict(t *testing.T) {
	mod := GetStateModulation("conflict", 8.5)
	if !strings.Contains(mod, "PRESSAO") {
		t.Error("expected pressure signal in conflict mode with high pressure")
	}
}

func TestGetIntentDirective(t *testing.T) {
	tests := []struct {
		intent string
		want   string
	}{
		{"moderate", "firmeza"},
		{"deescalate", "temperatura"},
		{"clarify", "ambiguidade"},
		{"synthesize", "Sintetize"},
		{"unknown", "Responda"},
		{"", "Responda"},
	}
	for _, tt := range tests {
		t.Run(tt.intent, func(t *testing.T) {
			got := GetIntentDirective(tt.intent)
			if got == "" {
				t.Fatalf("expected non-empty directive for intent %q", tt.intent)
			}
			if !strings.Contains(got, tt.want) {
				t.Errorf("GetIntentDirective(%q) = %q, want containing %q", tt.intent, got, tt.want)
			}
		})
	}
}

func TestGetIntentDirectiveCaseInsensitive(t *testing.T) {
	lower := GetIntentDirective("moderate")
	upper := GetIntentDirective("MODERATE")
	mixed := GetIntentDirective("Moderate")
	if lower != upper || upper != mixed {
		t.Error("intent directive should be case-insensitive")
	}
}

func TestGetBaseConstraints(t *testing.T) {
	constraints := GetBaseConstraints()
	if len(constraints) == 0 {
		t.Fatal("expected non-empty constraints")
	}
	// Verify all constraints are non-empty strings
	for i, c := range constraints {
		if c == "" {
			t.Errorf("constraint[%d] is empty", i)
		}
	}
}

func TestGetBaseConstraintsContent(t *testing.T) {
	constraints := GetBaseConstraints()
	expectedTopics := []string{"Discord", "humana", "memoria"}
	for _, topic := range expectedTopics {
		found := false
		for _, c := range constraints {
			if strings.Contains(c, topic) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("expected constraint containing %q", topic)
		}
	}
}


