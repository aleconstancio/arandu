package shell

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"sync"
	"time"
)

// Shell executes commands in a shell environment.
type Shell struct {
	mu       sync.Mutex
	workDir  string
	lastUsed time.Time
}

// ShellManager manages shell instances with LRU eviction.
type ShellManager struct {
	mu      sync.RWMutex
	shells  map[string]*Shell
	order   []string
	maxSize int
}

// NewShellManager creates a ShellManager with the given max cache size.
func NewShellManager(maxSize int) *ShellManager {
	return &ShellManager{
		shells:  make(map[string]*Shell),
		order:   make([]string, 0),
		maxSize: maxSize,
	}
}

// GetShell returns a shell for the given working directory, evicting LRU entries when at capacity.
func (m *ShellManager) GetShell(workDir string) *Shell {
	m.mu.Lock()
	defer m.mu.Unlock()

	if shell, exists := m.shells[workDir]; exists {
		m.moveToFront(workDir)
		shell.lastUsed = time.Now()
		return shell
	}

	if len(m.shells) >= m.maxSize {
		m.evict()
	}

	shell := &Shell{workDir: workDir, lastUsed: time.Now()}
	m.shells[workDir] = shell
	m.order = append([]string{workDir}, m.order...)

	return shell
}

func (m *ShellManager) moveToFront(key string) {
	for i, k := range m.order {
		if k == key {
			m.order = append(m.order[:i], m.order[i+1:]...)
			m.order = append([]string{key}, m.order...)
			return
		}
	}
}

func (m *ShellManager) evict() {
	if len(m.order) == 0 {
		return
	}
	lastKey := m.order[len(m.order)-1]
	m.order = m.order[:len(m.order)-1]
	delete(m.shells, lastKey)
}

// CleanupIdle removes shells idle longer than maxIdle.
func (m *ShellManager) CleanupIdle(maxIdle time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()
	for key, shell := range m.shells {
		if now.Sub(shell.lastUsed) > maxIdle {
			delete(m.shells, key)
			for i, k := range m.order {
				if k == key {
					m.order = append(m.order[:i], m.order[i+1:]...)
					break
				}
			}
		}
	}
}

var defaultManager = NewShellManager(20)

// GetShell returns a shell for the given working directory (package-level, uses default manager).
func GetShell(workDir string) *Shell {
	return defaultManager.GetShell(workDir)
}

// Exec runs a command and returns stdout, stderr, exit code, and error.
func (s *Shell) Exec(ctx context.Context, command string, timeoutMs int) (stdout, stderr string, exitCode int, interrupted bool, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if timeoutMs <= 0 {
		timeoutMs = 60000
	}

	ctx, cancel := context.WithTimeout(ctx, time.Duration(timeoutMs)*time.Millisecond)
	defer cancel()

	cmd := exec.CommandContext(ctx, "/bin/bash", "-c", command)
	cmd.Dir = s.workDir

	shellPath := os.Getenv("SHELL")
	if shellPath != "" {
		cmd = exec.CommandContext(ctx, shellPath, "-c", command)
		cmd.Dir = s.workDir
	}

	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf

	err = cmd.Run()

	stdout = outBuf.String()
	stderr = errBuf.String()

	if ctx.Err() == context.DeadlineExceeded {
		return stdout, stderr, -1, true, fmt.Errorf("command timed out after %dms", timeoutMs)
	}

	if ctx.Err() == context.Canceled {
		return stdout, stderr, -1, true, fmt.Errorf("command cancelled")
	}

	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return stdout, stderr, exitErr.ExitCode(), false, nil
		}
		return stdout, stderr, -1, false, err
	}

	return stdout, stderr, 0, false, nil
}
