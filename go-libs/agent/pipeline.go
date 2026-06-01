package agent

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

type PipelineOption func(*Pipeline)

type Pipeline struct {
	stages  []Stage
	logger  *slog.Logger
	metrics MetricsCollector
	timeout time.Duration
}

func NewPipeline(opts ...PipelineOption) *Pipeline {
	p := &Pipeline{
		timeout: 30 * time.Second,
		metrics: NoopMetricsCollector{},
	}
	for _, opt := range opts {
		opt(p)
	}
	return p
}

func WithStage(s Stage) PipelineOption {
	return func(p *Pipeline) {
		p.stages = append(p.stages, s)
	}
}

func WithTimeout(d time.Duration) PipelineOption {
	return func(p *Pipeline) {
		p.timeout = d
	}
}

func WithLogger(l *slog.Logger) PipelineOption {
	return func(p *Pipeline) {
		p.logger = l
	}
}

func WithMetrics(m MetricsCollector) PipelineOption {
	return func(p *Pipeline) {
		p.metrics = m
	}
}

func (p *Pipeline) log() *slog.Logger {
	if p.logger != nil {
		return p.logger
	}
	return slog.Default()
}

func (p *Pipeline) Run(ctx context.Context, raw any) (*TurnResult, error) {
	startTime := time.Now()
	state := &PipelineState{
		TurnID:  "",
		Metrics: map[string]any{"raw": raw},
	}

	p.log().InfoContext(ctx, "pipeline: starting", "stage_count", len(p.stages))

	for _, stage := range p.stages {
		stageStart := time.Now()
		name := stage.Name()

		select {
		case <-ctx.Done():
			return mapToTurnResult(state), ErrPipelineCancelled
		default:
		}

		pipeCtx := ctx
		if p.timeout > 0 {
			var cancel context.CancelFunc
			pipeCtx, cancel = context.WithTimeout(ctx, p.timeout)
			defer cancel()
		}

		if err := stage.Run(pipeCtx, state); err != nil {
			duration := time.Since(stageStart)
			state.Audit = append(state.Audit, StageAudit{Stage: name, Duration: duration, Error: err})
			p.metrics.RecordStage(name, duration)
			p.log().ErrorContext(ctx, "pipeline: stage failed", "stage", name, "duration", duration, "error", err)
			return mapToTurnResult(state), fmt.Errorf("pipeline stage %q: %w", name, err)
		}

		duration := time.Since(stageStart)
		state.Audit = append(state.Audit, StageAudit{Stage: name, Duration: duration})
		p.metrics.RecordStage(name, duration)
		p.log().DebugContext(ctx, "pipeline: stage complete", "stage", name, "duration", duration)
	}

	p.metrics.RecordTurn(time.Since(startTime), nil)
	p.log().InfoContext(ctx, "pipeline: complete", "elapsed", time.Since(startTime))
	return mapToTurnResult(state), nil
}

// mapToTurnResult converts PipelineState to the existing TurnResult type.
func mapToTurnResult(state *PipelineState) *TurnResult {
	return &TurnResult{
		Input:          state.Input,
		Classification: state.Metrics["classification"],
		Assembled:      state.Context,
		Persona:        state.Persona,
		Blocked:        state.Blocked,
		Gated:          state.Blocked,
		GateReason:     state.BlockReason,
		Generated:      state.Generated,
		Validation:     state.Grounding,
		Learning:       toLearningResult(state.MemoryOps),
	}
}

func toLearningResult(ops []MemoryOp) *LearningResult {
	if len(ops) == 0 {
		return nil
	}
	return &LearningResult{MemoryOps: ops}
}
