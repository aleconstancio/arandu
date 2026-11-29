package flow

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aleconstancio/arandu"
	"github.com/aleconstancio/arandu/tool"
)

// GenerateResult holds the typed output, raw LLM output, and usage from Generate[Out].
type GenerateResult[Out any] struct {
	Value Out
	Raw   LLMOutput
}

// Generate runs a neuro-symbolic structured output call, deriving a JSON Schema from Out,
// passing it via ResponseSchema, and retrying with deterministic JSON decode repair on failure.
func Generate[Out any](
	ctx context.Context,
	cfg LLMNodeConfig,
	messages []arandu.Message,
	emit func(arandu.Event),
) (GenerateResult[Out], error) {
	schema := tool.SchemaFor[Out]()
	verifier := &structuredVerifier[Out]{}

	nodeCfg := cfg
	nodeCfg.Verifiers = append([]arandu.Verifier{verifier}, cfg.Verifiers...)

	model := nodeCfg.Model
	if model == nil && nodeCfg.Router != nil {
		rm, err := nodeCfg.Router.Select(nodeCfg.Route)
		if err != nil {
			return GenerateResult[Out]{}, err
		}
		model = rm.Model
		nodeCfg.Route.ModelID = rm.Spec.ID
	}
	if model == nil {
		return GenerateResult[Out]{}, fmt.Errorf("flow: no model configured: %w", arandu.ErrValidation)
	}
	nodeCfg.Model = &schemaModel{inner: model, schema: schema}

	out, _, err := RunLLMNode(ctx, nodeCfg, messages, emit)
	if err != nil {
		return GenerateResult[Out]{Raw: out}, err
	}

	var val Out
	cleaned := stripJSONFences(out.Text)
	if decErr := json.Unmarshal([]byte(cleaned), &val); decErr != nil {
		return GenerateResult[Out]{Raw: out}, fmt.Errorf("%w: decode structured output: %w", arandu.ErrValidation, decErr)
	}
	return GenerateResult[Out]{Value: val, Raw: out}, nil
}

type schemaModel struct {
	inner  arandu.Model
	schema json.RawMessage
}

func (m *schemaModel) Complete(ctx context.Context, req arandu.CompletionRequest) (arandu.Completion, error) {
	if len(req.ResponseSchema) == 0 {
		req.ResponseSchema = m.schema
	}
	return m.inner.Complete(ctx, req)
}

type structuredVerifier[Out any] struct{}

func (v *structuredVerifier[Out]) Name() string { return "structured_json" }

func (v *structuredVerifier[Out]) Verify(_ context.Context, output string, _ map[string]any) ([]arandu.Violation, error) {
	var target Out
	cleaned := stripJSONFences(output)
	if err := json.Unmarshal([]byte(cleaned), &target); err != nil {
		return []arandu.Violation{{
			Code:    "json.invalid",
			Message: fmt.Sprintf("output must be valid JSON matching schema: %v", err),
		}}, nil
	}
	return nil, nil
}

func stripJSONFences(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "```json") {
		s = strings.TrimPrefix(s, "```json")
		s = strings.TrimSuffix(strings.TrimSpace(s), "```")
		return strings.TrimSpace(s)
	}
	if strings.HasPrefix(s, "```") {
		s = strings.TrimPrefix(s, "```")
		s = strings.TrimSuffix(strings.TrimSpace(s), "```")
		return strings.TrimSpace(s)
	}
	return s
}
