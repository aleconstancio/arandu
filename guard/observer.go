package guard

import (
	"context"
	"log/slog"

	"github.com/aleconstancio/arandu"
)

// AuditObserver emits structured runtime events compatible with OpenTelemetry GenAI
// semantic conventions, omitting raw prompt/completion content by default.
type AuditObserver struct {
	Logger *slog.Logger
}

var _ arandu.Observer = (*AuditObserver)(nil)

// NewAuditObserver creates an AuditObserver writing to logger (or slog.Default()).
func NewAuditObserver(logger *slog.Logger) *AuditObserver {
	if logger == nil {
		logger = slog.Default()
	}
	return &AuditObserver{Logger: logger}
}

// Emit logs canonical runtime events with GenAI semantic attributes and zero raw PII.
func (o *AuditObserver) Emit(ctx context.Context, ev arandu.Event) {
	logger := o.Logger
	if logger == nil {
		logger = slog.Default()
	}
	scope, _ := arandu.ScopeFrom(ctx)
	attrs := []any{
		"event.type", string(ev.Type),
		"event.seq", ev.Seq,
		"arandu.run_id", ev.RunID,
		"arandu.tenant_id", scope.TenantID,
	}
	if scope.ActorID != "" {
		attrs = append(attrs, "arandu.actor_id", scope.ActorID)
	}

	switch ev.Type {
	case arandu.EventRunStarted, arandu.EventStepStarted, arandu.EventStepFinished,
		arandu.EventToolCallStart, arandu.EventApprovalRequired, arandu.EventError, arandu.EventDone:
		if ev.Type == arandu.EventDone {
			if done, err := arandu.DecodeEvent[arandu.DonePayload](ev); err == nil {
				attrs = append(attrs,
					"gen_ai.usage.input_tokens", done.Usage.InputTokens,
					"gen_ai.usage.output_tokens", done.Usage.OutputTokens,
					"arandu.cost_micro_cents", done.Usage.CostMicroCents,
				)
			}
		}
		logger.InfoContext(ctx, "arandu.audit", attrs...)
	}
}
