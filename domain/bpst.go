package domain

import "time"

// BPSTState represents the complete biopsychosocial-technological state.
// It tracks user state across four dimensions: Biological, Psychological,
// Social, and Technological. Used when creating memories (tagging with BPST
// context) and when modulating persona (adapting to user state).
type BPSTState struct {
	Bio       BioState    `json:"bio"`
	Psycho    PsychoState `json:"psycho"`
	Social    SocialState `json:"social"`
	Techno    TechnoState `json:"techno"`
	Timestamp time.Time   `json:"timestamp"`
}

// BioState represents biological/dimensional state.
type BioState struct {
	// DominantFrequency is the current brain wave state.
	// gamma (30-100 Hz): higher consciousness, focus, creativity
	// beta (12-30 Hz): normal waking, active thinking
	// alpha (8-12 Hz): relaxed, meditative
	// theta (4-8 Hz): deep meditation, trance
	// delta (0.5-4 Hz): deep sleep, unconscious
	DominantFrequency string `json:"dominant_frequency"`

	// EnergyLevel is physical energy (0-1).
	EnergyLevel float64 `json:"energy_level"`

	// SleepQuality is recent sleep quality (0-1).
	SleepQuality float64 `json:"sleep_quality"`

	// PhysicalActivity is recent physical activity level (0-1).
	PhysicalActivity float64 `json:"physical_activity"`
}

// PsychoState represents psychological state.
type PsychoState struct {
	// EmotionalState maps to elemental correspondence:
	// "fire" = passionate, driven, transformative
	// "water" = flowing, adaptive, emotional
	// "air" = clear, communicative, intellectual
	// "earth" = grounded, stable, practical
	EmotionalState string `json:"emotional_state"`

	// CognitiveLoad is current mental workload (0-1).
	CognitiveLoad float64 `json:"cognitive_load"`

	// ShadowWorkDepth is progress in shadow work / Nigredo (0-1).
	ShadowWorkDepth float64 `json:"shadow_work_depth"`

	// IntegrationScore is personality integration / Rubedo progress (0-1).
	IntegrationScore float64 `json:"integration_score"`
}

// SocialState represents social/political context.
type SocialState struct {
	// CommunityEngagement is involvement in community (0-1).
	CommunityEngagement float64 `json:"community_engagement"`

	// PoliticalConsciousness is awareness of class position and power structures (0-1).
	PoliticalConsciousness float64 `json:"political_consciousness"`

	// ClassPosition describes structural position in society.
	// Options: "working", "middle", "upper", "precarious", "cooperative"
	ClassPosition string `json:"class_position"`

	// NetworkDensity is social graph connectivity (0-1).
	NetworkDensity float64 `json:"network_density"`
}

// TechnoState represents technological context.
type TechnoState struct {
	// ToolProficiency maps tool names to skill levels (0-1).
	ToolProficiency map[string]float64 `json:"tool_proficiency"`

	// DigitalHygiene is screen time management, notification load (0-1, higher = better).
	DigitalHygiene float64 `json:"digital_hygiene"`

	// AIInteractionQuality is prompt engineering skill level (0-1).
	AIInteractionQuality float64 `json:"ai_interaction_quality"`
}

// InitialBPSTState creates a default state for a new user.
func InitialBPSTState() BPSTState {
	return BPSTState{
		Bio: BioState{
			DominantFrequency: "beta",
			EnergyLevel:       0.5,
			SleepQuality:      0.5,
			PhysicalActivity:  0.5,
		},
		Psycho: PsychoState{
			EmotionalState:   "earth",
			CognitiveLoad:    0.5,
			ShadowWorkDepth:  0.0,
			IntegrationScore: 0.0,
		},
		Social: SocialState{
			CommunityEngagement:    0.0,
			PoliticalConsciousness: 0.0,
			ClassPosition:          "working",
			NetworkDensity:         0.0,
		},
		Techno: TechnoState{
			ToolProficiency:      make(map[string]float64),
			DigitalHygiene:       0.5,
			AIInteractionQuality: 0.0,
		},
		Timestamp: time.Now(),
	}
}

// UpdateEnergy updates the biological energy level.
func (s BPSTState) UpdateEnergy(level float64) BPSTState {
	s.Bio.EnergyLevel = clamp(level)
	s.Timestamp = time.Now()
	return s
}

// UpdateEmotionalState updates the psychological emotional state.
func (s BPSTState) UpdateEmotionalState(state string) BPSTState {
	s.Psycho.EmotionalState = state
	s.Timestamp = time.Now()
	return s
}

// UpdatePoliticalConsciousness updates social awareness.
func (s BPSTState) UpdatePoliticalConsciousness(level float64) BPSTState {
	s.Social.PoliticalConsciousness = clamp(level)
	s.Timestamp = time.Now()
	return s
}

// UpdateToolProficiency updates skill level for a specific tool.
func (s BPSTState) UpdateToolProficiency(tool string, level float64) BPSTState {
	if s.Techno.ToolProficiency == nil {
		s.Techno.ToolProficiency = make(map[string]float64)
	}
	s.Techno.ToolProficiency[tool] = clamp(level)
	s.Timestamp = time.Now()
	return s
}

// clamp ensures a value is between 0 and 1.
func clamp(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
