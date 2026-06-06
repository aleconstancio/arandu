package pack

import (
	"fmt"
	"os"
	"time"

	"github.com/aleconstancio/thoth/go-libs/persona"
	"gopkg.in/yaml.v3"
)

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
		CoreIdentityProfile: persona.CoreIdentityProfile{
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
		p.Overlays = append(p.Overlays, persona.PersonaOverlay{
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
