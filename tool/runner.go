package tool

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
	"time"

	"github.com/aleconstancio/arandu"
	"github.com/aleconstancio/arandu/internal/httpx"
)

// RunnerOption configures a Runner.
type RunnerOption func(*Runner)

// WithMaxRounds limits tool-calling iterations per turn.
func WithMaxRounds(n int) RunnerOption {
	return func(r *Runner) {
		if n > 0 {
			r.maxRounds = n
		}
	}
}

// WithMiddleware appends execution middleware (guards, spills, audit) around tool calls.
func WithMiddleware(mw ...Middleware) RunnerOption {
	return func(r *Runner) {
		r.middlewares = append(r.middlewares, mw...)
	}
}

// WithOnToolBatch registers a durable checkpoint hook invoked after each tool-calling round.
func WithOnToolBatch(fn func(ctx context.Context, messages []arandu.Message) error) RunnerOption {
	return func(r *Runner) { r.onToolBatch = fn }
}

// WithApprovedCalls marks specific tool CallIDs as pre-approved by a human operator on resume.
func WithApprovedCalls(callIDs ...string) RunnerOption {
	return func(r *Runner) {
		for _, id := range callIDs {
			if id != "" {
				r.approvedCalls[id] = true
			}
		}
	}
}

// WithInitialTrust sets the starting session trust level for the Runner.
func WithInitialTrust(trust arandu.TrustLevel) RunnerOption {
	return func(r *Runner) {
		if trust != 0 {
			r.initialTrust = trust
		}
	}
}

// ResumeState restores a suspended tool-calling turn after human approval or rejection
// without re-invoking the LLM for the already-requested tool call.
type ResumeState struct {
	Messages       []arandu.Message  `json:"messages"`
	PendingCall    arandu.ToolCall   `json:"pending_call"`
	RemainingCalls []arandu.ToolCall `json:"remaining_calls,omitempty"`
	SessionTrust   arandu.TrustLevel `json:"session_trust"`
	Approved       bool              `json:"approved"`
	RejectReason   string            `json:"reject_reason,omitempty"`
}

// WithResume configures the Runner to resume a suspended HITL turn.
func WithResume(rs ResumeState) RunnerOption {
	return func(r *Runner) {
		r.resume = &rs
	}
}

// PIICodec masks sensitive tool outputs before they reach the model and unmasks
// tokens in arguments for authorized internal tools.
type PIICodec interface {
	Mask(text string) string
	Unmask(text string) string
}

// WithPIICodec enables symmetric PII masking/unmasking across tool calls.
func WithPIICodec(codec PIICodec) RunnerOption {
	return func(r *Runner) { r.piiCodec = codec }
}

// Runner executes multi-round model <-> tool loops emitting canonical arandu.Events.
type Runner struct {
	model         arandu.Model
	registry      *Registry
	maxRounds     int
	middlewares   []Middleware
	onToolBatch   func(ctx context.Context, messages []arandu.Message) error
	approvedCalls map[string]bool
	initialTrust  arandu.TrustLevel
	resume        *ResumeState
	piiCodec      PIICodec
}

// NewRunner creates a Runner for model and registry.
func NewRunner(model arandu.Model, registry *Registry, opts ...RunnerOption) *Runner {
	r := &Runner{
		model:         model,
		registry:      registry,
		maxRounds:     10,
		approvedCalls: make(map[string]bool),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(r)
		}
	}
	return r
}

// RunResult holds the final completion, updated transcript, and aggregate usage.
type RunResult struct {
	Completion arandu.Completion
	Messages   []arandu.Message
	Usage      arandu.Usage
	Trust      arandu.TrustLevel
}

// Run executes the multi-round loop until the model returns a final answer or suspends for HITL.
func (r *Runner) Run(ctx context.Context, req arandu.CompletionRequest, emit func(arandu.Event)) (RunResult, error) {
	msgs := append([]arandu.Message(nil), req.Messages...)
	if len(req.Tools) == 0 && r.registry != nil {
		req.Tools = r.registry.Definitions()
	}

	sessionTrust := arandu.TrustUserAssertion
	if r.initialTrust != 0 {
		sessionTrust = r.initialTrust
	}
	for _, m := range msgs {
		if m.Trust != 0 {
			sessionTrust = arandu.MinTrust(sessionTrust, m.Trust)
		}
	}

	var specificApprovals []ApprovedCall
	var resumeBatch []arandu.ToolCall
	var rejectedPending *arandu.ToolCall
	var rejectReason string

	if r.resume != nil {
		if len(r.resume.Messages) > 0 {
			msgs = append([]arandu.Message(nil), r.resume.Messages...)
		}
		if r.resume.SessionTrust != 0 {
			sessionTrust = arandu.MinTrust(sessionTrust, r.resume.SessionTrust)
		}
		if r.resume.PendingCall.ID != "" {
			if r.resume.Approved {
				specificApprovals = append(specificApprovals, ApprovedCall{
					CallID:   r.resume.PendingCall.ID,
					ToolName: r.resume.PendingCall.Name,
					ArgsHash: hashArgs(r.resume.PendingCall.Arguments),
				})
				resumeBatch = append(resumeBatch, r.resume.PendingCall)
			} else {
				pc := r.resume.PendingCall
				rejectedPending = &pc
				rejectReason = r.resume.RejectReason
				if rejectReason == "" {
					rejectReason = "rejected by human operator"
				}
			}
		}
		resumeBatch = append(resumeBatch, r.resume.RemainingCalls...)
	}

	var totalUsage arandu.Usage
	exec := r.buildExecutor()
	tracker := newApprovalTracker(specificApprovals, r.approvedCalls)
	execCtx := withLiveTrust(withApprovalTracker(ctx, tracker), &sessionTrust)

	if rejectedPending != nil {
		out, _ := json.Marshal(map[string]any{
			"rejected": true,
			"reason":   rejectReason,
		})
		res := arandu.ToolResult{
			CallID:  rejectedPending.ID,
			Name:    rejectedPending.Name,
			Output:  out,
			IsError: true,
			Trust:   arandu.TrustHumanArbitrated,
		}
		emitEvent(emit, arandu.EventToolResult, arandu.ToolResultPayload{
			CallID:  res.CallID,
			Name:    res.Name,
			Output:  res.Output,
			IsError: res.IsError,
		})
		msgs = append(msgs, arandu.Message{
			Role:       arandu.RoleTool,
			Name:       res.Name,
			ToolCallID: res.CallID,
			Content:    string(res.Output),
			Trust:      res.Trust,
		})
	}

	if len(resumeBatch) > 0 {
		if err := r.executeBatch(execCtx, exec, resumeBatch, &msgs, &sessionTrust, totalUsage, emit); err != nil {
			return RunResult{Messages: msgs, Usage: totalUsage, Trust: sessionTrust}, err
		}
		if r.onToolBatch != nil {
			if err := r.onToolBatch(ctx, msgs); err != nil {
				return RunResult{Messages: msgs, Usage: totalUsage, Trust: sessionTrust}, err
			}
		}
	}

	for round := 0; round < r.maxRounds; round++ {
		req.Messages = msgs
		comp, streamedText, err := r.invokeModel(ctx, req, emit)
		if err != nil {
			return RunResult{Messages: msgs, Usage: totalUsage, Trust: sessionTrust}, err
		}

		totalUsage.InputTokens += comp.Usage.InputTokens
		totalUsage.OutputTokens += comp.Usage.OutputTokens
		totalUsage.CachedTokens += comp.Usage.CachedTokens
		totalUsage.TotalTokens += comp.Usage.TotalTokens
		totalUsage.CostMicroCents += comp.Usage.CostMicroCents

		msgs = append(msgs, arandu.Message{
			Role:      arandu.RoleAssistant,
			Content:   comp.Text,
			ToolCalls: comp.ToolCalls,
			Trust:     arandu.TrustAgentInference,
		})

		if len(comp.ToolCalls) == 0 {
			if !streamedText && comp.Text != "" {
				emitEvent(emit, arandu.EventTextDelta, arandu.TextDeltaPayload{Content: comp.Text})
			}
			return RunResult{
				Completion: comp,
				Messages:   msgs,
				Usage:      totalUsage,
				Trust:      sessionTrust,
			}, nil
		}

		if err := r.executeBatch(execCtx, exec, comp.ToolCalls, &msgs, &sessionTrust, totalUsage, emit); err != nil {
			return RunResult{Messages: msgs, Usage: totalUsage, Trust: sessionTrust}, err
		}

		if r.onToolBatch != nil {
			if err := r.onToolBatch(ctx, msgs); err != nil {
				return RunResult{Messages: msgs, Usage: totalUsage, Trust: sessionTrust}, err
			}
		}
	}

	return RunResult{Messages: msgs, Usage: totalUsage, Trust: sessionTrust}, arandu.ErrBudgetExceeded
}

func (r *Runner) executeBatch(
	execCtx context.Context,
	exec Executor,
	calls []arandu.ToolCall,
	msgs *[]arandu.Message,
	sessionTrust *arandu.TrustLevel,
	totalUsage arandu.Usage,
	emit func(arandu.Event),
) error {
	for i, tc := range calls {
		var priv arandu.Privilege
		if r.registry != nil {
			if t, getErr := r.registry.Get(tc.Name); getErr == nil {
				priv = t.Definition().Privilege
			}
		}
		emitEvent(emit, arandu.EventToolCallStart, arandu.ToolCallStartPayload{
			CallID: tc.ID, Name: tc.Name, Privilege: priv,
		})
		emitEvent(emit, arandu.EventToolCallEnd, arandu.ToolCallEndPayload{
			CallID: tc.ID, Name: tc.Name, Arguments: tc.Arguments,
		})

		if len(tc.Arguments) > 0 && !json.Valid(tc.Arguments) {
			if repaired := httpx.CleanLLMJSON(string(tc.Arguments)); json.Valid([]byte(repaired)) {
				tc.Arguments = json.RawMessage(repaired)
			}
		}
		if r.piiCodec != nil && len(tc.Arguments) > 0 && priv < arandu.PrivilegePrivileged {
			tc.Arguments = json.RawMessage(r.piiCodec.Unmask(string(tc.Arguments)))
		}
		res, execErr := exec.Execute(execCtx, tc)
		if execErr != nil {
			var apErr *ApprovalRequiredError
			if errors.As(execErr, &apErr) {
				apErr.Messages = append([]arandu.Message(nil), (*msgs)...)
				if i+1 < len(calls) {
					apErr.RemainingCalls = append([]arandu.ToolCall(nil), calls[i+1:]...)
				}
				apErr.SessionTrust = *sessionTrust
				apErr.Usage = totalUsage
			}
			return execErr
		}
		if res.Trust != 0 {
			*sessionTrust = arandu.MinTrust(*sessionTrust, res.Trust)
		}
		if r.piiCodec != nil && len(res.Output) > 0 {
			res.Output = json.RawMessage(r.piiCodec.Mask(string(res.Output)))
		}

		emitEvent(emit, arandu.EventToolResult, arandu.ToolResultPayload{
			CallID:   res.CallID,
			Name:     res.Name,
			Output:   res.Output,
			IsError:  res.IsError,
			SpillRef: res.SpillRef,
		})

		*msgs = append(*msgs, arandu.Message{
			Role:       arandu.RoleTool,
			Name:       res.Name,
			ToolCallID: res.CallID,
			Content:    string(res.Output),
			Trust:      res.Trust,
		})
	}
	return nil
}

// invokeModel uses StreamModel.Stream when available and emit is non-nil,
// reassembling text, reasoning, tool calls (by index), and usage cleanly.
func (r *Runner) invokeModel(ctx context.Context, req arandu.CompletionRequest, emit func(arandu.Event)) (arandu.Completion, bool, error) {
	sm, ok := r.model.(arandu.StreamModel)
	if !ok || emit == nil {
		comp, err := r.model.Complete(ctx, req)
		return comp, false, err
	}

	ch, err := sm.Stream(ctx, req)
	if err != nil {
		return arandu.Completion{}, false, err
	}

	var (
		textBuf      string
		reasonBuf    string
		finishReason string
		usage        arandu.Usage
		streamedText bool
		tcMap        = make(map[int]*arandu.ToolCall)
		tcOrder      []int
	)

	for chunk := range ch {
		if chunk.Err != nil {
			return arandu.Completion{}, streamedText, chunk.Err
		}
		if chunk.TextDelta != "" {
			streamedText = true
			textBuf += chunk.TextDelta
			emitEvent(emit, arandu.EventTextDelta, arandu.TextDeltaPayload{Content: chunk.TextDelta})
		}
		if chunk.ReasoningDelta != "" {
			reasonBuf += chunk.ReasoningDelta
			emitEvent(emit, arandu.EventReasoningDelta, arandu.ReasoningDeltaPayload{Text: chunk.ReasoningDelta})
		}
		for i, tc := range chunk.ToolCalls {
			idx := tc.Index
			if idx == 0 && len(chunk.ToolCalls) > 1 {
				idx = i
			}
			cur, exists := tcMap[idx]
			if !exists {
				cp := tc
				tcMap[idx] = &cp
				tcOrder = append(tcOrder, idx)
			} else {
				if tc.ID != "" {
					cur.ID = tc.ID
				}
				if tc.Name != "" {
					cur.Name = tc.Name
				}
				if len(tc.Arguments) > 0 {
					cur.Arguments = append(cur.Arguments, tc.Arguments...)
				}
			}
			if len(tc.Arguments) > 0 {
				emitEvent(emit, arandu.EventToolCallDelta, arandu.ToolCallDeltaPayload{
					CallID:         tcMap[idx].ID,
					ArgumentsDelta: string(tc.Arguments),
				})
			}
		}
		if chunk.Usage != nil {
			usage = *chunk.Usage
		}
		if chunk.FinishReason != "" {
			finishReason = chunk.FinishReason
		}
	}

	sort.Ints(tcOrder)
	toolCalls := make([]arandu.ToolCall, 0, len(tcOrder))
	for _, idx := range tcOrder {
		toolCalls = append(toolCalls, *tcMap[idx])
	}

	return arandu.Completion{
		Text:         textBuf,
		Reasoning:    reasonBuf,
		ToolCalls:    toolCalls,
		FinishReason: finishReason,
		Usage:        usage,
	}, streamedText, nil
}

func (r *Runner) buildExecutor() Executor {
	base := ExecutorFunc(func(ctx context.Context, call arandu.ToolCall) (arandu.ToolResult, error) {
		if r.registry == nil {
			out, _ := json.Marshal(map[string]string{"error": "tool registry not configured"})
			return arandu.ToolResult{CallID: call.ID, Name: call.Name, Output: out, IsError: true}, nil
		}
		t, err := r.registry.Get(call.Name)
		if err != nil {
			out, _ := json.Marshal(map[string]string{"error": err.Error()})
			return arandu.ToolResult{CallID: call.ID, Name: call.Name, Output: out, IsError: true}, nil
		}
		return t.Execute(ctx, call)
	})

	wrapped := Executor(base)
	for i := len(r.middlewares) - 1; i >= 0; i-- {
		wrapped = r.middlewares[i](wrapped)
	}
	return wrapped
}

func emitEvent(emit func(arandu.Event), evType arandu.EventType, payload any) {
	if emit == nil {
		return
	}
	ev, err := arandu.NewEvent(evType, payload)
	if err != nil {
		return
	}
	ev.Timestamp = time.Now().UTC()
	emit(ev)
}
