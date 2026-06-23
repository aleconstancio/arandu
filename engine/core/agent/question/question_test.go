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
			time.Sleep(100 * time.Millisecond)
			svc.Reply("q2", []string{"yes"})
		}()

		go svc.Ask(Info{ID: "q2", Question: "Continue?"})
		time.Sleep(20 * time.Millisecond)

		pending := svc.List()
		if len(pending) != 1 {
			t.Fatalf("expected 1 pending, got %d", len(pending))
		}
	})

	t.Run("reply to missing question", func(t *testing.T) {
		err := svc.Reply("nonexistent", []string{"x"})
		if err == nil {
			t.Fatal("expected error")
		}
	})
}
