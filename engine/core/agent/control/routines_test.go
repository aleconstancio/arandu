package control_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/urupedev/arandu/v2/engine/core/agent/control"
)

func TestRoutineSchedulingAndValidation(t *testing.T) {
	var tick int
	routines := control.NewMemoryRoutines(control.WithRoutineClock(func() time.Time {
		tick++
		return time.Date(2026, 11, 8, 12, 0, tick, 0, time.UTC)
	}))
	h := newHarness(t, control.WithRoutineScheduler(routines))

	onceAt := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	once := callOK[*control.ScheduleRoutineResult](t, h.service, tenantA, control.ToolScheduleRoutine, control.ScheduleRoutineInput{
		Name: "release",
		Kind: "agent",
		Schedule: control.RoutineSchedule{
			Kind: control.ScheduleOnce,
			At:   onceAt,
		},
	})
	if !once.Routine.Enabled {
		t.Fatal("routine should default to enabled")
	}
	if !once.Routine.Schedule.At.Equal(onceAt) || once.Routine.Schedule.Timezone != "UTC" {
		t.Fatalf("once schedule = %+v", once.Routine.Schedule)
	}

	daily := callOK[*control.ScheduleRoutineResult](t, h.service, tenantA, control.ToolScheduleRoutine, control.ScheduleRoutineInput{
		Name: "daily",
		Kind: "agent",
		Schedule: control.RoutineSchedule{
			Kind:      control.ScheduleDaily,
			TimeOfDay: "9:05",
		},
		Input: json.RawMessage(`{"topic":"news"}`),
	})
	if daily.Routine.Schedule.TimeOfDay != "09:05" || daily.Routine.Schedule.Timezone != "UTC" {
		t.Fatalf("daily schedule = %+v", daily.Routine.Schedule)
	}

	disabled := false
	weekly := callOK[*control.ScheduleRoutineResult](t, h.service, tenantA, control.ToolScheduleRoutine, control.ScheduleRoutineInput{
		Name: "weekly",
		Kind: "agent",
		Schedule: control.RoutineSchedule{
			Kind:      control.ScheduleWeekly,
			TimeOfDay: "07:30",
			Weekday:   int(time.Monday),
			Timezone:  "UTC",
		},
		Enabled: &disabled,
	})
	if weekly.Routine.Enabled {
		t.Fatal("routine should be disabled")
	}
	if weekly.Routine.Schedule.Weekday != int(time.Monday) {
		t.Fatalf("weekly schedule = %+v", weekly.Routine.Schedule)
	}

	listed := callOK[control.ListRoutinesResult](t, h.service, tenantA, control.ToolListRoutines, control.ListRoutinesInput{})
	if len(listed.Routines) != 3 {
		t.Fatalf("routines = %d, want 3", len(listed.Routines))
	}
	if listed.Routines[0].ID != once.Routine.ID ||
		listed.Routines[1].ID != daily.Routine.ID ||
		listed.Routines[2].ID != weekly.Routine.ID {
		t.Fatalf("routine order = %+v", listed.Routines)
	}
	if listed.Routines[1].Schedule.TimeOfDay != "09:05" {
		t.Fatalf("stored daily schedule = %+v", listed.Routines[1].Schedule)
	}

	limited := callOK[control.ListRoutinesResult](t, h.service, tenantA, control.ToolListRoutines, control.ListRoutinesInput{Limit: 1})
	if len(limited.Routines) != 1 || limited.Routines[0].ID != once.Routine.ID {
		t.Fatalf("limited routines = %+v", limited.Routines)
	}

	valid := control.ScheduleRoutineInput{
		Name: "invalid",
		Kind: "agent",
		Schedule: control.RoutineSchedule{
			Kind:      control.ScheduleDaily,
			TimeOfDay: "09:00",
		},
	}
	invalidSchedules := map[string]control.RoutineSchedule{
		"once without at":    {Kind: control.ScheduleOnce},
		"once with time":     {Kind: control.ScheduleOnce, At: onceAt, TimeOfDay: "09:00"},
		"daily without time": {Kind: control.ScheduleDaily},
		"daily with at":      {Kind: control.ScheduleDaily, At: onceAt, TimeOfDay: "09:00"},
		"weekly bad weekday": {Kind: control.ScheduleWeekly, TimeOfDay: "09:00", Weekday: 9},
		"unknown kind":       {Kind: ScheduleKind("cron")},
		"bad timezone":       {Kind: control.ScheduleDaily, TimeOfDay: "09:00", Timezone: "Mars/Olympus"},
		"bad time of day":    {Kind: control.ScheduleDaily, TimeOfDay: "09:60"},
		"not a time of day":  {Kind: control.ScheduleDaily, TimeOfDay: "morning"},
	}
	for name, schedule := range invalidSchedules {
		input := valid
		input.Schedule = schedule
		if err := callErr(t, h.service, tenantA, control.ToolScheduleRoutine, input); !errors.Is(err, control.ErrInvalidSchedule) {
			t.Fatalf("%s error = %v, want ErrInvalidSchedule", name, err)
		}
	}

	base := valid
	base.Name = ""
	if err := callErr(t, h.service, tenantA, control.ToolScheduleRoutine, base); !errors.Is(err, control.ErrInvalidInput) {
		t.Fatalf("empty name error = %v", err)
	}
	base = valid
	base.Kind = "unknown"
	if err := callErr(t, h.service, tenantA, control.ToolScheduleRoutine, base); !errors.Is(err, control.ErrKindNotAllowed) {
		t.Fatalf("kind error = %v", err)
	}
	base = valid
	base.Kind = "approve"
	if err := callErr(t, h.service, tenantA, control.ToolScheduleRoutine, base); !errors.Is(err, control.ErrReservedKind) {
		t.Fatalf("reserved kind error = %v", err)
	}
	base = valid
	base.Input = json.RawMessage(`["not","an","object"]`)
	if err := callErr(t, h.service, tenantA, control.ToolScheduleRoutine, base); !errors.Is(err, control.ErrInvalidInput) {
		t.Fatalf("array input error = %v", err)
	}
}

func TestMemoryRoutinesValidation(t *testing.T) {
	routines := control.NewMemoryRoutines()
	valid := control.ScheduleRequest{
		TenantID: tenantA,
		Name:     "valid",
		Kind:     "agent",
		Schedule: control.RoutineSchedule{Kind: control.ScheduleDaily, TimeOfDay: "09:00"},
		Enabled:  true,
	}

	if _, err := routines.Schedule(context.Background(), &control.ScheduleRequest{}); !errors.Is(err, control.ErrTenantRequired) {
		t.Fatalf("empty tenant error = %v", err)
	}
	bad := valid
	bad.Kind = "approve"
	if _, err := routines.Schedule(context.Background(), &bad); !errors.Is(err, control.ErrReservedKind) {
		t.Fatalf("reserved kind error = %v", err)
	}
	bad = valid
	bad.Input = json.RawMessage(`{"shell":"whoami"}`)
	if _, err := routines.Schedule(context.Background(), &bad); !errors.Is(err, control.ErrForbiddenPayload) {
		t.Fatalf("forbidden payload error = %v", err)
	}
	if _, err := routines.Schedule(context.Background(), &valid); err != nil {
		t.Fatalf("valid schedule: %v", err)
	}
	if _, err := routines.ListRoutines(context.Background(), control.ListRoutinesRequest{
		TenantID: tenantA,
		Limit:    -1,
	}); !errors.Is(err, control.ErrInvalidInput) {
		t.Fatalf("negative limit error = %v", err)
	}
}

// ScheduleKind is a local alias so the invalid schedule table reads without
// another conversion at each entry.
type ScheduleKind = control.ScheduleKind
