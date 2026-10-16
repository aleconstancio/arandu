package session

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestMemoryStore_CreateAndGet(t *testing.T) {
	store := NewMemoryStore()
	ctx := context.Background()

	sess, err := store.Create(ctx, "organization-1")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if sess.ID == "" {
		t.Fatal("expected non-empty session ID")
	}
	if sess.OrganizationID != "organization-1" {
		t.Errorf("OrganizationID: got %q, want %q", sess.OrganizationID, "organization-1")
	}
	if sess.Status != StatusActive {
		t.Errorf("Status: got %q, want %q", sess.Status, StatusActive)
	}

	got, err := store.Get(ctx, "organization-1", sess.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.ID != sess.ID {
		t.Errorf("ID: got %q, want %q", got.ID, sess.ID)
	}
}

func TestMemoryStore_GetNotFound(t *testing.T) {
	store := NewMemoryStore()
	ctx := context.Background()

	_, err := store.Get(ctx, "organization-1", "nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent session")
	}
}

func TestMemoryStore_List(t *testing.T) {
	store := NewMemoryStore()
	ctx := context.Background()

	s1, _ := store.Create(ctx, "organization-1")
	s2, _ := store.Create(ctx, "organization-1")
	store.Create(ctx, "organization-2")

	sessions, err := store.List(ctx, "organization-1")
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(sessions) != 2 {
		t.Errorf("expected 2 sessions, got %d", len(sessions))
	}

	found1, found2 := false, false
	for _, s := range sessions {
		if s.ID == s1.ID {
			found1 = true
		}
		if s.ID == s2.ID {
			found2 = true
		}
	}
	if !found1 || !found2 {
		t.Error("List did not return all sessions for organization")
	}
}

func TestMemoryStore_AddTurn(t *testing.T) {
	store := NewMemoryStore()
	ctx := context.Background()

	sess, _ := store.Create(ctx, "organization-1")
	turn := Turn{
		Role:    "user",
		Content: "Hello",
	}

	err := store.AddTurn(ctx, "organization-1", sess.ID, turn, 0)
	if err != nil {
		t.Fatalf("AddTurn: %v", err)
	}

	got, _ := store.Get(ctx, "organization-1", sess.ID)
	if len(got.Turns) != 1 {
		t.Fatalf("expected 1 turn, got %d", len(got.Turns))
	}
	if got.Turns[0].Content != "Hello" {
		t.Errorf("turn content: got %q, want %q", got.Turns[0].Content, "Hello")
	}
}

func TestMemoryStore_Delete(t *testing.T) {
	store := NewMemoryStore()
	ctx := context.Background()

	sess, _ := store.Create(ctx, "organization-1")
	err := store.Delete(ctx, "organization-1", sess.ID)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}

	_, err = store.Get(ctx, "organization-1", sess.ID)
	if err == nil {
		t.Fatal("expected error after delete")
	}
}

func TestMemoryStore_UpdateStatus(t *testing.T) {
	store := NewMemoryStore()
	ctx := context.Background()

	sess, _ := store.Create(ctx, "organization-1")
	err := store.UpdateStatus(ctx, "organization-1", sess.ID, StatusCompleted)
	if err != nil {
		t.Fatalf("UpdateStatus: %v", err)
	}

	got, _ := store.Get(ctx, "organization-1", sess.ID)
	if got.Status != StatusCompleted {
		t.Errorf("Status: got %q, want %q", got.Status, StatusCompleted)
	}
}

func TestMemoryStore_Concurrency(t *testing.T) {
	store := NewMemoryStore()
	ctx := context.Background()

	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func() {
			sess, _ := store.Create(ctx, "organization-1")
			store.AddTurn(ctx, "organization-1", sess.ID, Turn{Role: "user"}, 0)
			store.UpdateStatus(ctx, "organization-1", sess.ID, StatusCompleted)
			done <- true
		}()
	}

	for i := 0; i < 10; i++ {
		<-done
	}

	sessions, err := store.List(ctx, "organization-1")
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(sessions) != 10 {
		t.Errorf("expected 10 sessions, got %d", len(sessions))
	}
}

func TestMemoryStore_ErrSessionNotFound(t *testing.T) {
	store := NewMemoryStore()
	ctx := context.Background()

	_, err := store.Get(ctx, "organization-1", "nonexistent")
	if !errors.Is(err, ErrSessionNotFound) {
		t.Errorf("expected ErrSessionNotFound, got %v", err)
	}
}

func TestMemoryStore_ErrUnauthorizedAccess(t *testing.T) {
	store := NewMemoryStore()
	ctx := context.Background()

	sess, _ := store.Create(ctx, "organization-1")
	_, err := store.Get(ctx, "organization-2", sess.ID)
	if !errors.Is(err, ErrSessionNotFound) {
		t.Errorf("expected ErrSessionNotFound for wrong organization, got %v", err)
	}
}

func TestMemoryStore_MaxTurnsEviction(t *testing.T) {
	store := NewMemoryStore()
	ctx := context.Background()

	sess, _ := store.Create(ctx, "organization-1")
	for i := 0; i < 5; i++ {
		store.AddTurn(ctx, "organization-1", sess.ID, Turn{
			Role:    "user",
			Content: fmt.Sprintf("msg-%d", i),
		}, 3) // maxTurns = 3
	}

	got, _ := store.Get(ctx, "organization-1", sess.ID)
	if len(got.Turns) != 3 {
		t.Errorf("expected 3 turns after eviction, got %d", len(got.Turns))
	}
	// Should keep the last 3 (msg-2, msg-3, msg-4)
	if got.Turns[0].Content != "msg-2" {
		t.Errorf("first turn: got %q, want msg-2", got.Turns[0].Content)
	}
}

func TestMemoryStore_CleanupExpired(t *testing.T) {
	store := NewMemoryStore()
	ctx := context.Background()

	sess, _ := store.Create(ctx, "organization-1")
	// Manually set UpdatedAt to past
	store.mu.Lock()
	store.store["organization-1"][sess.ID].UpdatedAt = time.Now().Add(-48 * time.Hour)
	store.mu.Unlock()

	removed, err := store.CleanupExpired(ctx, 24*time.Hour)
	if err != nil {
		t.Fatalf("CleanupExpired: %v", err)
	}
	if removed != 1 {
		t.Errorf("expected 1 removed, got %d", removed)
	}

	_, err = store.Get(ctx, "organization-1", sess.ID)
	if !errors.Is(err, ErrSessionNotFound) {
		t.Errorf("expected ErrSessionNotFound after cleanup, got %v", err)
	}
}

func TestMemoryStore_Update(t *testing.T) {
	store := NewMemoryStore()
	ctx := context.Background()

	sess, err := store.Create(ctx, "organization-1")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	title := "New Title"
	pinned := true
	archived := false
	status := StatusCompleted
	metadata := map[string]any{"source": "test", "count": 42}

	updates := SessionUpdates{
		Title:    &title,
		Pinned:   &pinned,
		Archived: &archived,
		Status:   &status,
		Metadata: metadata,
	}

	updated, err := store.Update(ctx, "organization-1", sess.ID, updates)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}

	if updated.Title != title {
		t.Errorf("Title: got %q, want %q", updated.Title, title)
	}
	if updated.Pinned != pinned {
		t.Errorf("Pinned: got %v, want %v", updated.Pinned, pinned)
	}
	if updated.Archived != archived {
		t.Errorf("Archived: got %v, want %v", updated.Archived, archived)
	}
	if updated.Status != status {
		t.Errorf("Status: got %q, want %q", updated.Status, status)
	}
	if updated.Metadata["source"] != "test" || updated.Metadata["count"] != 42 {
		t.Errorf("Metadata: got %v, want %v", updated.Metadata, metadata)
	}

	// Verify Get
	got, err := store.Get(ctx, "organization-1", sess.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Title != title || got.Pinned != pinned || got.Archived != archived || got.Status != status {
		t.Errorf("Get fields mismatch: %+v", got)
	}
	if got.Metadata["source"] != "test" || got.Metadata["count"] != 42 {
		t.Errorf("Get Metadata mismatch: %v", got.Metadata)
	}

	// Verify List preserves fields
	list, err := store.List(ctx, "organization-1")
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 session, got %d", len(list))
	}
	if list[0].Title != title || list[0].Pinned != pinned || list[0].Archived != archived || list[0].Status != status {
		t.Errorf("List session mismatch: %+v", list[0])
	}
	if list[0].Metadata["source"] != "test" || list[0].Metadata["count"] != 42 {
		t.Errorf("List Metadata mismatch: %v", list[0].Metadata)
	}

	// Verify Update nonexistent session
	_, err = store.Update(ctx, "organization-1", "nonexistent", updates)
	if !errors.Is(err, ErrSessionNotFound) {
		t.Errorf("expected ErrSessionNotFound, got %v", err)
	}
}

func TestMemoryStore_MetadataDeepCopy(t *testing.T) {
	store := NewMemoryStore()
	ctx := context.Background()

	sess, err := store.Create(ctx, "organization-1")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	meta := map[string]any{"key": "val1"}
	_, err = store.Update(ctx, "organization-1", sess.ID, SessionUpdates{Metadata: meta})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}

	// Mutate original map
	meta["key"] = "mutated"

	got1, _ := store.Get(ctx, "organization-1", sess.ID)
	if got1.Metadata["key"] != "val1" {
		t.Errorf("original mutation leaked: got %v, want val1", got1.Metadata["key"])
	}

	// Mutate retrieved map
	got1.Metadata["key"] = "mutated_in_retrieved"
	got2, _ := store.Get(ctx, "organization-1", sess.ID)
	if got2.Metadata["key"] != "val1" {
		t.Errorf("retrieved mutation leaked: got %v, want val1", got2.Metadata["key"])
	}

	// Mutate list map
	list, _ := store.List(ctx, "organization-1")
	list[0].Metadata["key"] = "mutated_in_list"
	got3, _ := store.Get(ctx, "organization-1", sess.ID)
	if got3.Metadata["key"] != "val1" {
		t.Errorf("list mutation leaked: got %v, want val1", got3.Metadata["key"])
	}
}

