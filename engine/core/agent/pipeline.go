package agent

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

type PipelineOption func(*Pipeline)

// StageMiddleware wraps a Stage with cross-cutting behavior such as
// logging, metrics, or error recovery.
type StageMiddleware func(next Stage) Stage

const maxPipelineIterations = 100

type Pipeline struct {
	stages        []Stage
	stageIndex    map[string]int
	logger        *slog.Logger
	metrics       MetricsCollector
	timeout       time.Duration
	stageTimeouts map[string]time.Duration
	router        Router
	checkpointer  Checkpointer
	emitter       StageEmitter
}

func NewPipeline(opts ...PipelineOption) *Pipeline {
	p := &Pipeline{
		timeout:       30 * time.Second,
		stageTimeouts: make(map[string]time.Duration),
		metrics:       &NoOpMetricsCollector{},
		stageIndex:    make(map[string]int),
	}
	for _, opt := range opts {
		opt(p)
	}
	for i, s := range p.stages {
		p.stageIndex[s.Name()] = i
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

func WithStageTimeout(stageName string, d time.Duration) PipelineOption {
	return func(p *Pipeline) {
		p.stageTimeouts[stageName] = d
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

func WithRouter(r Router) PipelineOption {
	return func(p *Pipeline) {
		p.router = r
	}
}

func WithCheckpointer(cp Checkpointer) PipelineOption {
	return func(p *Pipeline) {
		p.checkpointer = cp
	}
}

func WithRetryStages(stages RetryStages) PipelineOption {
	return func(p *Pipeline) {
		wrapped := make([]Stage, 0, len(p.stages))
		for _, s := range p.stages {
			if policy, ok := stages[s.Name()]; ok {
				wrapped = append(wrapped, &retryStage{inner: s, policy: policy})
			} else {
				wrapped = append(wrapped, s)
			}
		}
		p.stages = wrapped
		p.stageIndex = make(map[string]int, len(p.stages))
		for i, s := range p.stages {
			p.stageIndex[s.Name()] = i
		}
	}
}

func WithEmitter(e StageEmitter) PipelineOption {
	return func(p *Pipeline) {
		p.emitter = e
	}
}

func WithStageMiddleware(m StageMiddleware) PipelineOption {
	return func(p *Pipeline) {
		wrapped := make([]Stage, 0, len(p.stages))
		for _, s := range p.stages {
			wrapped = append(wrapped, m(s))
		}
		p.stages = wrapped
		p.stageIndex = make(map[string]int, len(p.stages))
		for i, s := range p.stages {
			p.stageIndex[s.Name()] = i
		}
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

	currentIdx := 0
	iterations := 0
	for currentIdx < len(p.stages) {
		iterations++
		if iterations > maxPipelineIterations {
			return mapToTurnResult(state), fmt.Errorf("%w: %d iterations", ErrMaxIterations, maxPipelineIterations)
		}

		stage := p.stages[currentIdx]
		stageStart := time.Now()
		name := stage.Name()

		select {
		case <-ctx.Done():
			return mapToTurnResult(state), ErrPipelineCancelled
		default:
		}

		if p.emitter != nil {
			p.emitter.Emit(StageEvent{
				TurnID: state.TurnID,
				Stage:  name,
				Type:   StageEventStarted,
			})
		}

		pipeCtx := ctx
		var cancel context.CancelFunc
		if stageTimeout, ok := p.stageTimeouts[name]; ok {
			pipeCtx, cancel = context.WithTimeout(ctx, stageTimeout)
		} else if p.timeout > 0 {
			pipeCtx, cancel = context.WithTimeout(ctx, p.timeout)
		}

		if err := stage.Run(pipeCtx, state); err != nil {
			if cancel != nil {
				cancel()
			}
			duration := time.Since(stageStart)
			state.Audit = append(state.Audit, StageAudit{Stage: name, Duration: duration, Error: err})
			p.metrics.RecordStage(name, duration, err)
			p.metrics.RecordTurn(state.TurnID, time.Since(startTime), false)
			p.log().ErrorContext(ctx, "pipeline: stage failed", "stage", name, "duration", duration, "error", err)

			if errors.Is(err, context.DeadlineExceeded) && pipeCtx.Err() == context.DeadlineExceeded {
				err = fmt.Errorf("%w: %v", ErrStageTimeout, err)
			}

			if p.emitter != nil {
				p.emitter.Emit(StageEvent{
					TurnID: state.TurnID,
					Stage:  name,
					Type:   StageEventFailed,
					Error:  err.Error(),
				})
			}
			return mapToTurnResult(state), fmt.Errorf("pipeline stage %q: %w", name, err)
		}

		if cancel != nil {
			cancel()
		}

		duration := time.Since(stageStart)
		state.Audit = append(state.Audit, StageAudit{Stage: name, Duration: duration})
		p.metrics.RecordStage(name, duration, nil)
		p.log().DebugContext(ctx, "pipeline: stage complete", "stage", name, "duration", duration)

		if p.emitter != nil {
			p.emitter.Emit(StageEvent{
				TurnID:   state.TurnID,
				Stage:    name,
				Type:     StageEventCompleted,
				Duration: duration,
			})
		}

		if p.checkpointer != nil {
			if _, err := p.checkpointer.Save(ctx, state); err != nil {
				p.log().ErrorContext(ctx, "pipeline: checkpoint failed", "stage", name, "error", err)
			}
		}

		if state.Gated {
			p.log().InfoContext(ctx, "pipeline: gated", "stage", name, "reason", state.GateReason)
			break
		}

		if state.Blocked {
			p.log().InfoContext(ctx, "pipeline: blocked", "stage", name, "reason", state.BlockReason)
			break
		}

		if p.router != nil {
			target, err := p.router.Next(name, state)
			if err != nil {
				return mapToTurnResult(state), fmt.Errorf("pipeline router after %q: %w", name, err)
			}
			if target == "end" {
				p.log().InfoContext(ctx, "pipeline: router signaled end", "after_stage", name)
				break
			}
			if target != "" {
				idx, ok := p.stageIndex[target]
				if !ok {
					return mapToTurnResult(state), fmt.Errorf("pipeline: router target %q not found in stages", target)
				}
				currentIdx = idx
				continue
			}
		}

		currentIdx++
	}

	p.metrics.RecordTurn(state.TurnID, time.Since(startTime), true)
	p.log().InfoContext(ctx, "pipeline: complete", "elapsed", time.Since(startTime))
	return mapToTurnResult(state), nil
}

// mapToTurnResult converts PipelineState to the existing TurnResult type.
// It populates LearningResult from pipeline state so the learning dispatcher
// has actionable data (classification, stance updates, persona adjustments).
func mapToTurnResult(state *PipelineState) *TurnResult {
	result := &TurnResult{
		Input:          state.Input,
		Classification: state.Classification,
		Assembled:      state.Context,
		Persona:        state.Persona,
		Gate:           state.GateResult,
		Blocked:        state.Blocked,
		BlockReason:    state.BlockReason,
		Gated:          state.Gated,
		GateReason:     state.GateReason,
		Generated:      state.Generated,
		Validation:     state.Validation,
	}

	// Populate LearningResult from pipeline state.
	// The generator's output contains stance updates and reasoning signals.
	learning := &LearningResult{
		ChannelID:      state.Input.GetChannelID(),
		Classification: string(state.Classification.Primary),
	}
	if state.Generated != nil {
		learning.StanceUpdates = state.Generated.StanceUpdates
		if state.Generated.InternalMonologue != "" {
			learning.LearningSummary = state.Generated.InternalMonologue
		}
	}
	result.Learning = learning

	return result
}

// GetChannelID safely returns the channel ID from PipelineInput, or empty string.
func (p *PipelineInput) GetChannelID() string {
	if p == nil {
		return ""
	}
	return p.ChannelID
}
