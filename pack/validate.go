package pack

import "fmt"

// Validate checks that the loaded Pack is internally consistent.
func (p *Pack) Validate() error {
	seenPrompt := make(map[string]bool)
	for _, pr := range p.Prompts {
		if seenPrompt[pr.Name] {
			return fmt.Errorf("Pack.Validate: duplicate prompt name %q", pr.Name)
		}
		seenPrompt[pr.Name] = true
	}
	seenEval := make(map[string]bool)
	for _, ev := range p.Evals {
		if seenEval[ev.Name] {
			return fmt.Errorf("Pack.Validate: duplicate eval name %q", ev.Name)
		}
		seenEval[ev.Name] = true
	}
	return nil
}
