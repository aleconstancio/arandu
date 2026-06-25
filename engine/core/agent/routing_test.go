package agent

import (
	"context"
	"sync"
	"testing"

	"github.com/aleconstancio/talos/engine/intelligence"
	"github.com/aleconstancio/talos/engine/core/context"
)

func TestStaticRouterReturnsTransition(t *testing.T) {
	r := NewStaticRouter(map[string]string{
		"classify": "generate",
		"validate": "end",
	})

	target, err := r.Next("classify", &PipelineState{})
	if err != nil {
		t.Fatalf("Next() error: %v", err)
	}
	if target != "generate" {
		t.Errorf("target = %q, want %q", target, "generate")
	}
}

func TestStaticRouterReturnsEmptyForUnknown(t *testing.T) {
	r := NewStaticRouter(map[string]string{
		"classify": "generate",
	})

	target, err := r.Next("ingest", &PipelineState{})
	if err != nil {
		t.Fatalf("Next() error: %v", err)
	}
	if target != "" {
		t.Errorf("target = %q, want empty", target)
	}
}

func TestStaticRouterEndShortCircuits(t *testing.T) {
	r := NewStaticRouter(map[string]string{
		"classify": "end",
	})

	target, err := r.Next("classify", &PipelineState{})
	if err != nil {
		t.Fatalf("Next() error: %v", err)
	}
	if target != "end" {
		t.Errorf("target = %q, want %q", target, "end")
	}
}

func TestStaticRouterNilMapProceedsSequential(t *testing.T) {
	r := NewStaticRouter(nil)

	target, err := r.Next("classify", &PipelineState{})
	if err != nil {
		t.Fatalf("Next() error: %v", err)
	}
	if target != "" {
		t.Errorf("target = %q, want empty", target)
	}
}

// Integration tests: Router + Pipeline

func TestPipelineRouterSkipsStages(t *testing.T) {
	var stagesRun []string
	track := &trackingStage{name: "track", ran: &stagesRun}

	cls := &mockClassifier{result: intelligence.DetailedClassification{Primary: "test"}}
	gen := &mockGenerator{result: &GatewayTurnResult{ReplyText: "ok"}}
	val := &mockValidator{result: &maat.GroundingResult{Valid: true}}

	// Route: classify → skip retrieve+persona+gate → generate
	router := NewStaticRouter(map[string]string{
		"classify": "generate",
	})

	p := NewPipeline(
		WithStage(ClassifyStage(cls)),
		WithStage(track),          // would run at index 1 if sequential
		WithStage(GenerateStage(gen)),
		WithStage(ValidateStage(val)),
		WithRouter(router),
	)

	result, err := p.Run(context.Background(), "raw")
	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}
	if result.Generated.ReplyText != "ok" {
		t.Errorf("reply = %q, want %q", result.Generated.ReplyText, "ok")
	}
	// track stage should NOT have run — router jumped from classify to generate
	for _, s := range stagesRun {
		if s == "track" {
			t.Error("track stage should have been skipped by router")
		}
	}
}

func TestPipelineRouterEndShortCircuitsPipeline(t *testing.T) {
	cls := &mockClassifier{result: intelligence.DetailedClassification{Primary: "test"}}
	gen := &mockGenerator{result: &GatewayTurnResult{ReplyText: "ok"}}

	// Route: classify → end (skip everything after)
	router := NewStaticRouter(map[string]string{
		"classify": "end",
	})

	p := NewPipeline(
		WithStage(ClassifyStage(cls)),
		WithStage(GenerateStage(gen)),
		WithRouter(router),
	)

	result, err := p.Run(context.Background(), "raw")
	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}
	if result.Generated != nil {
		t.Error("expected nil Generated when router ends after classify")
	}
}

func TestPipelineRouterUnknownTargetReturnsError(t *testing.T) {
	cls := &mockClassifier{result: intelligence.DetailedClassification{Primary: "test"}}

	router := NewStaticRouter(map[string]string{
		"classify": "nonexistent_stage",
	})

	p := NewPipeline(
		WithStage(ClassifyStage(cls)),
		WithStage(GenerateStage(&mockGenerator{result: &GatewayTurnResult{ReplyText: "ok"}})),
		WithRouter(router),
	)

	_, err := p.Run(context.Background(), "raw")
	if err == nil {
		t.Fatal("expected error for unknown router target")
	}
}

func TestPipelineMaxIterationsGuard(t *testing.T) {
	// Router that creates a cycle: classify → validate → classify
	cls := &mockClassifier{result: intelligence.DetailedClassification{Primary: "test"}}
	val := &mockValidator{result: &maat.GroundingResult{Valid: true}}

	router := NewStaticRouter(map[string]string{
		"classify": "validate",
		"validate": "classify",
	})

	p := NewPipeline(
		WithStage(ClassifyStage(cls)),
		WithStage(ValidateStage(val)),
		WithRouter(router),
	)

	_, err := p.Run(context.Background(), "raw")
	if err == nil {
		t.Fatal("expected error for infinite router loop")
	}
}

func TestPipelineEmitterEventsWithRouter(t *testing.T) {
	var mu sync.Mutex
	var events []StageEvent
	emitter := StageEmitterFunc(func(e StageEvent) {
		mu.Lock()
		events = append(events, e)
		mu.Unlock()
	})

	cls := &mockClassifier{result: intelligence.DetailedClassification{Primary: "test"}}
	gen := &mockGenerator{result: &GatewayTurnResult{ReplyText: "ok"}}

	router := NewStaticRouter(map[string]string{
		"classify": "generate",
	})

	p := NewPipeline(
		WithStage(ClassifyStage(cls)),
		WithStage(ValidateStage(&mockValidator{result: &maat.GroundingResult{Valid: true}})),
		WithStage(GenerateStage(gen)),
		WithRouter(router),
		WithEmitter(emitter),
	)

	_, err := p.Run(context.Background(), "raw")
	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()

	// Should only see classify (started+completed) + generate (started+completed)
	// validate should be skipped by router
	stageNames := make(map[string]bool)
	for _, e := range events {
		stageNames[e.Stage] = true
	}
	if stageNames["validate"] {
		t.Error("validate stage should have been skipped by router")
	}
	if !stageNames["classify"] || !stageNames["generate"] {
		t.Errorf("expected classify and generate events, got stages: %v", stageNames)
	}
}

// trackingStage records which stages have run.
type trackingStage struct {
	name string
	ran  *[]string
}

func (t *trackingStage) Name() string { return t.name }

func (t *trackingStage) Run(_ context.Context, _ *PipelineState) error {
	*t.ran = append(*t.ran, t.name)
	return nil
}
