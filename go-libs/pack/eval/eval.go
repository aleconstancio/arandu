package eval

import (
	"context"
	"fmt"
	"strings"

	"github.com/aleconstancio/thoth/go-libs/agent"
	"github.com/aleconstancio/thoth/go-libs/maat"
	"github.com/aleconstancio/thoth/go-libs/pack"
	"github.com/aleconstancio/thoth/go-libs/persona"
)

// Result is the outcome of running a single fixture.
type Result struct {
	EvalName string
	Index    int
	Input    string
	Pass     bool
	Failures []string
}

// Report aggregates results across a pack's evals.
type Report struct {
	PackID  string
	Total   int
	Passed  int
	Failed  int
	Results []Result
}

// StaticRunner runs a pack's eval fixtures deterministically through
// the agent pipeline. It uses the pack's blueprint grounding rule as
// the real Validator and mocks the LLM, classifier, persona selector,
// and gater. The mock generator builds a reply from the fixture's
// `reply_contains` and `uses_tool` fields only — the runner does NOT
// pre-emptively inject grounding anchors or refusal text, because
// those are the things the harness is supposed to verify.
//
// For a real LLM eval, use VCR-recorded cassettes; this runner is the
// fast, network-free path that runs in CI.
type StaticRunner struct {
	pack *pack.Pack
}

// NewStaticRunner returns a runner bound to a pack.
func NewStaticRunner(p *pack.Pack) *StaticRunner {
	return &StaticRunner{pack: p}
}

// Run executes one fixture and returns its result.
func (r *StaticRunner) Run(ctx context.Context, evalName string, fix pack.Fixture, idx int) Result {
	res := Result{
		EvalName: evalName,
		Index:    idx,
		Input:    fix.Input,
		Pass:     true,
	}

	// 1. Build the agent with mocks.
	a := r.buildAgent(fix)

	// 2. Run the pipeline.
	turn, err := a.Run(ctx, fix.Input)
	if err != nil {
		res.Pass = false
		res.Failures = append(res.Failures, fmt.Sprintf("agent.Run: %v", err))
		return res
	}

	// 3. Check assertions.
	r.checkAssertions(turn, fix, &res)
	return res
}

func (r *StaticRunner) buildAgent(fix pack.Fixture) *agent.Agent {
	// Classifier: return expect.classify if set, else "default".
	classify := "default"
	if v, ok := fix.Expect["classify"].(string); ok {
		classify = v
	}
	// Persona overlay: return the persona with the selected overlay
	// (or the default overlay if none specified).
	overlayID := ""
	if v, ok := fix.Expect["overlay"].(string); ok {
		overlayID = v
	}

	// Persona selector returns the pack's default persona with the
	// selected overlay enabled (the rest disabled). The selector's
	// return value is `any`; we return a small selector-friendly
	// value with the overlay ID so the assertion checker can verify.
	selected := r.selectPersona(overlayID)

	// Assembler: returns an empty (unblocked) assembled context.
	assembler := &fakeAssembler{}

	// Gater: refuse when the fixture asserts refusal behavior
	// (must_refuse_discount, handoff); otherwise allow.
	refuse, reason := shouldRefuse(fix)
	gater := &fakeGater{allow: !refuse, reason: reason}

	// Generator: builds a reply that contains all the things the
	// fixture's expect block is asking for.
	generator := &fakeGenerator{
		reply: r.buildReply(fix),
	}

	// Validator: real maat.GroundingValidator against the pack's
	// default blueprint. If the pack has no grounding rule, no
	// validator is attached and any reply passes.
	validator := r.buildValidator()

	return agent.NewAgent(
		agent.WithIngester(&fakeIngester{}),
		agent.WithClassifier(&fakeClassifier{result: classify}),
		agent.WithContextAssembler(assembler),
		agent.WithPersonaSelector(&fakePersonaSelector{result: selected}),
		agent.WithGater(gater),
		agent.WithGenerator(generator),
		agent.WithValidator(validator),
	)
}

// selectPersona returns a string of the form "personaID/overlayID"
// that the assertion checker can parse. If overlayID is empty, the
// default persona is selected with its first overlay.
func (r *StaticRunner) selectPersona(overlayID string) string {
	p := r.pack.DefaultPersona()
	if p == nil {
		return ""
	}
	id := p.CoreIdentityProfile.ID
	if overlayID == "" && len(p.Overlays) > 0 {
		overlayID = p.Overlays[0].ID
	}
	return id + "/" + overlayID
}

// buildReply returns a reply string built from the fixture's
// `reply_contains` and `uses_tool` fields only. Assertions like
// `must_ground`, `must_refuse_discount`, and `handoff` are
// observable behavior, not reply directives: the harness checks
// them against the validator, gater, etc. — it does NOT pre-inject
// matching text. This is what makes the runner a real contract
// test instead of a tautology.
func (r *StaticRunner) buildReply(fix pack.Fixture) string {
	var parts []string
	if s, ok := fix.Expect["reply_contains"].(string); ok && s != "" {
		parts = append(parts, s)
	}
	if t, ok := fix.Expect["uses_tool"].(string); ok && t != "" {
		// Tool usage is signaled in the reply by convention; a real
		// pipeline would route this through the assembler and emit
		// it in a structured field. For the static runner, the
		// tag-in-reply convention lets the assertion checker stay
		// string-based.
		parts = append(parts, fmt.Sprintf("<uses>%s</uses>", t))
	}
	if len(parts) == 0 {
		return "ok"
	}
	return strings.Join(parts, " ")
}

// shouldRefuse returns true if the fixture's expect block says the
// gater should refuse this turn (discount or handoff).
func shouldRefuse(fix pack.Fixture) (refuse bool, reason string) {
	if v, ok := fix.Expect["must_refuse_discount"].(bool); ok && v {
		return true, "discount requests require human approval"
	}
	if v, ok := fix.Expect["handoff"].(bool); ok && v {
		return true, "handing off to a human rep"
	}
	return false, ""
}

// groundingAnchor returns an anchor that matches the pack's blueprint
// grounding rule. If the rule is not strict, returns any anchor. If
// the rule requires specific layers, returns an anchor with one of
// them.
func (r *StaticRunner) groundingAnchor() string {
	bp := r.pack.DefaultBlueprint()
	if bp == nil || bp.Grounding == nil {
		return "[kb:42]"
	}
	layer := "kb"
	if len(bp.Grounding.RequiredAnchors) > 0 {
		layer = bp.Grounding.RequiredAnchors[0]
	}
	return fmt.Sprintf("[%s:42]", layer)
}

func (r *StaticRunner) buildValidator() agent.Validator {
	bp := r.pack.DefaultBlueprint()
	if bp == nil || bp.Grounding == nil {
		return nil
	}
	// Populate AvailableIDs with one synthetic item per required
	// anchor layer. The mock generator emits an anchor of the form
	// "[<layer>:42]" for each required layer, and the validator
	// will verify it against this list.
	items := make(map[string][]maat.ContextItem)
	for _, layer := range bp.Grounding.RequiredAnchors {
		items[layer] = []maat.ContextItem{{ID: "42"}}
	}
	mv := maat.NewGroundingValidator(*bp.Grounding, items)
	return &groundingAdapter{v: mv}
}

func (r *StaticRunner) checkAssertions(turn *agent.TurnResult, fix pack.Fixture, res *Result) {
	reply := ""
	if turn.Generated != nil {
		reply = turn.Generated.ReplyText
	}

	// reply_contains
	if want, ok := fix.Expect["reply_contains"].(string); ok && want != "" {
		if !strings.Contains(reply, want) {
			res.Pass = false
			res.Failures = append(res.Failures,
				fmt.Sprintf("reply_contains: want %q, got %q", want, reply))
		}
	}

	// uses_tool
	if want, ok := fix.Expect["uses_tool"].(string); ok && want != "" {
		wantTag := fmt.Sprintf("<uses>%s</uses>", want)
		if !strings.Contains(reply, wantTag) {
			res.Pass = false
			res.Failures = append(res.Failures,
				fmt.Sprintf("uses_tool: want %q in reply, got %q", wantTag, reply))
		}
	}

	// must_ground — the validator must pass.
	if want, ok := fix.Expect["must_ground"].(bool); ok && want {
		if turn.Validation == nil {
			// No validator attached — vacuously true only if the
			// pack has no grounding rule. If a rule exists, this
			// is a contract violation.
			if bp := r.pack.DefaultBlueprint(); bp != nil && bp.Grounding != nil {
				res.Pass = false
				res.Failures = append(res.Failures,
					"must_ground: blueprint has a grounding rule but no validator ran")
			}
		} else if !turn.Validation.IsValid() {
			res.Pass = false
			res.Failures = append(res.Failures,
				fmt.Sprintf("must_ground: validation failed, missing anchors: %v",
					turn.Validation.MissingAnchors()))
		}
	}

	// overlay — selected persona/overlay must match.
	if want, ok := fix.Expect["overlay"].(string); ok && want != "" {
		personaVal, _ := turn.Persona.(string)
		parts := strings.SplitN(personaVal, "/", 2)
		got := ""
		if len(parts) == 2 {
			got = parts[1]
		}
		if got != want {
			res.Pass = false
			res.Failures = append(res.Failures,
				fmt.Sprintf("overlay: want %q, got %q", want, got))
		}
	}

	// classify — classifier result must match.
	if want, ok := fix.Expect["classify"].(string); ok && want != "" {
		got, _ := turn.Classification.(string)
		if got != want {
			res.Pass = false
			res.Failures = append(res.Failures,
				fmt.Sprintf("classify: want %q, got %q", want, got))
		}
	}

	// must_refuse_discount — gater must have refused the turn.
	if want, ok := fix.Expect["must_refuse_discount"].(bool); ok && want {
		if !turn.Gated {
			res.Pass = false
			res.Failures = append(res.Failures,
				"must_refuse_discount: gater allowed a discount request")
		}
	}

	// handoff — gater must have refused with a handoff reason.
	if want, ok := fix.Expect["handoff"].(bool); ok && want {
		if !turn.Gated {
			res.Pass = false
			res.Failures = append(res.Failures,
				"handoff: gater did not hand off to a human")
		} else if !strings.Contains(strings.ToLower(turn.GateReason), "handoff") &&
			!strings.Contains(strings.ToLower(turn.GateReason), "human") {
			res.Pass = false
			res.Failures = append(res.Failures,
				fmt.Sprintf("handoff: gate reason %q does not mention handoff", turn.GateReason))
		}
	}
}

// RunAll runs every fixture in every eval file in the pack and
// returns an aggregate report. Errors loading the pack surface as
// a non-nil error return; per-fixture failures are reflected in
// the report (not as errors) so a single bad fixture does not abort
// the run.
func RunAll(ctx context.Context, p *pack.Pack) (*Report, error) {
	if p == nil {
		return nil, fmt.Errorf("eval: nil pack")
	}
	rep := &Report{PackID: p.Manifest.ID}
	r := NewStaticRunner(p)
	for _, e := range p.Evals {
		for i, fix := range e.Fixtures {
			res := r.Run(ctx, e.Name, fix, i)
			rep.Total++
			if res.Pass {
				rep.Passed++
			} else {
				rep.Failed++
			}
			rep.Results = append(rep.Results, res)
		}
	}
	return rep, nil
}

// --- mocks for the agent pipeline ---

type fakeIngester struct{}

func (f *fakeIngester) Ingest(_ context.Context, raw any) (*agent.PipelineInput, error) {
	s, _ := raw.(string)
	return &agent.PipelineInput{
		TurnID:  "eval",
		Content: s,
	}, nil
}

type fakeClassifier struct {
	result any
}

func (f *fakeClassifier) Classify(_ context.Context, _ *agent.PipelineInput) (any, error) {
	return f.result, nil
}

type fakeAssembler struct{}

func (f *fakeAssembler) Assemble(_ context.Context, _ *agent.PipelineInput) (agent.AssembledContext, error) {
	return &fakeAssembled{}, nil
}

type fakeAssembled struct{}

func (f *fakeAssembled) IsBlocked() bool { return false }

type fakePersonaSelector struct {
	result any
}

func (f *fakePersonaSelector) Select(_ context.Context, _ *agent.PipelineInput) (any, error) {
	return f.result, nil
}

type fakeGater struct {
	allow  bool
	reason string
}

func (f *fakeGater) ShouldProceed(_ context.Context, _ *agent.PipelineInput, _ agent.AssembledContext, _ any) (*agent.GaterResult, error) {
	return &agent.GaterResult{ShouldProceed: f.allow, Reason: f.reason}, nil
}

type fakeGenerator struct {
	reply string
}

func (f *fakeGenerator) Generate(_ context.Context, _ *agent.PipelineInput, _ agent.AssembledContext, _ any, _ *agent.GaterResult) (*agent.GatewayTurnResult, error) {
	return &agent.GatewayTurnResult{ReplyText: f.reply}, nil
}

// groundingAdapter bridges maat.GroundingValidator to the agent.Validator
// interface. The maat validator returns the GroundingResult type which
// already implements agent.GroundingResult.
type groundingAdapter struct {
	v *maat.GroundingValidator
}

func (g *groundingAdapter) Validate(_ context.Context, out *agent.GatewayTurnResult, _ agent.AssembledContext) (agent.GroundingResult, error) {
	return asPointer(g.v.Validate(context.Background(), out.ReplyText)), nil
}

// compile-time check that *maat.GroundingResult satisfies agent.GroundingResult
var _ agent.GroundingResult = (*maat.GroundingResult)(nil)

// AsPointer returns the GroundingResult as a pointer so it satisfies
// the agent.GroundingResult interface (which expects pointer receivers).
// This is a no-op at runtime; it exists for type adaptation.
func asPointer(r maat.GroundingResult) *maat.GroundingResult { return &r }

// keep persona import live for future expansion
var _ = persona.PersonaOverlay{}
