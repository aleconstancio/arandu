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
