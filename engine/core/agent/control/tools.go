package control

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/urupedev/arandu/v2/behavior/run"
)

func (s *Service) buildTools() []Tool {
	return []Tool{
		&toolFunc[ListRunsInput]{
			service:     s,
			action:      ActionListRuns,
			description: "List the caller tenant's runs with a bounded status filter and limit. Read-only.",
			schema: objectSchema(map[string]any{
				"work_id":  stringProperty("Optional work ID filter."),
				"kind":     stringProperty("Optional run kind filter."),
				"statuses": arrayProperty(enumProperty(runStatusNames(), "Run status values."), "Optional run status filter."),
				"limit":    integerProperty("Maximum runs to return. Defaults to 20 and is capped by the host.", 0),
			}),
			decode: decodeInput[ListRunsInput],
			authz: func(in *ListRunsInput, tenantID string) AuthorizationRequest {
				return AuthorizationRequest{TenantID: tenantID, WorkID: in.WorkID, Resource: in.Kind}
			},
			run: s.listRuns,
		},
		&toolFunc[StartRunInput]{
			service:     s,
			action:      ActionStartRun,
			mutating:    true,
			description: "Queue a new run of a host-allowed kind. This records intent only: it never executes shell commands, fetches URLs, approves, signs, files or deletes anything.",
			schema: objectSchema(map[string]any{
				"kind":            s.kindProperty(),
				"work_id":         stringProperty("Optional work ID for grouping related runs."),
				"input":           objectProperty("Opaque JSON object stored with the run. It is never executed; keys describing shell, URL, approval, signature or delete operations are rejected."),
				"idempotency_key": stringProperty("Optional key that makes retries return the original run."),
				"max_attempts":    integerProperty(fmt.Sprintf("Optional retry cap for the run worker. Zero uses the default of 1; values cannot exceed %d.", maxStartAttempts), maxStartAttempts),
			}, "kind"),
			decode: decodeInput[StartRunInput],
			authz: func(in *StartRunInput, tenantID string) AuthorizationRequest {
				return AuthorizationRequest{TenantID: tenantID, WorkID: in.WorkID, Resource: in.Kind}
			},
			run: s.startRun,
		},
		&toolFunc[FollowUpInput]{
			service:     s,
			action:      ActionFollowUpRun,
			mutating:    true,
			description: "Start a new run in the same work and kind as an existing run, recording a parent_run_id envelope. It does not steer, mutate or delete the parent.",
			schema: objectSchema(map[string]any{
				"run_id":          stringProperty("Parent run ID."),
				"instruction":     stringProperty("Follow-up instruction recorded in the new run input."),
				"payload":         objectProperty("Optional JSON object recorded alongside the instruction. Shell, URL, approval, signature and delete keys are rejected."),
				"idempotency_key": stringProperty("Optional key that makes retries return the original run."),
				"max_attempts":    integerProperty(fmt.Sprintf("Optional retry cap for the new run. Zero uses the default of 1; values cannot exceed %d.", maxStartAttempts), maxStartAttempts),
			}, "run_id", "instruction"),
			decode: decodeInput[FollowUpInput],
			authz: func(in *FollowUpInput, tenantID string) AuthorizationRequest {
				return AuthorizationRequest{TenantID: tenantID, RunID: in.RunID, Resource: "follow_up"}
			},
			run: s.followUp,
		},
		&toolFunc[CancelRunInput]{
			service:     s,
			action:      ActionCancelRun,
			mutating:    true,
			description: "Cancel a run. Idempotent and non-destructive: the run, its checkpoints and its event history are preserved. There is no delete operation.",
			schema: objectSchema(map[string]any{
				"run_id": stringProperty("Run to cancel."),
				"reason": stringProperty("Optional reason recorded in the audit event."),
			}, "run_id"),
			decode: decodeInput[CancelRunInput],
			authz: func(in *CancelRunInput, tenantID string) AuthorizationRequest {
				return AuthorizationRequest{TenantID: tenantID, RunID: in.RunID, Resource: "cancel", Reason: in.Reason}
			},
			run: s.cancelRun,
		},
		&toolFunc[ScheduleRoutineInput]{
			service:     s,
			action:      ActionScheduleRoutine,
			mutating:    true,
			description: "Schedule a bounded once, daily or weekly routine for a host-allowed run kind. It cannot schedule reserved kinds or payloads with shell, URL, approval, signature or delete operations.",
			schema: objectSchema(map[string]any{
				"name": stringProperty("Human-readable routine name."),
				"kind": s.kindProperty(),
				"schedule": objectSchema(map[string]any{
					"kind":        enumProperty([]string{string(ScheduleOnce), string(ScheduleDaily), string(ScheduleWeekly)}, "Schedule recurrence."),
					"at":          stringProperty("RFC 3339 instant for a once schedule."),
					"time_of_day": stringProperty("HH:MM for daily and weekly schedules."),
					"weekday":     integerProperty("0 (Sunday) through 6 (Saturday) for weekly schedules.", 6),
					"timezone":    stringProperty("IANA timezone. Defaults to UTC."),
				}, "kind"),
				"input":   objectProperty("Optional JSON object stored as the run input template. Never executed; forbidden operation keys are rejected."),
				"enabled": booleanProperty("Whether the routine is enabled. Defaults to true."),
			}, "name", "kind", "schedule"),
			decode: decodeInput[ScheduleRoutineInput],
			authz: func(in *ScheduleRoutineInput, tenantID string) AuthorizationRequest {
				return AuthorizationRequest{TenantID: tenantID, Resource: in.Kind}
			},
			run: s.scheduleRoutine,
		},
		&toolFunc[ListRoutinesInput]{
			service:     s,
			action:      ActionListRoutines,
			description: "List the caller tenant's routine definitions with a bounded limit. Read-only.",
			schema: objectSchema(map[string]any{
				"limit": integerProperty("Maximum routines to return. Defaults to 20 and is capped by the host.", 0),
			}),
			decode: decodeInput[ListRoutinesInput],
			authz: func(_ *ListRoutinesInput, tenantID string) AuthorizationRequest {
				return AuthorizationRequest{TenantID: tenantID, Resource: "routines"}
			},
			run: s.listRoutines,
		},
		&toolFunc[InspectUsageInput]{
			service:     s,
			action:      ActionInspectUsage,
			description: "Inspect token and cost usage plus context layers for one run or for the tenant when run_id is omitted. Read-only.",
			schema: objectSchema(map[string]any{
				"run_id": stringProperty("Optional run ID. Omit for tenant-wide usage."),
			}),
			decode: decodeInput[InspectUsageInput],
			authz: func(in *InspectUsageInput, tenantID string) AuthorizationRequest {
				return AuthorizationRequest{TenantID: tenantID, RunID: in.RunID, Resource: "usage"}
			},
			run: s.inspectUsage,
		},
		&toolFunc[ReadProjectKnowledgeInput]{
			service:     s,
			action:      ActionReadProjectKnowledge,
			description: "Read project knowledge entries for the caller tenant with a bounded query and limit. Read-only; it cannot write, approve, sign or file.",
			schema: objectSchema(map[string]any{
				"project_id": stringProperty("Project whose knowledge should be read."),
				"query":      stringProperty("Optional free-text query."),
				"limit":      integerProperty("Maximum entries to return. Defaults to 20 and is capped by the host.", 0),
			}, "project_id"),
			decode: decodeInput[ReadProjectKnowledgeInput],
			authz: func(in *ReadProjectKnowledgeInput, tenantID string) AuthorizationRequest {
				return AuthorizationRequest{TenantID: tenantID, Resource: in.ProjectID}
			},
			run: s.readProjectKnowledge,
		},
	}
}

func (s *Service) listRuns(ctx context.Context, tenantID string, in *ListRunsInput) (any, error) {
	store, err := s.requireStore()
	if err != nil {
		return nil, err
	}
	limit, err := normalizeLimit(in.Limit, defaultListLimit, s.maxListLimit)
	if err != nil {
		return nil, err
	}
	items, err := store.List(ctx, &run.ListOptions{
		TenantID: tenantID,
		WorkID:   in.WorkID,
		Kind:     in.Kind,
		Statuses: in.Statuses,
		Limit:    limit,
	})
	if err != nil {
		return nil, fmt.Errorf("list runs: %w", err)
	}
	if len(items) > limit {
		items = items[:limit]
	}
	summaries := make([]RunSummary, 0, len(items))
	for i := range items {
		if items[i].TenantID != tenantID {
			return nil, ErrTenantMismatch
		}
		summaries = append(summaries, summarizeRun(&items[i]))
	}
	return ListRunsResult{Runs: summaries}, nil
}

func (s *Service) startRun(ctx context.Context, tenantID string, in *StartRunInput) (any, error) {
	store, err := s.requireStore()
	if err != nil {
		return nil, err
	}
	kind, err := s.validateRunKind(in.Kind)
	if err != nil {
		return nil, err
	}
	if in.WorkID != "" {
		if workIDErr := validateID("work_id", in.WorkID); workIDErr != nil {
			return nil, workIDErr
		}
	}
	payload, err := validatePayload("input", in.Input, s.maxInputBytes)
	if err != nil {
		return nil, err
	}
	key, err := validateIdempotencyKey(in.IdempotencyKey)
	if err != nil {
		return nil, err
	}
	attempts, err := s.startAttempts(in.MaxAttempts)
	if err != nil {
		return nil, err
	}
	created, err := store.Create(ctx, &run.CreateRequest{
		IdempotencyKey: key,
		TenantID:       tenantID,
		WorkID:         in.WorkID,
		Kind:           kind,
		Input:          payload,
		MaxAttempts:    attempts,
	})
	if err != nil {
		return nil, fmt.Errorf("create run: %w", err)
	}
	if created.Run == nil || created.Run.ID == "" {
		return nil, fmt.Errorf("%w: run store returned no run", ErrInvalidResult)
	}
	if created.Run.TenantID != tenantID {
		return nil, ErrTenantMismatch
	}
	return &StartRunResult{Run: summarizeRun(created.Run), Created: created.Created}, nil
}

func (s *Service) followUp(ctx context.Context, tenantID string, in *FollowUpInput) (any, error) {
	store, err := s.requireStore()
	if err != nil {
		return nil, err
	}
	if runIDErr := validateID("run_id", in.RunID); runIDErr != nil {
		return nil, runIDErr
	}
	instruction, err := validateText("instruction", in.Instruction, maxInstructionBytes, true)
	if err != nil {
		return nil, err
	}
	payload, err := validatePayload("payload", in.Payload, s.maxInputBytes)
	if err != nil {
		return nil, err
	}
	key, err := validateIdempotencyKey(in.IdempotencyKey)
	if err != nil {
		return nil, err
	}
	attempts, err := s.startAttempts(in.MaxAttempts)
	if err != nil {
		return nil, err
	}

	parent, err := store.Get(ctx, tenantID, in.RunID)
	if err != nil {
		return nil, fmt.Errorf("get parent run: %w", err)
	}
	if parent == nil || parent.ID == "" {
		return nil, fmt.Errorf("%w: run store returned no parent run", ErrInvalidResult)
	}
	if parent.TenantID != tenantID {
		return nil, ErrTenantMismatch
	}
	kind, err := s.validateRunKind(parent.Kind)
	if err != nil {
		return nil, err
	}
	envelope, err := json.Marshal(followUpEnvelope{
		ParentRunID: parent.ID,
		Instruction: instruction,
		Payload:     payload,
	})
	if err != nil {
		return nil, fmt.Errorf("encode follow-up input: %w", err)
	}
	created, err := store.Create(ctx, &run.CreateRequest{
		IdempotencyKey: key,
		TenantID:       tenantID,
		WorkID:         parent.WorkID,
		Kind:           kind,
		Input:          envelope,
		MaxAttempts:    attempts,
	})
	if err != nil {
		return nil, fmt.Errorf("create follow-up run: %w", err)
	}
	if created.Run == nil || created.Run.ID == "" {
		return nil, fmt.Errorf("%w: run store returned no run", ErrInvalidResult)
	}
	if created.Run.TenantID != tenantID {
		return nil, ErrTenantMismatch
	}
	return &FollowUpResult{
		ParentRunID: parent.ID,
		Run:         summarizeRun(created.Run),
		Created:     created.Created,
	}, nil
}

type followUpEnvelope struct {
	ParentRunID string          `json:"parent_run_id"`
	Instruction string          `json:"instruction"`
	Payload     json.RawMessage `json:"payload,omitempty"`
}

func (s *Service) cancelRun(ctx context.Context, tenantID string, in *CancelRunInput) (any, error) {
	store, err := s.requireStore()
	if err != nil {
		return nil, err
	}
	if runIDErr := validateID("run_id", in.RunID); runIDErr != nil {
		return nil, runIDErr
	}
	reason, err := validateText("reason", in.Reason, maxReasonBytes, false)
	if err != nil {
		return nil, err
	}
	before, err := store.Get(ctx, tenantID, in.RunID)
	if err != nil {
		return nil, fmt.Errorf("get run: %w", err)
	}
	if before == nil || before.ID == "" {
		return nil, fmt.Errorf("%w: run store returned no run", ErrInvalidResult)
	}
	if before.TenantID != tenantID {
		return nil, ErrTenantMismatch
	}
	updated, err := store.Cancel(ctx, tenantID, in.RunID)
	if err != nil {
		return nil, fmt.Errorf("cancel run: %w", err)
	}
	if updated == nil || updated.ID != in.RunID {
		return nil, fmt.Errorf("%w: cancel returned no matching run", ErrInvalidResult)
	}
	if updated.TenantID != tenantID {
		return nil, ErrTenantMismatch
	}
	return &CancelRunResult{
		Run:             summarizeRun(updated),
		AlreadyCanceled: before.Status == run.StatusCanceled,
		Reason:          reason,
	}, nil
}

func (s *Service) scheduleRoutine(ctx context.Context, tenantID string, in *ScheduleRoutineInput) (any, error) {
	scheduler, err := s.requireRoutines()
	if err != nil {
		return nil, err
	}
	name, err := validateText("name", in.Name, maxRoutineNameBytes, true)
	if err != nil {
		return nil, err
	}
	kind, err := s.validateRunKind(in.Kind)
	if err != nil {
		return nil, err
	}
	schedule, err := normalizeSchedule(&in.Schedule)
	if err != nil {
		return nil, err
	}
	payload, err := validatePayload("input", in.Input, s.maxInputBytes)
	if err != nil {
		return nil, err
	}
	enabled := true
	if in.Enabled != nil {
		enabled = *in.Enabled
	}
	routine, err := scheduler.Schedule(ctx, &ScheduleRequest{
		TenantID: tenantID,
		Name:     name,
		Kind:     kind,
		Schedule: schedule,
		Input:    payload,
		Enabled:  enabled,
	})
	if err != nil {
		return nil, fmt.Errorf("schedule routine: %w", err)
	}
	if routine.TenantID != tenantID {
		return nil, ErrTenantMismatch
	}
	if routine.ID == "" {
		return nil, fmt.Errorf("%w: routine scheduler returned no id", ErrInvalidResult)
	}
	return &ScheduleRoutineResult{Routine: summarizeRoutine(&routine)}, nil
}

func (s *Service) listRoutines(ctx context.Context, tenantID string, in *ListRoutinesInput) (any, error) {
	scheduler, err := s.requireRoutines()
	if err != nil {
		return nil, err
	}
	limit, err := normalizeLimit(in.Limit, defaultListLimit, s.maxListLimit)
	if err != nil {
		return nil, err
	}
	items, err := scheduler.ListRoutines(ctx, ListRoutinesRequest{TenantID: tenantID, Limit: limit})
	if err != nil {
		return nil, fmt.Errorf("list routines: %w", err)
	}
	if len(items) > limit {
		items = items[:limit]
	}
	summaries := make([]RoutineSummary, 0, len(items))
	for i := range items {
		if items[i].TenantID != tenantID {
			return nil, ErrTenantMismatch
		}
		summaries = append(summaries, summarizeRoutine(&items[i]))
	}
	return ListRoutinesResult{Routines: summaries}, nil
}

func (s *Service) inspectUsage(ctx context.Context, tenantID string, in *InspectUsageInput) (any, error) {
	reader, err := s.requireUsage()
	if err != nil {
		return nil, err
	}
	if in.RunID != "" {
		if runIDErr := validateID("run_id", in.RunID); runIDErr != nil {
			return nil, runIDErr
		}
		store, storeErr := s.requireStore()
		if storeErr != nil {
			return nil, storeErr
		}
		item, getErr := store.Get(ctx, tenantID, in.RunID)
		if getErr != nil {
			return nil, fmt.Errorf("get run: %w", getErr)
		}
		if item == nil || item.ID == "" {
			return nil, fmt.Errorf("%w: run store returned no run", ErrInvalidResult)
		}
		if item.TenantID != tenantID {
			return nil, ErrTenantMismatch
		}
	}
	usage, err := reader.Usage(ctx, tenantID, in.RunID)
	if err != nil {
		return nil, fmt.Errorf("read usage: %w", err)
	}
	if usage.TenantID != tenantID {
		return nil, ErrTenantMismatch
	}
	if in.RunID != "" {
		if usage.RunID == "" {
			usage.RunID = in.RunID
		} else if usage.RunID != in.RunID {
			return nil, fmt.Errorf("%w: usage run id %q", ErrInvalidResult, usage.RunID)
		}
	}
	return usage, nil
}

func (s *Service) readProjectKnowledge(ctx context.Context, tenantID string, in *ReadProjectKnowledgeInput) (any, error) {
	reader, err := s.requireKnowledge()
	if err != nil {
		return nil, err
	}
	projectID := in.ProjectID
	if projectIDErr := validateID("project_id", projectID); projectIDErr != nil {
		return nil, projectIDErr
	}
	query, err := validateText("query", in.Query, maxQueryBytes, false)
	if err != nil {
		return nil, err
	}
	limit, err := normalizeLimit(in.Limit, defaultKnowledgeLimit, s.maxKnowledgeLimit)
	if err != nil {
		return nil, err
	}
	entries, err := reader.ReadProjectKnowledge(ctx, tenantID, KnowledgeQuery{
		ProjectID: projectID,
		Query:     query,
		Limit:     limit,
	})
	if err != nil {
		return nil, fmt.Errorf("read project knowledge: %w", err)
	}
	if len(entries) > limit {
		entries = entries[:limit]
	}
	if entries == nil {
		entries = []KnowledgeEntry{}
	}
	for i := range entries {
		if entries[i].TenantID != tenantID {
			return nil, ErrTenantMismatch
		}
		if entries[i].ProjectID != projectID {
			return nil, fmt.Errorf("%w: knowledge project %q", ErrInvalidResult, entries[i].ProjectID)
		}
	}
	return ReadProjectKnowledgeResult{Entries: entries}, nil
}

func decodeInput[In any](raw json.RawMessage, maxBytes int) (In, error) {
	return decodeStrict[In](raw, maxBytes)
}

func (s *Service) kindProperty() map[string]any {
	if len(s.kindNames) == 0 {
		return stringProperty("Host-allowed run kind. No kinds are configured, so every value is denied.")
	}
	return enumProperty(s.kindNames, "Host-allowed run kind.")
}

func runStatusNames() []string {
	return []string{
		string(run.StatusQueued),
		string(run.StatusRunning),
		string(run.StatusWaiting),
		string(run.StatusBlocked),
		string(run.StatusDone),
		string(run.StatusFailed),
		string(run.StatusCanceled),
		string(run.StatusExpired),
	}
}

func objectSchema(properties map[string]any, required ...string) map[string]any {
	schema := map[string]any{
		"type":                 "object",
		"properties":           properties,
		"additionalProperties": false,
	}
	if len(required) > 0 {
		schema["required"] = required
	}
	return schema
}

func stringProperty(description string) map[string]any {
	return map[string]any{"type": "string", "description": description}
}

func enumProperty(values []string, description string) map[string]any {
	return map[string]any{
		"type":        "string",
		"description": description,
		"enum":        append([]string(nil), values...),
	}
}

func integerProperty(description string, maximum int) map[string]any {
	property := map[string]any{
		"type":        "integer",
		"description": description,
		"minimum":     0,
	}
	if maximum > 0 {
		property["maximum"] = maximum
	}
	return property
}

func booleanProperty(description string) map[string]any {
	return map[string]any{"type": "boolean", "description": description}
}

func objectProperty(description string) map[string]any {
	return map[string]any{
		"type":                 "object",
		"description":          description,
		"additionalProperties": true,
	}
}

func arrayProperty(items map[string]any, description string) map[string]any {
	return map[string]any{
		"type":        "array",
		"description": description,
		"items":       items,
	}
}
