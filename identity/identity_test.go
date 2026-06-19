/*
 * Copyright (c) 2026 Maze Project
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package identity

import (
	"testing"
	"time"
)

func TestProjectRefuteRemovesPriorStance(t *testing.T) {
	now := time.Date(2026, 5, 6, 12, 0, 0, 0, time.UTC)

	projection := Project(
		"user-1",
		"Ada",
		[]StanceEvent{
			{
				ParticipantID: "user-1",
				Topic:         "livre arbitrio",
				Position:      "defende compatibilismo",
				Action:        ActionRefute,
				EvidenceType:  EvidenceArgument,
				Confidence:    0.9,
				Validated:     true,
				CreatedAt:     now.Add(-1 * time.Hour),
			},
			{
				ParticipantID: "user-1",
				Topic:         "livre arbitrio",
				Position:      "defende libertarianismo",
				Action:        ActionAdd,
				EvidenceType:  EvidenceExplicitClaim,
				Confidence:    0.95,
				Validated:     true,
				CreatedAt:     now.Add(-24 * time.Hour),
			},
		},
		nil,
		now,
	)

	if len(projection.ActiveStances) != 0 {
		t.Fatalf("expected refutation to clear active stances, got %+v", projection.ActiveStances)
	}
}

func TestProjectUsesBehaviorForLastSeen(t *testing.T) {
	now := time.Date(2026, 5, 6, 12, 0, 0, 0, time.UTC)
	seenAt := now.Add(-2 * time.Hour)

	projection := Project(
		"user-2",
		"Bruno",
		nil,
		[]BehaviorEvent{
			{
				ParticipantID:   "user-2",
				Archetype:       "analitico",
				RhetoricalStyle: "socratico",
				Status:          "approved",
				CreatedAt:       seenAt,
			},
		},
		now,
	)

	if !projection.LastSeenAt.Equal(seenAt) {
		t.Fatalf("expected LastSeenAt=%s, got %s", seenAt, projection.LastSeenAt)
	}
}

func TestProjectWithNoEvents(t *testing.T) {
	now := time.Now()
	proj := Project("p1", "Alice", nil, nil, now, DefaultProjectionConfig())
	if proj.AuthorID != "p1" {
		t.Fatalf("expected p1, got %s", proj.AuthorID)
	}
	if len(proj.ActiveStances) != 0 {
		t.Fatalf("expected 0 active stances, got %d", len(proj.ActiveStances))
	}
}

func TestProjectWithSingleStance(t *testing.T) {
	now := time.Now()
	stances := []StanceEvent{
		{Topic: "AI", Position: "positive", Action: ActionAdd, Confidence: 0.9, CreatedAt: now, EvidenceType: EvidenceExplicitClaim},
	}
	proj := Project("p1", "Alice", stances, nil, now, DefaultProjectionConfig())
	if len(proj.ActiveStances) != 1 {
		t.Fatalf("expected 1 active stance, got %d", len(proj.ActiveStances))
	}
	if proj.ActiveStances[0].Position != "positive" {
		t.Fatalf("expected positive, got %s", proj.ActiveStances[0].Position)
	}
}

func TestProjectRefuteClearsStance(t *testing.T) {
	now := time.Now()
	stances := []StanceEvent{
		{Topic: "AI", Position: "positive", Action: ActionAdd, Confidence: 0.8, CreatedAt: now.Add(-time.Hour), EvidenceType: EvidenceExplicitClaim},
		{Topic: "AI", Position: "", Action: ActionRefute, Confidence: 1.0, CreatedAt: now, EvidenceType: EvidenceExplicitClaim},
	}
	proj := Project("p1", "Alice", stances, nil, now, DefaultProjectionConfig())
	if len(proj.ActiveStances) != 0 {
		t.Fatalf("expected 0 active stances after refute, got %d", len(proj.ActiveStances))
	}
}

func TestProjectUpdateExistingStance(t *testing.T) {
	now := time.Now()
	stances := []StanceEvent{
		{Topic: "AI", Position: "positive", Action: ActionAdd, Confidence: 0.8, CreatedAt: now.Add(-2 * time.Hour), EvidenceType: EvidenceExplicitClaim},
		{Topic: "AI", Position: "cautious", Action: ActionUpdate, Confidence: 0.6, CreatedAt: now, EvidenceType: EvidenceExplicitClaim},
	}
	proj := Project("p1", "Alice", stances, nil, now, DefaultProjectionConfig())
	if len(proj.ActiveStances) != 1 {
		t.Fatalf("expected 1 active stance, got %d", len(proj.ActiveStances))
	}
	if proj.ActiveStances[0].Position != "cautious" {
		t.Fatalf("expected cautious, got %s", proj.ActiveStances[0].Position)
	}
}

func TestProjectStanceConfidenceDecay(t *testing.T) {
	now := time.Now()
	halfLife := 24 * time.Hour
	config := DefaultProjectionConfig()
	config.DecayHalfLife = halfLife
	config.MinConfidence = 0.1

	stances := []StanceEvent{
		{Topic: "AI", Position: "positive", Action: ActionAdd, Confidence: 0.8, CreatedAt: now.Add(-48 * time.Hour), EvidenceType: EvidenceExplicitClaim},
	}
	proj := Project("p1", "Alice", stances, nil, now, config)
	if len(proj.ActiveStances) != 1 {
		t.Fatalf("expected 1 active stance, got %d", len(proj.ActiveStances))
	}
	if proj.ActiveStances[0].Confidence >= 0.8 {
		t.Fatal("expected confidence to decay below initial 0.8")
	}
	// After 48h with 24h half-life: 0.8 * 0.5^2 = 0.2
	if proj.ActiveStances[0].Confidence > 0.25 {
		t.Fatalf("expected confidence around 0.2, got %f", proj.ActiveStances[0].Confidence)
	}
}

func TestProjectWithSarcasmEvidence(t *testing.T) {
	now := time.Now()
	stances := []StanceEvent{
		{Topic: "Politics", Position: "negative", Action: ActionAdd, Confidence: 0.9, CreatedAt: now, EvidenceType: EvidenceSarcasm},
	}
	proj := Project("p1", "Alice", stances, nil, now, DefaultProjectionConfig())
	// Sarcasm evidence is skipped (zero weight), so no active stance
	if len(proj.ActiveStances) != 0 {
		t.Fatalf("expected 0 active stances (sarcasm excluded), got %d", len(proj.ActiveStances))
	}
}

func TestProjectMultipleTopics(t *testing.T) {
	now := time.Now()
	stances := []StanceEvent{
		{Topic: "AI", Position: "positive", Action: ActionAdd, Confidence: 0.8, CreatedAt: now.Add(-time.Hour), EvidenceType: EvidenceExplicitClaim},
		{Topic: "Privacy", Position: "concerned", Action: ActionAdd, Confidence: 0.7, CreatedAt: now, EvidenceType: EvidenceExplicitClaim},
		{Topic: "AI", Position: "cautious", Action: ActionUpdate, Confidence: 0.6, CreatedAt: now, EvidenceType: EvidenceExplicitClaim},
	}
	proj := Project("p1", "Alice", stances, nil, now, DefaultProjectionConfig())
	if len(proj.ActiveStances) != 2 {
		t.Fatalf("expected 2 topics, got %d", len(proj.ActiveStances))
	}
}

func TestProjectWithBehaviorEvents(t *testing.T) {
	now := time.Now()
	behaviors := []BehaviorEvent{
		{Archetype: "analyst", RhetoricalStyle: "analytical", Status: "approved", CreatedAt: now.Add(-time.Hour)},
	}
	proj := Project("p1", "Alice", nil, behaviors, now, DefaultProjectionConfig())
	if proj.LastSeenAt.IsZero() {
		t.Fatal("expected LastSeenAt to be set from behavior events")
	}
	if proj.Archetype == "" {
		t.Fatal("expected archetype to be set")
	}
}

func TestProjectMultipleConfigurations(t *testing.T) {
	now := time.Now()
	stances := []StanceEvent{
		{Topic: "Test", Position: "positive", Action: ActionAdd, Confidence: 0.5, CreatedAt: now, EvidenceType: EvidenceExplicitClaim},
	}

	t.Run("default config", func(t *testing.T) {
		proj := Project("p1", "Alice", stances, nil, now)
		if proj.AuthorID != "p1" {
			t.Fatalf("expected p1")
		}
	})

	t.Run("custom config", func(t *testing.T) {
		cfg := DefaultProjectionConfig()
		cfg.DecayHalfLife = 48 * time.Hour
		proj := Project("p1", "Alice", stances, nil, now, cfg)
		if proj.AuthorID != "p1" {
			t.Fatalf("expected p1")
		}
	})
}
