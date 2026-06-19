package learning

import (
	"context"

	"github.com/aleconstancio/thoth/go-libs/memory"
)

// runPipeline processes observations through segment → compile → store.
func (e *DefaultLearningExecutor) runPipeline(ctx context.Context, observations []memory.Observation) {
	if e.segmenter == nil || e.compiler == nil || e.memory == nil {
		return
	}

	// Segment
	segments, err := e.segmenter.Segment(ctx, observations)
	if err != nil {
		e.log().Warn("learning: segmentation failed", "error", err)
		return
	}

	// Compile and store each segment
	for _, seg := range segments {
		unit, err := e.compiler.Compile(ctx, seg)
		if err != nil {
			e.log().Warn("learning: compilation failed", "segment_id", seg.ID, "error", err)
			continue
		}
		if err := e.memory.Store(ctx, *unit); err != nil {
			e.log().Warn("learning: storage failed", "segment_id", seg.ID, "error", err)
		}
	}
}
