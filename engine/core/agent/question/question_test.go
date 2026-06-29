package question

import (
	"testing"
	"time"
)

func TestQuestionService(t *testing.T) {
	svc := NewService()

	t.Run("ask and reply", func(t *testing.T) {
		info := Info{
			ID:       "q1",
			Question: "What color?",
			Header:   "Color",
			Options: []Option{
				{Label: "Red", Description: "The color red"},
				{Label: "Blue", Description: "The color blue"},
			},
		}

		go func() {
			time.Sleep(50 * time.Millisecond)
			svc.Reply("q1", []string{"Red"})
		}()

		values, err := svc.Ask(info)
		if err != nil {
			t.Fatal(err)
		}
		if len(values) != 1 || values[0] != "Red" {
			t.Fatalf("expected [Red], got %v", values)
		}
	})

	t.Run("list tracks pending", func(t *testing.T) {
		go func() {
			time.Sleep(200 * time.Millisecond)
			svc.Reply("q2", []string{"yes"})
		}()

		go svc.Ask(Info{ID: "q2", Question: "Continue?"})

		// Poll until a pending question appears
		deadline := time.Now().Add(500 * time.Millisecond)
		for time.Now().Before(deadline) {
			pending := svc.List()
			if len(pending) == 1 {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatalf("expected 1 pending, got %d", len(svc.List()))
	})

	t.Run("reply to missing question", func(t *testing.T) {
		err := svc.Reply("nonexistent", []string{"x"})
		if err == nil {
			t.Fatal("expected error")
		}
	})
}
