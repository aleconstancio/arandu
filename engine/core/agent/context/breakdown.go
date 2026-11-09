package context

import "fmt"

// Kind names one context layer in the accounting breakdown.
type Kind string

const (
	// KindMessages covers the conversation messages sent to the model.
	KindMessages Kind = "messages"
	// KindToolOutput covers tool results included in the context.
	KindToolOutput Kind = "tool_output"
	// KindSchemas covers tool, output and structured-response schemas.
	KindSchemas Kind = "schemas"
	// KindSkills covers skill instructions and resources.
	KindSkills Kind = "skills"
	// KindRetrieved covers retrieved memory, documents and search results.
	KindRetrieved Kind = "retrieved"
)

// Valid reports whether k is a defined context kind.
func (k Kind) Valid() bool {
	switch k {
	case KindMessages, KindToolOutput, KindSchemas, KindSkills, KindRetrieved:
		return true
	default:
		return false
	}
}

// Breakdown is the token accounting of the assembled context by layer. The
// zero value is empty and valid.
type Breakdown struct {
	Messages   int `json:"messages"`
	ToolOutput int `json:"tool_output"`
	Schemas    int `json:"schemas"`
	Skills     int `json:"skills"`
	Retrieved  int `json:"retrieved"`
}

// Total returns the sum of all layers.
func (b Breakdown) Total() int {
	return b.Messages + b.ToolOutput + b.Schemas + b.Skills + b.Retrieved
}

// Add returns the element-wise sum of two breakdowns.
func (b Breakdown) Add(other Breakdown) Breakdown {
	return Breakdown{
		Messages:   b.Messages + other.Messages,
		ToolOutput: b.ToolOutput + other.ToolOutput,
		Schemas:    b.Schemas + other.Schemas,
		Skills:     b.Skills + other.Skills,
		Retrieved:  b.Retrieved + other.Retrieved,
	}
}

// AddKind adds tokens to the layer named by kind.
func (b *Breakdown) AddKind(kind Kind, tokens int) error {
	if tokens < 0 {
		return fmt.Errorf("%w: negative tokens for %q", ErrInvalidSegment, kind)
	}
	switch kind {
	case KindMessages:
		b.Messages += tokens
	case KindToolOutput:
		b.ToolOutput += tokens
	case KindSchemas:
		b.Schemas += tokens
	case KindSkills:
		b.Skills += tokens
	case KindRetrieved:
		b.Retrieved += tokens
	default:
		return fmt.Errorf("%w: unknown context kind %q", ErrInvalidSegment, kind)
	}
	return nil
}

// Segment is one piece of context assembled for a prompt. Tokens is the
// caller's tokenizer estimate; the package never tokenizes content itself.
type Segment struct {
	Kind    Kind   `json:"kind"`
	ID      string `json:"id,omitempty"`
	Content string `json:"content"`
	Tokens  int    `json:"tokens"`
}

// BreakdownOf sums segments by layer. It rejects unknown kinds and negative
// token counts so accounting errors surface before a budget decision.
func BreakdownOf(segments []Segment) (Breakdown, error) {
	var b Breakdown
	for _, segment := range segments {
		if !segment.Kind.Valid() {
			return Breakdown{}, fmt.Errorf("%w: unknown context kind %q", ErrInvalidSegment, segment.Kind)
		}
		if err := b.AddKind(segment.Kind, segment.Tokens); err != nil {
			return Breakdown{}, err
		}
	}
	return b, nil
}
