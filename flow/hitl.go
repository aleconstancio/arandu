package flow

import (
	"context"

	"github.com/aleconstancio/arandu"
	"github.com/aleconstancio/arandu/run"
	"github.com/aleconstancio/arandu/tool"
)

type (
	approvedCallsKey struct{}
	resumeStateKey   struct{}
)

// withApprovedCalls attaches human-approved tool CallIDs to ctx for legacy resumption.
func withApprovedCalls(ctx context.Context, callIDs ...string) context.Context {
	if len(callIDs) == 0 {
		return ctx
	}
	existing := ApprovedCallsFrom(ctx)
	merged := make([]string, 0, len(existing)+len(callIDs))
	merged = append(merged, existing...)
	merged = append(merged, callIDs...)
	return context.WithValue(ctx, approvedCallsKey{}, merged)
}

// ApprovedCallsFrom returns tool CallIDs marked as human-approved in ctx during Graph.Resume.
func ApprovedCallsFrom(ctx context.Context) []string {
	if ctx == nil {
		return nil
	}
	ids, _ := ctx.Value(approvedCallsKey{}).([]string)
	return ids
}

func withResumeState(ctx context.Context, rs tool.ResumeState) context.Context {
	return context.WithValue(ctx, resumeStateKey{}, &rs)
}

func resumeStateFrom(ctx context.Context) (tool.ResumeState, bool) {
	if ctx == nil {
		return tool.ResumeState{}, false
	}
	rs, ok := ctx.Value(resumeStateKey{}).(*tool.ResumeState)
	if !ok || rs == nil {
		return tool.ResumeState{}, false
	}
	return *rs, true
}

func (g *Graph[S]) suspendForApproval(
	ctx context.Context,
	scope arandu.Scope,
	curNode string,
	steps int,
	costMicro int64,
	state S,
	apErr *tool.ApprovalRequiredError,
	emit func(arandu.Event),
) (ExecResult[S], error) {
	var approvalID string
	if g.cfg.runStore != nil && g.cfg.runID != "" && scope.TenantID != "" {
		ap, err := g.cfg.runStore.RequestApproval(ctx, scope.TenantID, g.cfg.runID, run.Approval{
			CallID:    apErr.Call.ID,
			ToolName:  apErr.Call.Name,
			Arguments: apErr.Call.Arguments,
			Reason:    apErr.Decision.Reason,
		})
		if err != nil {
			return ExecResult[S]{State: state, Steps: steps, LastNode: curNode}, err
		}
		approvalID = ap.ID

		suspended := &tool.ResumeState{
			Messages:       apErr.Messages,
			PendingCall:    apErr.Call,
			RemainingCalls: apErr.RemainingCalls,
			SessionTrust:   apErr.SessionTrust,
		}
		// Checkpoint at curNode with full turn state so Resume continues without re-invoking the LLM.
		if err := g.saveCheckpointWithApproval(ctx, scope.TenantID, curNode, steps, costMicro, state, apErr.Call.ID, approvalID, suspended); err != nil {
			return ExecResult[S]{State: state, Steps: steps, LastNode: curNode}, err
		}
	}

	emitTyped(emit, arandu.EventApprovalRequired, arandu.ApprovalRequiredPayload{
		ApprovalID: approvalID,
		RunID:      g.cfg.runID,
		CallID:     apErr.Call.ID,
		ToolName:   apErr.Call.Name,
		Arguments:  apErr.Call.Arguments,
		Reason:     apErr.Decision.Reason,
	})

	return ExecResult[S]{
		State:      state,
		Steps:      steps,
		LastNode:   curNode,
		Suspended:  true,
		ApprovalID: approvalID,
	}, arandu.ErrApprovalRequired
}
