package mode

import "testing"

func TestModeService(t *testing.T) {
	t.Run("default is build", func(t *testing.T) {
		svc := NewService("")
		if svc.Current() != ModeBuild {
			t.Fatalf("expected build, got %s", svc.Current())
		}
	})

	t.Run("switch to plan", func(t *testing.T) {
		svc := NewService(ModeBuild)
		if err := svc.Switch(ModePlan); err != nil {
			t.Fatal(err)
		}
		if svc.Current() != ModePlan {
			t.Fatalf("expected plan, got %s", svc.Current())
		}
	})

	t.Run("plan denies write tools", func(t *testing.T) {
		svc := NewService(ModePlan)
		if svc.IsAllowed("write_file") {
			t.Fatal("write_file should be denied in plan mode")
		}
		if svc.IsAllowed("bash") {
			t.Fatal("bash should be denied in plan mode")
		}
	})

	t.Run("plan allows read tools", func(t *testing.T) {
		svc := NewService(ModePlan)
		if !svc.IsAllowed("read_file") {
			t.Fatal("read_file should be allowed in plan mode")
		}
		if !svc.IsAllowed("grep") {
			t.Fatal("grep should be allowed in plan mode")
		}
	})

	t.Run("build allows all tools", func(t *testing.T) {
		svc := NewService(ModeBuild)
		if !svc.IsAllowed("write_file") {
			t.Fatal("write_file should be allowed in build mode")
		}
		if !svc.IsAllowed("bash") {
			t.Fatal("bash should be allowed in build mode")
		}
	})

	t.Run("unknown mode rejected", func(t *testing.T) {
		svc := NewService(ModeBuild)
		if err := svc.Switch("unknown"); err == nil {
			t.Fatal("expected error for unknown mode")
		}
	})
}
