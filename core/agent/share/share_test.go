package share

import (
	"context"
	"testing"
)

func TestShareService(t *testing.T) {
	svc := NewService("https://app.example.com")
	ctx := context.Background()

	t.Run("create and get", func(t *testing.T) {
		link, err := svc.Create(ctx, "session-123")
		if err != nil {
			t.Fatal(err)
		}
		if link.SessionID != "session-123" {
			t.Fatalf("expected session-123, got %s", link.SessionID)
		}
		if link.URL != "https://app.example.com/shared/"+link.ID {
			t.Fatalf("unexpected URL: %s", link.URL)
		}
	})

	t.Run("get by id", func(t *testing.T) {
		link, _ := svc.Create(ctx, "session-456")
		got, err := svc.Get(link.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.ID != link.ID {
			t.Fatalf("expected %s, got %s", link.ID, got.ID)
		}
	})

	t.Run("delete", func(t *testing.T) {
		link, _ := svc.Create(ctx, "session-789")
		svc.Delete(link.ID)
		_, err := svc.Get(link.ID)
		if err == nil {
			t.Fatal("expected error after delete")
		}
	})

	t.Run("list", func(t *testing.T) {
		svc.Create(ctx, "a")
		svc.Create(ctx, "b")
		links := svc.List()
		if len(links) < 2 {
			t.Fatalf("expected at least 2 links, got %d", len(links))
		}
	})
}
