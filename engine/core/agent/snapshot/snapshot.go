package snapshot

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// ErrNoChanges is returned when there are no changes to snapshot.
var ErrNoChanges = errors.New("no changes to snapshot")

// Patch represents a snapshot of file changes.
type Patch struct {
	Hash  string    `json:"hash"`
	Files []string  `json:"files"`
	Time  time.Time `json:"time"`
}

// FileDiff represents a single file's changes.
type FileDiff struct {
	File      string `json:"file"`
	Status    string `json:"status"`
	Additions int    `json:"additions"`
	Deletions int    `json:"deletions"`
}

// Service tracks file changes and enables undo/redo.
type Service interface {
	Track(ctx context.Context) (string, error)
	Restore(hash string) error
	Diff(hash string) (string, error)
	List() []Patch
}

// GitService uses git to track file snapshots.
type GitService struct {
	mu        sync.RWMutex
	snapshots map[string]*Patch
	workDir   string
	gitDir    string
}

// NewGitService creates a snapshot service for the given working directory.
func NewGitService(workDir string) *GitService {
	return &GitService{
		snapshots: make(map[string]*Patch),
		workDir:   workDir,
		gitDir:    filepath.Join(workDir, ".arandu-snapshots"),
	}
}

func (s *GitService) Track(_ context.Context) (string, error) {
	if err := s.ensureGit(); err != nil {
		return "", fmt.Errorf("init git: %w", err)
	}

	if err := s.gitExec("add", "-A"); err != nil {
		return "", fmt.Errorf("git add: %w", err)
	}

	status, _ := s.gitExecOutput("status", "--porcelain")
	if strings.TrimSpace(status) == "" {
		return "", ErrNoChanges
	}

	msg := fmt.Sprintf("arandu-snapshot %d", time.Now().UnixMilli())
	if err := s.gitExec("commit", "-m", msg, "--allow-empty"); err != nil {
		return "", fmt.Errorf("git commit: %w", err)
	}

	hash, err := s.gitExecOutput("rev-parse", "HEAD")
	if err != nil {
		return "", fmt.Errorf("git rev-parse: %w", err)
	}
	hash = strings.TrimSpace(hash)

	filesStr, _ := s.gitExecOutput("diff", "--name-only", "HEAD~1", "HEAD")
	files := strings.Split(strings.TrimSpace(filesStr), "\n")

	patch := &Patch{
		Hash:  hash,
		Files: files,
		Time:  time.Now(),
	}

	s.mu.Lock()
	s.snapshots[hash] = patch
	s.mu.Unlock()

	return hash, nil
}

func (s *GitService) Restore(hash string) error {
	if err := s.ensureGit(); err != nil {
		return err
	}
	return s.gitExec("checkout", hash, "--", ".")
}

func (s *GitService) Diff(hash string) (string, error) {
	if err := s.ensureGit(); err != nil {
		return "", err
	}
	out, err := s.gitExecOutput("diff", hash, "HEAD")
	return out, err
}

func (s *GitService) List() []Patch {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]Patch, 0, len(s.snapshots))
	for _, p := range s.snapshots {
		result = append(result, *p)
	}
	return result
}

func (s *GitService) ensureGit() error {
	if _, err := os.Stat(filepath.Join(s.gitDir, "HEAD")); err == nil {
		return nil // already initialized
	}

	if err := os.MkdirAll(s.gitDir, 0o755); err != nil {
		return err
	}

	cmd := exec.Command("git", "init")
	cmd.Dir = s.workDir
	cmd.Env = append(os.Environ(), "GIT_DIR="+s.gitDir)
	return cmd.Run()
}

func (s *GitService) gitExec(args ...string) error {
	cmd := exec.Command("git", args...)
	cmd.Dir = s.workDir
	cmd.Env = append(os.Environ(), "GIT_DIR="+s.gitDir, "GIT_WORK_TREE="+s.workDir)
	return cmd.Run()
}

func (s *GitService) gitExecOutput(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = s.workDir
	cmd.Env = append(os.Environ(), "GIT_DIR="+s.gitDir, "GIT_WORK_TREE="+s.workDir)
	out, err := cmd.CombinedOutput()
	return string(out), err
}
