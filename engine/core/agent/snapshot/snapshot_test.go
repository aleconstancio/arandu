package snapshot

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewGitService(t *testing.T) {
	dir := t.TempDir()
	svc := NewGitService(dir)

	assert.NotNil(t, svc)
	assert.Empty(t, svc.List())
	assert.Equal(t, dir, svc.workDir)
}

func TestTrackNoChanges(t *testing.T) {
	dir := t.TempDir()
	// Ignore the snapshot service's own git dir to isolate user-file changes
	os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(".arandu-snapshots/\n"), 0o644)

	svc := NewGitService(dir)

	// Create a file, track it
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0o644)
	_, err := svc.Track(context.Background())
	assert.NoError(t, err)

	// Second track with no new user changes should return ErrNoChanges
	hash, err := svc.Track(context.Background())
	assert.ErrorIs(t, err, ErrNoChanges)
	assert.Empty(t, hash)
}

func TestTrackWithChanges(t *testing.T) {
	dir := t.TempDir()
	svc := NewGitService(dir)

	// Create a file so there's something to commit
	os.WriteFile(filepath.Join(dir, "hello.txt"), []byte("hello"), 0o644)

	hash, err := svc.Track(context.Background())
	assert.NoError(t, err)
	assert.NotEmpty(t, hash)

	snapshots := svc.List()
	assert.Len(t, snapshots, 1)
	assert.Equal(t, hash, snapshots[0].Hash)
}

func TestTrackMultipleSnapshots(t *testing.T) {
	dir := t.TempDir()
	svc := NewGitService(dir)

	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0o644)
	hash1, err := svc.Track(context.Background())
	assert.NoError(t, err)

	os.WriteFile(filepath.Join(dir, "b.txt"), []byte("b"), 0o644)
	hash2, err := svc.Track(context.Background())
	assert.NoError(t, err)

	assert.NotEqual(t, hash1, hash2)
	assert.Len(t, svc.List(), 2)
}

func TestDiff(t *testing.T) {
	dir := t.TempDir()
	svc := NewGitService(dir)

	os.WriteFile(filepath.Join(dir, "file.txt"), []byte("initial"), 0o644)
	hash1, err := svc.Track(context.Background())
	assert.NoError(t, err)

	// Modify and track a second snapshot
	os.WriteFile(filepath.Join(dir, "file.txt"), []byte("changed"), 0o644)
	hash2, err := svc.Track(context.Background())
	assert.NoError(t, err)

	// Diff should show changes between the two snapshots
	diff, err := svc.Diff(hash1)
	assert.NoError(t, err)
	assert.Contains(t, diff, "changed")

	// Diff of latest against HEAD should be empty
	diff2, err := svc.Diff(hash2)
	assert.NoError(t, err)
	assert.Empty(t, diff2)
}

func TestRestore(t *testing.T) {
	dir := t.TempDir()
	svc := NewGitService(dir)

	os.WriteFile(filepath.Join(dir, "file.txt"), []byte("original"), 0o644)
	hash, _ := svc.Track(context.Background())

	os.WriteFile(filepath.Join(dir, "file.txt"), []byte("modified"), 0o644)

	err := svc.Restore(hash)
	assert.NoError(t, err)

	data, _ := os.ReadFile(filepath.Join(dir, "file.txt"))
	assert.Equal(t, "original", string(data))
}
