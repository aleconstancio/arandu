package tools

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/bmatcuk/doublestar/v4"
)

var errSearchLimitReached = errors.New("search limit reached")

// fileTracker tracks read/write timestamps for staleness detection.
type fileTracker struct {
	mu       sync.RWMutex
	times    map[string]time.Time // path -> last modification time
}

var globalFileTracker = &fileTracker{
	times: make(map[string]time.Time),
}

func (ft *fileTracker) TrackRead(path string) {
	ft.mu.Lock()
	defer ft.mu.Unlock()
	if info, err := os.Stat(path); err == nil {
		ft.times[path] = info.ModTime()
	}
}

func (ft *fileTracker) TrackWrite(path string) {
	ft.mu.Lock()
	defer ft.mu.Unlock()
	ft.times[path] = time.Now()
}

func (ft *fileTracker) IsStale(path string) bool {
	ft.mu.RLock()
	defer ft.mu.RUnlock()
	tracked, ok := ft.times[path]
	if !ok {
		return false
	}
	if info, err := os.Stat(path); err == nil {
		return info.ModTime().After(tracked)
	}
	return false
}

// NewReadFileTool creates a tool that reads file contents.
func NewReadFileTool() BaseTool {
	return NewFuncTool(
		ToolInfo{
			Name:        "read_file",
			Description: "Reads the contents of a file at the given path. Tracks read time for staleness detection.",
			Parameters: map[string]any{
				"path": map[string]any{
					"type":        "string",
					"description": "The file path to read",
				},
				"offset": map[string]any{
					"type":        "number",
					"description": "Line number to start reading from (0-indexed)",
				},
				"limit": map[string]any{
					"type":        "number",
					"description": "Maximum number of lines to read",
				},
			},
			Required: []string{"path"},
		},
		func(ctx context.Context, input json.RawMessage) (ToolResponse, error) {
			var params struct {
				Path   string `json:"path"`
				Offset int    `json:"offset"`
				Limit  int    `json:"limit"`
			}
			if err := json.Unmarshal(input, &params); err != nil {
				return ErrorResponse("invalid parameters"), nil
			}

			data, err := os.ReadFile(params.Path)
			if err != nil {
				return ErrorResponse(fmt.Sprintf("failed to read file: %v", err)), nil
			}

			globalFileTracker.TrackRead(params.Path)

			lines := strings.Split(string(data), "\n")

			start := params.Offset
			if start < 0 {
				start = 0
			}
			if start >= len(lines) {
				return ErrorResponse("offset exceeds file length"), nil
			}

			end := len(lines)
			if params.Limit > 0 && start+params.Limit < end {
				end = start + params.Limit
			}

			selected := lines[start:end]
			result := strings.Join(selected, "\n")

			if len(result) > 50000 {
				result = result[:50000] + "\n... [truncated]"
			}

			return TextResponse(result), nil
		},
	)
}

// NewWriteFileTool creates a tool that writes content to a file.
func NewWriteFileTool() BaseTool {
	return NewFuncTool(
		ToolInfo{
			Name:        "write_file",
			Description: "Writes content to a file at the given path. Creates parent directories if needed. Checks for stale edits.",
			Parameters: map[string]any{
				"path": map[string]any{
					"type":        "string",
					"description": "The file path to write to",
				},
				"content": map[string]any{
					"type":        "string",
					"description": "The content to write",
				},
			},
			Required: []string{"path", "content"},
		},
		func(ctx context.Context, input json.RawMessage) (ToolResponse, error) {
			var params struct {
				Path    string `json:"path"`
				Content string `json:"content"`
			}
			if err := json.Unmarshal(input, &params); err != nil {
				return ErrorResponse("invalid parameters"), nil
			}

			if globalFileTracker.IsStale(params.Path) {
				return ErrorResponse(fmt.Sprintf("file %s has been modified since last read; re-read before writing", params.Path)), nil
			}

			dir := filepath.Dir(params.Path)
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return ErrorResponse(fmt.Sprintf("failed to create directories: %v", err)), nil
			}

			if err := os.WriteFile(params.Path, []byte(params.Content), 0o644); err != nil {
				return ErrorResponse(fmt.Sprintf("failed to write file: %v", err)), nil
			}

			globalFileTracker.TrackWrite(params.Path)

			return TextResponse(fmt.Sprintf("wrote %d bytes to %s", len(params.Content), params.Path)), nil
		},
	)
}

// NewEditFileTool creates a tool that does string-replace edits.
func NewEditFileTool() BaseTool {
	return NewFuncTool(
		ToolInfo{
			Name:        "edit_file",
			Description: "Edits a file by replacing an exact string match with new content. Checks for stale edits.",
			Parameters: map[string]any{
				"path": map[string]any{
					"type":        "string",
					"description": "The file path to edit",
				},
				"old_string": map[string]any{
					"type":        "string",
					"description": "The exact string to find and replace",
				},
				"new_string": map[string]any{
					"type":        "string",
					"description": "The replacement string",
				},
			},
			Required: []string{"path", "old_string", "new_string"},
		},
		func(ctx context.Context, input json.RawMessage) (ToolResponse, error) {
			var params struct {
				Path      string `json:"path"`
				OldString string `json:"old_string"`
				NewString string `json:"new_string"`
			}
			if err := json.Unmarshal(input, &params); err != nil {
				return ErrorResponse("invalid parameters"), nil
			}

			if globalFileTracker.IsStale(params.Path) {
				return ErrorResponse(fmt.Sprintf("file %s has been modified since last read; re-read before editing", params.Path)), nil
			}

			data, err := os.ReadFile(params.Path)
			if err != nil {
				return ErrorResponse(fmt.Sprintf("failed to read file: %v", err)), nil
			}

			content := string(data)
			if !strings.Contains(content, params.OldString) {
				return ErrorResponse("old_string not found in file"), nil
			}

			count := strings.Count(content, params.OldString)
			if count > 1 {
				return ErrorResponse(fmt.Sprintf("old_string found %d times; must be unique", count)), nil
			}

			newContent := strings.Replace(content, params.OldString, params.NewString, 1)
			if err := os.WriteFile(params.Path, []byte(newContent), 0o644); err != nil {
				return ErrorResponse(fmt.Sprintf("failed to write file: %v", err)), nil
			}

			globalFileTracker.TrackWrite(params.Path)

			return TextResponse(fmt.Sprintf("edited %s", params.Path)), nil
		},
	)
}

// NewGlobTool creates a tool that finds files matching a pattern.
func NewGlobTool() BaseTool {
	return NewFuncTool(
		ToolInfo{
			Name:        "glob",
			Description: "Finds files matching a glob pattern. Returns file paths sorted by modification time.",
			Parameters: map[string]any{
				"pattern": map[string]any{
					"type":        "string",
					"description": "Glob pattern (e.g. '**/*.go', 'src/**/*.ts')",
				},
				"path": map[string]any{
					"type":        "string",
					"description": "Directory to search in (default: current directory)",
				},
			},
			Required: []string{"pattern"},
		},
		func(ctx context.Context, input json.RawMessage) (ToolResponse, error) {
			var params struct {
				Pattern string `json:"pattern"`
				Path    string `json:"path"`
			}
			if err := json.Unmarshal(input, &params); err != nil {
				return ErrorResponse("invalid parameters"), nil
			}

			if params.Path == "" {
				params.Path = "."
			}

			fullPattern := filepath.Join(params.Path, params.Pattern)
			var matches []string

			if strings.Contains(params.Pattern, "**") {
				err := filepath.Walk(params.Path, func(path string, info os.FileInfo, err error) error {
					if err != nil {
						return nil
					}
					if info.IsDir() {
						return nil
					}
					matched, err := doublestar.PathMatch(fullPattern, path)
					if err != nil {
						return nil
					}
					if matched {
						matches = append(matches, path)
					}
					return nil
				})
				if err != nil {
					return ErrorResponse(fmt.Sprintf("glob walk failed: %v", err)), nil
				}
			} else {
				var err error
				matches, err = filepath.Glob(fullPattern)
				if err != nil {
					return ErrorResponse(fmt.Sprintf("invalid glob pattern: %v", err)), nil
				}
			}

			if len(matches) == 0 {
				return TextResponse("no files found"), nil
			}

			if len(matches) > 200 {
				matches = matches[:200]
			}

			type pathWithTime struct {
				path    string
				modTime time.Time
			}

			var items []pathWithTime
			for _, m := range matches {
				info, err := os.Stat(m)
				if err != nil {
					continue
				}
				items = append(items, pathWithTime{path: m, modTime: info.ModTime()})
			}

			sort.Slice(items, func(i, j int) bool {
				return items[i].modTime.After(items[j].modTime)
			})

			result := make([]string, len(items))
			for i, item := range items {
				result[i] = item.path
			}

			return TextResponse(strings.Join(result, "\n")), nil
		},
	)
}

// GrepTool searches file contents using a regex pattern.
type GrepTool struct{}

// Run executes the grep tool.
func (t *GrepTool) Run(ctx context.Context, params json.RawMessage) (ToolResponse, error) {
	var input struct {
		Pattern string `json:"pattern"`
		Path    string `json:"path"`
		Include string `json:"include"`
	}
	if err := json.Unmarshal(params, &input); err != nil {
		return ErrorResponse("invalid parameters"), nil
	}

	if input.Path == "" {
		input.Path = "."
	}

	re, err := regexp.Compile(input.Pattern)
	if err != nil {
		return ErrorResponse(fmt.Sprintf("invalid regex pattern: %v", err)), nil
	}

	var matches []string

	err = filepath.Walk(input.Path, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}

		if strings.HasPrefix(info.Name(), ".") {
			return nil
		}

		if input.Include != "" {
			matched, _ := filepath.Match(input.Include, info.Name())
			if !matched {
				return nil
			}
		}

		if info.Size() > 1<<20 {
			return nil
		}

		file, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer func() { _ = file.Close() }()

		scanner := bufio.NewScanner(file)
		lineNum := 0
		for scanner.Scan() {
			lineNum++
			line := scanner.Text()
			if re.MatchString(line) {
				matches = append(matches, fmt.Sprintf("%s:%d: %s", path, lineNum, strings.TrimSpace(line)))
				if len(matches) >= 100 {
					return errSearchLimitReached
				}
			}
		}

		if err := scanner.Err(); err != nil {
			return nil
		}

		if ctx.Err() != nil {
			return ctx.Err()
		}

		return nil
	})

	if err != nil && !errors.Is(err, errSearchLimitReached) {
		return ErrorResponse(fmt.Sprintf("search failed: %v", err)), nil
	}

	if len(matches) == 0 {
		return TextResponse("no matches found"), nil
	}

	return TextResponse(strings.Join(matches, "\n")), nil
}

// Info returns the tool's metadata.
func (t *GrepTool) Info() ToolInfo {
	return ToolInfo{
		Name:        "grep",
		Description: "Searches file contents using a regex pattern. Returns matching lines with file paths and line numbers.",
		Parameters: map[string]any{
			"pattern": map[string]any{
				"type":        "string",
				"description": "Regex pattern to search for (Go regexp syntax)",
			},
			"path": map[string]any{
				"type":        "string",
				"description": "Directory or file to search in",
			},
			"include": map[string]any{
				"type":        "string",
				"description": "File pattern to include (e.g. '*.go')",
			},
		},
		Required: []string{"pattern"},
	}
}

// NewGrepTool creates a tool that searches file contents with real regex.
func NewGrepTool() BaseTool {
	return &GrepTool{}
}
