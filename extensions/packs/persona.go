package pack

import (
	"fmt"
	"os"
	"time"

	"github.com/aleconstancio/arandu/v2/behavior/persona"
	"github.com/aleconstancio/arandu/v2/domain"
	"gopkg.in/yaml.v3"
)

// PackPersonaRepository implements persona.PersonaRepository using a loaded Pack.
// It provides an in-memory, database-free persona store backed by pack files.
type PackPersonaRepository struct {
	pack *Pack
}

// NewPersonaRepository creates a repository that serves persona data from a pack.
func NewPersonaRepository(p *Pack) *PackPersonaRepository {
	return &PackPersonaRepository{pack: p}
}

func (r *PackPersonaRepository) GetCoreIdentityProfile(id string) (domain.CoreIdentityProfile, error) {
	for _, p := range r.pack.Personas {
		if p.CoreIdentityProfile.ID == id {
			return p.CoreIdentityProfile, nil
		}
	}
	return domain.CoreIdentityProfile{}, fmt.Errorf("persona not found: %s", id)
}

func (r *PackPersonaRepository) GetPersonaOverlay(id string) (domain.PersonaOverlay, error) {
	for _, p := range r.pack.Personas {
		for _, o := range p.Overlays {
			if o.ID == id {
				return o, nil
			}
		}
	}
	return domain.PersonaOverlay{}, fmt.Errorf("overlay not found: %s", id)
}

func (r *PackPersonaRepository) GetPersonaPolicy(_ string) (persona.PersonaPolicy, error) {
	if len(r.pack.Personas) == 0 {
		return persona.PersonaPolicy{}, fmt.Errorf("no personas in pack")
	}
	defaultPersona := r.pack.Personas[0]
	policy := persona.PersonaPolicy{
		DefaultIdentityID: defaultPersona.CoreIdentityProfile.ID,
	}
	if len(defaultPersona.Overlays) > 0 {
		policy.DefaultPersonaID = defaultPersona.Overlays[0].ID
	}
	return policy, nil
}

func (r *PackPersonaRepository) ListPersonaOverlays(identityID string) ([]domain.PersonaOverlay, error) {
	for _, p := range r.pack.Personas {
		if p.CoreIdentityProfile.ID == identityID {
			return p.Overlays, nil
		}
	}
	return nil, nil
}

func (r *PackPersonaRepository) ListAdaptivePersonaMemories(_ string) ([]persona.AdaptivePersonaMemory, error) {
	return nil, nil
}

type personaYAML struct {
	ID             string         `yaml:"id"`
	Name           string         `yaml:"name"`
	DisplayName    string         `yaml:"display_name"`
	AvatarURL      string         `yaml:"avatar_url"`
	Description    string         `yaml:"description"`
	IdentityPrompt string         `yaml:"identity_prompt"`
	CoreValues     []string       `yaml:"core_values"`
	Overlays       []overlayYAML  `yaml:"overlays"`
}

type overlayYAML struct {
	ID             string             `yaml:"id"`
	Name           string             `yaml:"name"`
	Description    string             `yaml:"description"`
	StylePrompt    string             `yaml:"style_prompt"`
	Traits         map[string]float64 `yaml:"traits"`
	AllowedIntents []string           `yaml:"allowed_intents"`
	SortOrder      int                `yaml:"sort_order"`
}

func loadPersona(path string) (Persona, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Persona{}, fmt.Errorf("read: %w", err)
	}
	var raw personaYAML
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return Persona{}, fmt.Errorf("parse: %w", err)
	}
	if raw.ID == "" {
		return Persona{}, fmt.Errorf("persona id is required")
	}
	now := time.Now().UTC()
	p := Persona{
		CoreIdentityProfile: domain.CoreIdentityProfile{
			ID:             raw.ID,
			Name:           raw.Name,
			DisplayName:    raw.DisplayName,
			AvatarURL:      raw.AvatarURL,
			Description:    raw.Description,
			IdentityPrompt: raw.IdentityPrompt,
			CoreValues:     raw.CoreValues,
			IsEnabled:      true,
			IsDefault:      false,
			CreatedAt:      now,
			UpdatedAt:      now,
		},
	}
	for i, o := range raw.Overlays {
		p.Overlays = append(p.Overlays, domain.PersonaOverlay{
			ID:             o.ID,
			IdentityID:     raw.ID,
			Name:           o.Name,
			Description:    o.Description,
			StylePrompt:    o.StylePrompt,
			Traits:         o.Traits,
			AllowedIntents: o.AllowedIntents,
			IsEnabled:      true,
			SortOrder:      o.SortOrder,
			CreatedAt:      now,
			UpdatedAt:      now,
		})
		if o.SortOrder == 0 {
			p.Overlays[i].SortOrder = i
		}
	}
	return p, nil
}
