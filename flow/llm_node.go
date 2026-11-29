package flow

import (
	"context"
	"fmt"
	"strings"

	"github.com/aleconstancio/arandu"
	"github.com/aleconstancio/arandu/llm"
	"github.com/aleconstancio/arandu/tool"
)

// LLMNodeConfig configures a bounded probabilistic node with neuro-symbolic verification.
type LLMNodeConfig struct {
	Model             arandu.Model
	Router            *llm.Router
	Route             llm.RouteRequest
	Tools             *tool.Registry
	Middlewares       []tool.Middleware
	Verifiers         []arandu.Verifier
	PIICodec          tool.PIICodec
	MinCitations      int
	MaxRepairAttempts int
	MaxToolRounds     int
	NextNode          string
	OnVerifyFailNode  string
}

// LLMOutput captures the verified output, transcript, and usage from an LLM node.
type LLMOutput struct {
	Text       string
	Messages   []arandu.Message
	Usage      arandu.Usage
	Trust      arandu.TrustLevel
	Violations []arandu.Violation
}

// RunLLMNode executes prompt -> model/tool loop -> deterministic Verifier repair loop.
func RunLLMNode(
	ctx context.Context,
	cfg LLMNodeConfig,
	messages []arandu.Message,
	emit func(arandu.Event),
) (LLMOutput, string, error) {
	model := cfg.Model
	modelID := cfg.Route.ModelID
	if model == nil && cfg.Router != nil {
		rm, err := cfg.Router.Select(cfg.Route)
		if err != nil {
			return LLMOutput{}, "", err
		}
		model = rm.Model
		modelID = rm.Spec.ID
	}
	if model == nil {
		return LLMOutput{}, "", fmt.Errorf("flow: no model configured: %w", arandu.ErrValidation)
	}

	maxRepairs := cfg.MaxRepairAttempts
	if maxRepairs <= 0 {
		maxRepairs = 2
	}

	runnerOpts := []tool.RunnerOption{tool.WithMaxRounds(cfg.MaxToolRounds)}
	if rs, ok := resumeStateFrom(ctx); ok {
		runnerOpts = append(runnerOpts, tool.WithResume(rs))
	} else if approved := ApprovedCallsFrom(ctx); len(approved) > 0 {
		runnerOpts = append(runnerOpts, tool.WithApprovedCalls(approved...))
	}
	if len(cfg.Middlewares) > 0 {
		runnerOpts = append(runnerOpts, tool.WithMiddleware(cfg.Middlewares...))
	}
	if cfg.PIICodec != nil {
		runnerOpts = append(runnerOpts, tool.WithPIICodec(cfg.PIICodec))
	}
	runner := tool.NewRunner(model, cfg.Tools, runnerOpts...)

	curMsgs := append([]arandu.Message(nil), messages...)
	var totalUsage arandu.Usage

	for attempt := 0; attempt <= maxRepairs; attempt++ {
		res, err := runner.Run(ctx, arandu.CompletionRequest{
			Model:    modelID,
			Messages: curMsgs,
		}, emit)
		totalUsage.InputTokens += res.Usage.InputTokens
		totalUsage.OutputTokens += res.Usage.OutputTokens
		totalUsage.CachedTokens += res.Usage.CachedTokens
		totalUsage.TotalTokens += res.Usage.TotalTokens
		totalUsage.CostMicroCents += res.Usage.CostMicroCents
		recordStepUsage(ctx, res.Usage)
		if err != nil {
			return LLMOutput{Messages: res.Messages, Usage: totalUsage, Trust: res.Trust}, "", err
		}

		violations := runVerifiers(ctx, cfg.Verifiers, res.Completion.Text)
		if len(violations) == 0 {
			return LLMOutput{
				Text:     res.Completion.Text,
				Messages: res.Messages,
				Usage:    totalUsage,
				Trust:    res.Trust,
			}, cfg.NextNode, nil
		}

		if attempt == maxRepairs {
			if cfg.OnVerifyFailNode != "" {
				return LLMOutput{
					Text:       res.Completion.Text,
					Messages:   res.Messages,
					Usage:      totalUsage,
					Trust:      res.Trust,
					Violations: violations,
				}, cfg.OnVerifyFailNode, nil
			}
			return LLMOutput{
				Text:       res.Completion.Text,
				Messages:   res.Messages,
				Usage:      totalUsage,
				Trust:      res.Trust,
				Violations: violations,
			}, "", fmt.Errorf("%w: verification failed (%s)", arandu.ErrBlocked, formatViolations(violations))
		}

		curMsgs = append(append([]arandu.Message(nil), res.Messages...), arandu.Message{
			Role:    arandu.RoleUser,
			Trust:   arandu.TrustSystemVerified,
			Content: "Deterministic verification failed. Fix every violation and respond again:\n" + formatViolations(violations),
		})
	}

	return LLMOutput{}, "", arandu.ErrBlocked
}

func runVerifiers(ctx context.Context, verifiers []arandu.Verifier, output string) []arandu.Violation {
	var all []arandu.Violation
	for _, v := range verifiers {
		if v == nil {
			continue
		}
		vs, err := v.Verify(ctx, output, nil)
		if err != nil {
			all = append(all, arandu.Violation{Code: v.Name() + ".error", Message: err.Error()})
			continue
		}
		all = append(all, vs...)
	}
	return all
}

func formatViolations(vs []arandu.Violation) string {
	parts := make([]string, 0, len(vs))
	for _, v := range vs {
		parts = append(parts, fmt.Sprintf("[%s] %s", v.Code, v.Message))
	}
	return strings.Join(parts, "; ")
}
