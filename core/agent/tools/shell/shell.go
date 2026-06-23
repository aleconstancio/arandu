package shell

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// PersistentShell maintains a long-lived shell process.
type PersistentShell struct {
	mu      sync.Mutex
	cmd     *exec.Cmd
	stdin   bytes.Buffer
	workDir string
}

var (
 shells = make(map[string]*PersistentShell)
 shellsMu sync.Mutex
)

// GetPersistentShell returns a shell for the given working directory.
// Creates a new one if none exists.
func GetPersistentShell(workDir string) *PersistentShell {
	shellsMu.Lock()
	defer shellsMu.Unlock()

	if s, ok := shells[workDir]; ok {
		return s
	}

	shellPath := "/bin/bash"
	if v := strings.TrimSpace(gotoString("echo", "$SHELL")); v != "" {
		shellPath = v
	}

	s := &PersistentShell{
		cmd:     exec.Command(shellPath),
		workDir: workDir,
	}
	s.cmd.Dir = workDir
	shells[workDir] = s
	return s
}

// Exec runs a command in the persistent shell and returns stdout, stderr, exit code, and error.
func (s *PersistentShell) Exec(ctx context.Context, command string, timeoutMs int) (stdout, stderr string, exitCode int, interrupted bool, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if timeoutMs <= 0 {
		timeoutMs = 60000
	}

	ctx, cancel := context.WithTimeout(ctx, time.Duration(timeoutMs)*time.Millisecond)
	defer cancel()

	cmd := exec.CommandContext(ctx, "/bin/bash", "-c", command)
	cmd.Dir = s.workDir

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

func gotoString(name string, args ...string) string {
	cmd := exec.Command(name, args...)
	out, _ := cmd.CombinedOutput()
	return strings.TrimSpace(string(out))
}
