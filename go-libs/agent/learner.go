package agent

import (
	"context"
	"log/slog"
)

// DefaultLearner implements the Learner interface with logging and memory op tracking.
type DefaultLearner struct {
	Logger *slog.Logger
}

func (l *DefaultLearner) log() *slog.Logger {
	if l.Logger != nil {
		return l.Logger
	}
	return slog.Default()
}

func (l *DefaultLearner) Learn(ctx context.Context, input *PipelineInput, output *GatewayTurnResult, grounding GroundingResult) (*LearningResult, error) {
	logger := l.log()

	result := &LearningResult{
		BudgetLogged: true,
	}

	// Extract memory ops from the ResponsePlan if present
	if output.ResponsePlan != nil && len(output.ResponsePlan.MemoryOps) > 0 {
		result.MemoryOps = output.ResponsePlan.MemoryOps
		logger.DebugContext(ctx, "learner: memory ops extracted", "count", len(result.MemoryOps))
	}

	// Track stance updates
	if len(output.StanceUpdates) > 0 {
		result.StanceUpdates = output.StanceUpdates
	}

	// Track grounding validity
	if grounding != nil && !grounding.IsValid() {
		result.LearningSummary = "validation failed, grounding anchors missing"
		logger.WarnContext(ctx, "learner: grounding failure", "missing", grounding.MissingAnchors())
	} else {
		result.LearningSummary = "turn completed successfully"
	}

	// Track time
	logger.InfoContext(ctx, "learner: learning complete",
		"memory_ops", len(result.MemoryOps),
		"stance_updates", len(result.StanceUpdates),
		"valid", grounding != nil && grounding.IsValid(),
		"learning_summary", result.LearningSummary,
	)

	return result, nil
}

// Ensure DefaultLearner implements Learner.
var _ Learner = (*DefaultLearner)(nil)
