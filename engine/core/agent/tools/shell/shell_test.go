package shell

import (
	"fmt"
	"testing"
	"time"
)

func TestShell_LRUCache(t *testing.T) {
	manager := NewShellManager(3)

	for i := 0; i < 5; i++ {
		shell := manager.GetShell(fmt.Sprintf("/dir_%d", i))
		shell.Exec(t.Context(), "echo test", 1000)
	}

	if len(manager.shells) > 3 {
		t.Errorf("expected at most 3 shells, got: %d", len(manager.shells))
	}
}

func TestShell_LRUCache_ReuseExisting(t *testing.T) {
	manager := NewShellManager(3)

	manager.GetShell("/dir_0")
	manager.GetShell("/dir_1")
	manager.GetShell("/dir_2")

	// Re-access dir_0 to make it most recently used, then add two new ones
	manager.GetShell("/dir_0")
	manager.GetShell("/dir_3")
	manager.GetShell("/dir_4")

	// dir_1 and dir_2 should have been evicted (LRU)
	if _, exists := manager.shells["/dir_1"]; exists {
		t.Error("expected /dir_1 to be evicted")
	}
	if _, exists := manager.shells["/dir_2"]; exists {
		t.Error("expected /dir_2 to be evicted")
	}
	// dir_0, dir_3, dir_4 should still exist
	if _, exists := manager.shells["/dir_0"]; !exists {
		t.Error("expected /dir_0 to still exist")
	}
	if _, exists := manager.shells["/dir_3"]; !exists {
		t.Error("expected /dir_3 to still exist")
	}
	if _, exists := manager.shells["/dir_4"]; !exists {
		t.Error("expected /dir_4 to still exist")
	}

	if len(manager.shells) != 3 {
		t.Errorf("expected exactly 3 shells, got: %d", len(manager.shells))
	}
}

func TestShell_LRUCache_ReturnsSameInstance(t *testing.T) {
	manager := NewShellManager(5)

	s1 := manager.GetShell("/dir_0")
	s2 := manager.GetShell("/dir_0")

	if s1 != s2 {
		t.Error("expected same shell instance for same workDir")
	}
}

func TestShell_CleanupIdle(t *testing.T) {
	manager := NewShellManager(5)

	manager.GetShell("/dir_0")
	manager.GetShell("/dir_1")

	// Manually backdate LastUsed on one shell
	manager.mu.Lock()
	manager.shells["/dir_0"].lastUsed = time.Now().Add(-10 * time.Minute)
	manager.mu.Unlock()

	manager.CleanupIdle(5 * time.Minute)

	if _, exists := manager.shells["/dir_0"]; exists {
		t.Error("expected /dir_0 to be cleaned up")
	}
	if _, exists := manager.shells["/dir_1"]; !exists {
		t.Error("expected /dir_1 to still exist")
	}
}

func TestPackageLevelGetShell(t *testing.T) {
	s1 := GetShell("/pkg_test_dir")
	s2 := GetShell("/pkg_test_dir")

	if s1 != s2 {
		t.Error("expected package-level GetShell to return same instance")
	}

	// Clean up
	defaultManager.mu.Lock()
	delete(defaultManager.shells, "/pkg_test_dir")
	for i, k := range defaultManager.order {
		if k == "/pkg_test_dir" {
			defaultManager.order = append(defaultManager.order[:i], defaultManager.order[i+1:]...)
			break
		}
	}
	defaultManager.mu.Unlock()
}
