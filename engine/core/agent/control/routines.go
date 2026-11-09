package control

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ScheduleKind identifies how a routine recurs. Cron expressions are not part
// of this bounded contract; a host that needs cron can implement
// RoutineScheduler with its own parser.
type ScheduleKind string

const (
	// ScheduleOnce runs at one absolute instant.
	ScheduleOnce ScheduleKind = "once"
	// ScheduleDaily runs every day at TimeOfDay in Timezone.
	ScheduleDaily ScheduleKind = "daily"
	// ScheduleWeekly runs every Weekday at TimeOfDay in Timezone.
	ScheduleWeekly ScheduleKind = "weekly"
)

// Valid reports whether k is a defined schedule kind.
func (k ScheduleKind) Valid() bool {
	switch k {
	case ScheduleOnce, ScheduleDaily, ScheduleWeekly:
		return true
	default:
		return false
	}
}

// RoutineSchedule describes when a routine runs. TimeOfDay is "HH:MM" for
// daily and weekly schedules. Weekday is 0 (Sunday) through 6 (Saturday).
// Timezone is an IANA name and defaults to UTC.
type RoutineSchedule struct {
	Kind      ScheduleKind `json:"kind"`
	At        time.Time    `json:"at,omitempty"`
	TimeOfDay string       `json:"time_of_day,omitempty"`
	Weekday   int          `json:"weekday,omitempty"`
	Timezone  string       `json:"timezone,omitempty"`
}

// Routine is a stored schedule definition. Input is stored opaque; hosts may
// use it as the template for the run they create when the routine fires.
type Routine struct {
	ID        string          `json:"id"`
	TenantID  string          `json:"-"` // set by the scheduler; checked by control
	Name      string          `json:"name"`
	Kind      string          `json:"kind"`
	Schedule  RoutineSchedule `json:"schedule"`
	Input     json.RawMessage `json:"input,omitempty"`
	Enabled   bool            `json:"enabled"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// RoutineSummary is the bounded view returned to the model.
type RoutineSummary struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Kind      string          `json:"kind"`
	Schedule  RoutineSchedule `json:"schedule"`
	Enabled   bool            `json:"enabled"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// ScheduleRequest creates or replaces a routine definition. The scheduler owns
// persistence and firing; control only validates and records the intent.
type ScheduleRequest struct {
	TenantID string
	Name     string
	Kind     string
	Schedule RoutineSchedule
	Input    json.RawMessage
	Enabled  bool
}

// ListRoutinesRequest filters a tenant's routines. A zero Limit returns all
// matches for a direct scheduler call; control always supplies a bound.
type ListRoutinesRequest struct {
	TenantID string
	Limit    int
}

// RoutineScheduler persists routine definitions and reports them. It must scope
// every operation by tenant.
type RoutineScheduler interface {
	Schedule(ctx context.Context, req *ScheduleRequest) (Routine, error)
	ListRoutines(ctx context.Context, req ListRoutinesRequest) ([]Routine, error)
}

// ScheduleRoutineInput creates a routine definition. TenantID is absent by
// design; the tenant comes from the execution context.
type ScheduleRoutineInput struct {
	Name     string          `json:"name"`
	Kind     string          `json:"kind"`
	Schedule RoutineSchedule `json:"schedule"`
	Input    json.RawMessage `json:"input,omitempty"`
	Enabled  *bool           `json:"enabled,omitempty"`
}

// ScheduleRoutineResult reports the stored definition.
type ScheduleRoutineResult struct {
	Routine RoutineSummary `json:"routine"`
}

func (r *ScheduleRoutineResult) controlAuditIDs() (runID, routineID string) { return "", r.Routine.ID }

// ListRoutinesInput bounds the routine list.
type ListRoutinesInput struct {
	Limit int `json:"limit,omitempty"`
}

// ListRoutinesResult is the bounded routine list.
type ListRoutinesResult struct {
	Routines []RoutineSummary `json:"routines"`
}

// MemoryRoutines is a tenant-scoped in-memory RoutineScheduler reference
// implementation. It stores definitions and never fires them: a host worker
// owns due calculation and execution.
type MemoryRoutines struct {
	mu       sync.RWMutex
	now      func() time.Time
	routines map[string]*Routine
}

// RoutineOption configures MemoryRoutines.
type RoutineOption func(*MemoryRoutines)

// WithRoutineClock injects the time source used for routine timestamps.
func WithRoutineClock(now func() time.Time) RoutineOption {
	return func(m *MemoryRoutines) {
		if now != nil {
			m.now = now
		}
	}
}

// NewMemoryRoutines creates an empty definition store.
func NewMemoryRoutines(opts ...RoutineOption) *MemoryRoutines {
	m := &MemoryRoutines{
		now:      time.Now,
		routines: make(map[string]*Routine),
	}
	for _, opt := range opts {
		opt(m)
	}
	if m.now == nil {
		m.now = time.Now
	}
	return m
}

// Schedule implements RoutineScheduler.
func (m *MemoryRoutines) Schedule(_ context.Context, req *ScheduleRequest) (Routine, error) {
	if req == nil {
		return Routine{}, fmt.Errorf("%w: schedule request is required", ErrInvalidInput)
	}
	if err := validateTenantID(req.TenantID); err != nil {
		return Routine{}, err
	}
	name, err := validateText("routine name", req.Name, maxRoutineNameBytes, true)
	if err != nil {
		return Routine{}, err
	}
	kind, err := validateKind(req.Kind)
	if err != nil {
		return Routine{}, err
	}
	if reservedErr := validateReservedKind(kind); reservedErr != nil {
		return Routine{}, reservedErr
	}
	schedule := req.Schedule
	schedule, err = normalizeSchedule(&schedule)
	if err != nil {
		return Routine{}, err
	}
	input, err := validatePayload("input", req.Input, defaultMaxInputBytes)
	if err != nil {
		return Routine{}, err
	}
	id, err := newRoutineID()
	if err != nil {
		return Routine{}, err
	}
	now := m.now().UTC()
	routine := Routine{
		ID:        id,
		TenantID:  req.TenantID,
		Name:      name,
		Kind:      kind,
		Schedule:  schedule,
		Input:     input,
		Enabled:   req.Enabled,
		CreatedAt: now,
		UpdatedAt: now,
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	stored := routine
	m.routines[req.TenantID+"\x00"+id] = &stored
	return cloneRoutine(&stored), nil
}

// ListRoutines implements RoutineScheduler.
func (m *MemoryRoutines) ListRoutines(_ context.Context, req ListRoutinesRequest) ([]Routine, error) {
	if err := validateTenantID(req.TenantID); err != nil {
		return nil, err
	}
	if req.Limit < 0 {
		return nil, fmt.Errorf("%w: limit cannot be negative", ErrInvalidInput)
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	routines := make([]Routine, 0, len(m.routines))
	for _, routine := range m.routines {
		if routine.TenantID != req.TenantID {
			continue
		}
		routines = append(routines, cloneRoutine(routine))
	}
	sort.Slice(routines, func(i, j int) bool {
		if !routines[i].CreatedAt.Equal(routines[j].CreatedAt) {
			return routines[i].CreatedAt.Before(routines[j].CreatedAt)
		}
		return routines[i].ID < routines[j].ID
	})
	if req.Limit > 0 && len(routines) > req.Limit {
		routines = routines[:req.Limit]
	}
	return routines, nil
}

var _ RoutineScheduler = (*MemoryRoutines)(nil)

func newRoutineID() (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", fmt.Errorf("generate routine id: %w", err)
	}
	return "routine_" + hex.EncodeToString(raw[:]), nil
}

func cloneRoutine(routine *Routine) Routine {
	out := *routine
	if routine.Input != nil {
		out.Input = append(json.RawMessage(nil), routine.Input...)
	}
	return out
}

func summarizeRoutine(routine *Routine) RoutineSummary {
	return RoutineSummary{
		ID:        routine.ID,
		Name:      routine.Name,
		Kind:      routine.Kind,
		Schedule:  routine.Schedule,
		Enabled:   routine.Enabled,
		CreatedAt: routine.CreatedAt,
		UpdatedAt: routine.UpdatedAt,
	}
}

func normalizeSchedule(schedule *RoutineSchedule) (RoutineSchedule, error) {
	schedule.Kind = ScheduleKind(strings.ToLower(strings.TrimSpace(string(schedule.Kind))))
	if !schedule.Kind.Valid() {
		return RoutineSchedule{}, fmt.Errorf("%w: kind %q", ErrInvalidSchedule, schedule.Kind)
	}
	schedule.TimeOfDay = strings.TrimSpace(schedule.TimeOfDay)
	schedule.Timezone = strings.TrimSpace(schedule.Timezone)
	if schedule.Timezone == "" {
		schedule.Timezone = "UTC"
	}
	if _, err := time.LoadLocation(schedule.Timezone); err != nil {
		return RoutineSchedule{}, fmt.Errorf("%w: timezone %q: %w", ErrInvalidSchedule, schedule.Timezone, err)
	}
	if !schedule.At.IsZero() {
		schedule.At = schedule.At.UTC()
	}

	switch schedule.Kind {
	case ScheduleOnce:
		if schedule.At.IsZero() {
			return RoutineSchedule{}, fmt.Errorf("%w: once schedule requires at", ErrInvalidSchedule)
		}
		if schedule.TimeOfDay != "" || schedule.Weekday != 0 {
			return RoutineSchedule{}, fmt.Errorf("%w: once schedule accepts only at and timezone", ErrInvalidSchedule)
		}
	case ScheduleDaily:
		if !schedule.At.IsZero() || schedule.Weekday != 0 {
			return RoutineSchedule{}, fmt.Errorf("%w: daily schedule accepts only time_of_day and timezone", ErrInvalidSchedule)
		}
		normalized, err := normalizeTimeOfDay(schedule.TimeOfDay)
		if err != nil {
			return RoutineSchedule{}, err
		}
		schedule.TimeOfDay = normalized
	case ScheduleWeekly:
		if !schedule.At.IsZero() {
			return RoutineSchedule{}, fmt.Errorf("%w: weekly schedule accepts only weekday, time_of_day and timezone", ErrInvalidSchedule)
		}
		if schedule.Weekday < int(time.Sunday) || schedule.Weekday > int(time.Saturday) {
			return RoutineSchedule{}, fmt.Errorf("%w: weekday %d is out of range", ErrInvalidSchedule, schedule.Weekday)
		}
		normalized, err := normalizeTimeOfDay(schedule.TimeOfDay)
		if err != nil {
			return RoutineSchedule{}, err
		}
		schedule.TimeOfDay = normalized
	}
	return *schedule, nil
}

func normalizeTimeOfDay(value string) (string, error) {
	parts := strings.Split(value, ":")
	if len(parts) != 2 {
		return "", fmt.Errorf("%w: time_of_day must be HH:MM", ErrInvalidSchedule)
	}
	hour, err := strconv.Atoi(parts[0])
	if err != nil {
		return "", fmt.Errorf("%w: time_of_day must be HH:MM", ErrInvalidSchedule)
	}
	minute, err := strconv.Atoi(parts[1])
	if err != nil {
		return "", fmt.Errorf("%w: time_of_day must be HH:MM", ErrInvalidSchedule)
	}
	if hour < 0 || hour > 23 || minute < 0 || minute > 59 {
		return "", fmt.Errorf("%w: time_of_day is out of range", ErrInvalidSchedule)
	}
	return fmt.Sprintf("%02d:%02d", hour, minute), nil
}
