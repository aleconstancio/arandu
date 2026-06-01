package session

import (
	"context"
	"testing"
)

func TestMemoryStore_CreateAndGet(t *testing.T) {
	store := NewMemoryStore()
	ctx := context.Background()

	sess, err := store.Create(ctx, "tenant-1")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if sess.ID == "" {
		t.Fatal("expected non-empty session ID")
	}
	if sess.TenantID != "tenant-1" {
		t.Errorf("TenantID: got %q, want %q", sess.TenantID, "tenant-1")
	}
	if sess.Status != StatusActive {
		t.Errorf("Status: got %q, want %q", sess.Status, StatusActive)
	}

	got, err := store.Get(ctx, "tenant-1", sess.ID)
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

	_, err := store.Get(ctx, "tenant-1", "nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent session")
	}
}

func TestMemoryStore_List(t *testing.T) {
	store := NewMemoryStore()
	ctx := context.Background()

	s1, _ := store.Create(ctx, "tenant-1")
	s2, _ := store.Create(ctx, "tenant-1")
	store.Create(ctx, "tenant-2")

	sessions, err := store.List(ctx, "tenant-1")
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
		t.Error("List did not return all sessions for tenant")
	}
}

func TestMemoryStore_AddTurn(t *testing.T) {
	store := NewMemoryStore()
	ctx := context.Background()

	sess, _ := store.Create(ctx, "tenant-1")
	turn := Turn{
		Role:    "user",
		Content: "Hello",
	}

	err := store.AddTurn(ctx, "tenant-1", sess.ID, turn)
	if err != nil {
		t.Fatalf("AddTurn: %v", err)
	}

	got, _ := store.Get(ctx, "tenant-1", sess.ID)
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

	sess, _ := store.Create(ctx, "tenant-1")
	err := store.Delete(ctx, "tenant-1", sess.ID)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}

	_, err = store.Get(ctx, "tenant-1", sess.ID)
	if err == nil {
		t.Fatal("expected error after delete")
	}
}

func TestMemoryStore_UpdateStatus(t *testing.T) {
	store := NewMemoryStore()
	ctx := context.Background()

	sess, _ := store.Create(ctx, "tenant-1")
	err := store.UpdateStatus(ctx, "tenant-1", sess.ID, StatusCompleted)
	if err != nil {
		t.Fatalf("UpdateStatus: %v", err)
	}

	got, _ := store.Get(ctx, "tenant-1", sess.ID)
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
			sess, _ := store.Create(ctx, "tenant-1")
			store.AddTurn(ctx, "tenant-1", sess.ID, Turn{Role: "user"})
			store.UpdateStatus(ctx, "tenant-1", sess.ID, StatusCompleted)
			done <- true
		}()
	}

	for i := 0; i < 10; i++ {
		<-done
	}

	sessions, err := store.List(ctx, "tenant-1")
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(sessions) != 10 {
		t.Errorf("expected 10 sessions, got %d", len(sessions))
	}
}
