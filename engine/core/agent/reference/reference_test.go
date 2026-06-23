package reference

import "testing"

func TestReferenceService(t *testing.T) {
	svc := NewService()

	t.Run("add and list", func(t *testing.T) {
		svc.Add("mylib", LocalSource{Path: "/tmp/lib", Description: "My library"})
		refs := svc.List()
		if len(refs) != 1 {
			t.Fatalf("expected 1 reference, got %d", len(refs))
		}
		if refs[0].Name != "mylib" {
			t.Fatalf("expected mylib, got %s", refs[0].Name)
		}
	})

	t.Run("get path", func(t *testing.T) {
		path, err := svc.GetPath("mylib")
		if err != nil {
			t.Fatal(err)
		}
		if path != "/tmp/lib" {
			t.Fatalf("expected /tmp/lib, got %s", path)
		}
	})

	t.Run("remove", func(t *testing.T) {
		svc.Remove("mylib")
		refs := svc.List()
		if len(refs) != 0 {
			t.Fatalf("expected 0 references, got %d", len(refs))
		}
	})

	t.Run("get missing", func(t *testing.T) {
		_, err := svc.GetPath("nonexistent")
		if err == nil {
			t.Fatal("expected error")
		}
	})
}
