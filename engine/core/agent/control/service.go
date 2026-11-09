package control

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/urupedev/arandu/v2/behavior/run"
	"github.com/urupedev/arandu/v2/domain"
	"github.com/urupedev/arandu/v2/engine/core/jsonutil"
)

// Tool is the bounded control tool contract. It is structurally identical to
// gateway.Tool, so every value returned by Tools can be registered with
// gateway.DefaultToolRegistry without an adapter.
type Tool interface {
	Name() string
	Description() string
	Schema() map[string]any
	Execute(ctx context.Context, input json.RawMessage) (domain.ToolResult, error)
}

// Option configures a Service.
type Option func(*Service)

// WithAuthorizer injects the policy hook. Mutating tools fail closed without
// one.
func WithAuthorizer(authorizer Authorizer) Option {
	return func(s *Service) {
		if authorizer != nil {
			s.authorizer = authorizer
		}
	}
}

// WithAuditor injects the audit hook. Mutating tools fail closed without one.
func WithAuditor(auditor Auditor) Option {
	return func(s *Service) {
		if auditor != nil {
			s.auditor = auditor
		}
	}
}

// WithRoutineScheduler injects routine persistence.
func WithRoutineScheduler(scheduler RoutineScheduler) Option {
	return func(s *Service) {
		if scheduler != nil {
			s.routines = scheduler
		}
	}
}

// WithUsageReader injects usage and context accounting.
func WithUsageReader(reader UsageReader) Option {
	return func(s *Service) {
		if reader != nil {
			s.usage = reader
		}
	}
}

// WithKnowledgeReader injects read-only project knowledge.
func WithKnowledgeReader(reader KnowledgeReader) Option {
	return func(s *Service) {
		if reader != nil {
			s.knowledge = reader
		}
	}
}

// WithRunKinds sets the run kinds the agent may start. Kinds are granted
// explicitly; without any, start_run, follow_up_run and schedule_routine are
// denied. Reserved kinds are ignored.
func WithRunKinds(kinds ...string) Option {
	return func(s *Service) {
		for _, kind := range kinds {
			kind = strings.TrimSpace(kind)
			if kind == "" || validateReservedKind(kind) != nil {
				continue
			}
			lower := strings.ToLower(kind)
			if _, exists := s.kinds[lower]; exists {
				continue
			}
			s.kinds[lower] = struct{}{}
			s.kindNames = append(s.kindNames, kind)
		}
	}
}

// WithClock injects the time source used for audit timestamps.
func WithClock(now func() time.Time) Option {
	return func(s *Service) {
		if now != nil {
			s.now = now
		}
	}
}

// WithMaxInputBytes sets the maximum decoded tool input size. Values <= 0 are
// ignored.
func WithMaxInputBytes(maxBytes int) Option {
	return func(s *Service) {
		if maxBytes > 0 {
			s.maxInputBytes = maxBytes
		}
	}
}

// WithMaxListLimit sets the maximum number of runs or routines returned.
// Values <= 0 are ignored.
func WithMaxListLimit(limit int) Option {
	return func(s *Service) {
		if limit > 0 {
			s.maxListLimit = limit
		}
	}
}

// WithMaxKnowledgeLimit sets the maximum number of knowledge entries returned.
// Values <= 0 are ignored.
func WithMaxKnowledgeLimit(limit int) Option {
	return func(s *Service) {
		if limit > 0 {
			s.maxKnowledgeLimit = limit
		}
	}
}

// Service exposes the bounded control tools over injected dependencies.
// Operations are only reachable through Call or the tools returned by Tools;
// there is no direct delete or policy-bypass method.
type Service struct {
	store      RunStore
	authorizer Authorizer
	auditor    Auditor
	routines   RoutineScheduler
	usage      UsageReader
	knowledge  KnowledgeReader

	kinds     map[string]struct{}
	kindNames []string

	now               func() time.Time
	maxInputBytes     int
	maxListLimit      int
	maxKnowledgeLimit int

	tools  []Tool
	byName map[string]Tool
}

// NewService creates a control surface. A nil store leaves run tools
// unavailable until one is supplied by the embedding application; other tools
// depend on their own injected readers.
func NewService(store RunStore, opts ...Option) *Service {
	s := &Service{
		store:             store,
		kinds:             make(map[string]struct{}),
		now:               time.Now,
		maxInputBytes:     defaultMaxInputBytes,
		maxListLimit:      defaultMaxListLimit,
		maxKnowledgeLimit: defaultMaxKnowledgeLimit,
	}
	for _, opt := range opts {
		opt(s)
	}
	if s.now == nil {
		s.now = time.Now
	}
	s.tools = s.buildTools()
	s.byName = make(map[string]Tool, len(s.tools))
	for _, tool := range s.tools {
		s.byName[tool.Name()] = tool
	}
	return s
}

// Tools returns the bounded tool surface in stable order.
func (s *Service) Tools() []Tool {
	return append([]Tool(nil), s.tools...)
}

// Tool returns one tool by name.
func (s *Service) Tool(name string) (Tool, bool) {
	tool, ok := s.byName[name]
	return tool, ok
}

// Call invokes one tool and returns its typed result. Policy, audit and tenant
// checks are applied exactly as they are for registry execution.
func (s *Service) Call(ctx context.Context, name string, input json.RawMessage) (any, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	tool, ok := s.byName[name]
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrUnknownTool, name)
	}
	invokable, ok := tool.(invoker)
	if !ok {
		return nil, fmt.Errorf("%w: tool %q", ErrNotConfigured, name)
	}
	return invokable.invoke(ctx, input)
}

type invoker interface {
	invoke(ctx context.Context, input json.RawMessage) (any, error)
}

// toolFunc binds one action to its decoder, authorization projection and
// implementation. The central invoke method is the only path to a side effect.
type toolFunc[In any] struct {
	service     *Service
	action      Action
	description string
	schema      map[string]any
	mutating    bool
	decode      func(json.RawMessage, int) (In, error)
	authz       func(*In, string) AuthorizationRequest
	run         func(ctx context.Context, tenantID string, input *In) (any, error)
}

func (t *toolFunc[In]) Name() string           { return string(t.action) }
func (t *toolFunc[In]) Description() string    { return t.description }
func (t *toolFunc[In]) Schema() map[string]any { return t.schema }

// Execute implements the gateway tool registry contract.
func (t *toolFunc[In]) Execute(ctx context.Context, input json.RawMessage) (domain.ToolResult, error) {
	output, err := t.invoke(ctx, input)
	if err != nil {
		return domain.ToolResult{
			Output:  jsonutil.MarshalOrError(map[string]string{"error": err.Error()}),
			IsError: true,
		}, nil
	}
	raw, err := json.Marshal(output)
	if err != nil {
		return domain.ToolResult{
			Output:  jsonutil.MarshalOrError(map[string]string{"error": "failed to encode tool output"}),
			IsError: true,
		}, nil
	}
	return domain.ToolResult{Output: raw}, nil
}

func (t *toolFunc[In]) invoke(ctx context.Context, input json.RawMessage) (any, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	s := t.service
	tenantID := TenantFromContext(ctx)
	if err := validateTenantID(tenantID); err != nil {
		return nil, err
	}
	if t.mutating {
		if s.authorizer == nil {
			return nil, ErrPolicyRequired
		}
		if s.auditor == nil {
			return nil, ErrAuditRequired
		}
	}

	decoded, err := t.decode(input, s.maxInputBytes)
	if err != nil {
		req := &AuthorizationRequest{Action: t.action, TenantID: tenantID, Mutating: t.mutating}
		return nil, errors.Join(err, s.recordAudit(ctx, req, AuditFailed, err, nil))
	}

	req := t.authz(&decoded, tenantID)
	req.Action = t.action
	req.Mutating = t.mutating
	if req.TenantID == "" {
		req.TenantID = tenantID
	}
	if req.TenantID != tenantID {
		tenantErr := fmt.Errorf("%w: authorization tenant does not match caller", ErrTenantMismatch)
		auditReq := req
		auditReq.TenantID = tenantID
		return nil, errors.Join(tenantErr, s.recordAudit(ctx, &auditReq, AuditFailed, tenantErr, nil))
	}
	if err := s.authorize(ctx, &req); err != nil {
		return nil, errors.Join(err, s.recordAudit(ctx, &req, AuditDenied, err, nil))
	}
	if t.mutating {
		if err := s.recordAudit(ctx, &req, AuditAttempt, nil, nil); err != nil {
			return nil, err
		}
	}

	output, runErr := t.run(ctx, tenantID, &decoded)
	outcome := AuditSucceeded
	if runErr != nil {
		outcome = AuditFailed
	}
	auditErr := s.recordAudit(ctx, &req, outcome, runErr, output)
	return output, errors.Join(runErr, auditErr)
}

func (s *Service) authorize(ctx context.Context, req *AuthorizationRequest) error {
	if s.authorizer == nil {
		if req.Mutating {
			return ErrPolicyRequired
		}
		return nil
	}
	check := *req
	if err := s.authorizer.Authorize(ctx, &check); err != nil {
		if errors.Is(err, ErrPolicyDenied) {
			return err
		}
		return fmt.Errorf("%w: %w", ErrPolicyDenied, err)
	}
	return nil
}

type auditIDs interface {
	controlAuditIDs() (runID, routineID string)
}

func (s *Service) recordAudit(
	ctx context.Context,
	req *AuthorizationRequest,
	outcome AuditOutcome,
	cause error,
	result any,
) error {
	if s.auditor == nil {
		return nil
	}
	event := AuditEvent{
		Action:      req.Action,
		TenantID:    req.TenantID,
		RunID:       req.RunID,
		ParentRunID: req.RunID,
		WorkID:      req.WorkID,
		Resource:    req.Resource,
		Reason:      req.Reason,
		Mutating:    req.Mutating,
		Outcome:     outcome,
		At:          s.now().UTC(),
	}
	if ids, ok := result.(auditIDs); ok {
		runID, routineID := ids.controlAuditIDs()
		if runID != "" {
			event.RunID = runID
		}
		event.RoutineID = routineID
	}
	if event.RunID == event.ParentRunID {
		event.ParentRunID = ""
	}
	if cause != nil {
		event.Error = cause.Error()
		if len(event.Error) > 1024 {
			event.Error = event.Error[:1024]
		}
	}
	auditCtx := context.WithoutCancel(ctx)
	if err := s.auditor.Record(auditCtx, &event); err != nil {
		return fmt.Errorf("%w: %w", ErrAuditFailed, err)
	}
	return nil
}

func (s *Service) requireStore() (RunStore, error) {
	if s.store == nil {
		return nil, fmt.Errorf("%w: run store", ErrNotConfigured)
	}
	return s.store, nil
}

func (s *Service) requireRoutines() (RoutineScheduler, error) {
	if s.routines == nil {
		return nil, fmt.Errorf("%w: routine scheduler", ErrNotConfigured)
	}
	return s.routines, nil
}

func (s *Service) requireUsage() (UsageReader, error) {
	if s.usage == nil {
		return nil, fmt.Errorf("%w: usage reader", ErrNotConfigured)
	}
	return s.usage, nil
}

func (s *Service) requireKnowledge() (KnowledgeReader, error) {
	if s.knowledge == nil {
		return nil, fmt.Errorf("%w: knowledge reader", ErrNotConfigured)
	}
	return s.knowledge, nil
}

func (s *Service) validateRunKind(kind string) (string, error) {
	kind, err := validateKind(kind)
	if err != nil {
		return "", err
	}
	if err := validateReservedKind(kind); err != nil {
		return "", err
	}
	if _, ok := s.kinds[strings.ToLower(kind)]; !ok {
		return "", fmt.Errorf("%w: %q", ErrKindNotAllowed, kind)
	}
	return kind, nil
}

func (s *Service) startAttempts(requested int) (int, error) {
	if requested < 0 {
		return 0, fmt.Errorf("%w: max_attempts cannot be negative", ErrInvalidInput)
	}
	if requested == 0 {
		return defaultStartAttempts, nil
	}
	if requested > maxStartAttempts {
		return 0, fmt.Errorf("%w: max_attempts cannot exceed %d", ErrLimitExceeded, maxStartAttempts)
	}
	return requested, nil
}

func summarizeRun(item *run.Run) RunSummary {
	if item == nil {
		return RunSummary{}
	}
	return RunSummary{
		ID:           item.ID,
		WorkID:       item.WorkID,
		Kind:         item.Kind,
		Status:       item.Status,
		CheckpointID: item.CheckpointID,
		Attempts:     item.Attempts,
		MaxAttempts:  item.MaxAttempts,
		CostCents:    item.CostCents,
		CreatedAt:    item.CreatedAt,
		UpdatedAt:    item.UpdatedAt,
	}
}

func decodeStrict[In any](raw json.RawMessage, maxBytes int) (In, error) {
	var zero In
	if len(raw) > maxBytes {
		return zero, fmt.Errorf("%w: input exceeds %d bytes", ErrLimitExceeded, maxBytes)
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		raw = []byte("{}")
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	var decoded In
	if err := decoder.Decode(&decoded); err != nil {
		return zero, fmt.Errorf("%w: %w", ErrInvalidInput, err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return zero, fmt.Errorf("%w: trailing JSON data", ErrInvalidInput)
	}
	return decoded, nil
}
