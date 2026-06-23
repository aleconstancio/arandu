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
	mu      sync.Mutex
	workDir string
}

var (
	shells   = make(map[string]*Shell)
	shellsMu sync.Mutex
)

// GetShell returns a shell for the given working directory.
func GetShell(workDir string) *Shell {
	shellsMu.Lock()
	defer shellsMu.Unlock()

	if s, ok := shells[workDir]; ok {
		return s
	}

	s := &Shell{workDir: workDir}
	shells[workDir] = s
	return s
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
