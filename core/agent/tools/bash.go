package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aleconstancio/thoth/core/agent/tools/shell"
)

const (
	BashToolName       = "bash"
	DefaultTimeout     = 60000  // 1 minute
	MaxTimeout         = 600000 // 10 minutes
	MaxOutputLength    = 30000
)

var bannedCommands = []string{
	"alias", "curl", "curlie", "wget", "axel", "aria2c",
	"nc", "telnet", "lynx", "w3m", "links", "httpie", "xh",
	"http-prompt", "chrome", "firefox", "safari",
}

var safeReadOnlyCommands = []string{
	"ls", "echo", "pwd", "date", "cal", "uptime", "whoami", "id", "groups",
	"env", "printenv", "which", "type", "whereis", "whatis", "uname", "hostname",
	"df", "du", "free", "top", "ps",
	"git status", "git log", "git diff", "git show", "git branch", "git tag",
	"git remote", "git ls-files", "git ls-remote", "git rev-parse", "git config --get",
	"git config --list", "git describe", "git blame", "git grep", "git shortlog",
	"go version", "go help", "go list", "go env", "go doc", "go vet", "go fmt",
	"go mod", "go test", "go build", "go run", "go install", "go clean",
}

type BashParams struct {
	Command string `json:"command" description:"The command to execute"`
	Timeout int    `json:"timeout,omitempty" description:"Optional timeout in milliseconds (max 600000)"`
	WorkDir string `json:"work_dir,omitempty" description:"Working directory for the command"`
}

// NewBashTool creates a bash/shell execution tool.
func NewBashTool() BaseTool {
	return NewFuncTool(
		ToolInfo{
			Name:        BashToolName,
			Description: "Executes a bash command in a persistent shell session with optional timeout. Shell state persists between commands.",
			Parameters: map[string]any{
				"command": map[string]any{
					"type":        "string",
					"description": "The command to execute",
				},
				"timeout": map[string]any{
					"type":        "number",
					"description": "Optional timeout in milliseconds (max 600000)",
				},
				"work_dir": map[string]any{
					"type":        "string",
					"description": "Working directory for the command",
				},
			},
			Required: []string{"command"},
		},
		func(ctx context.Context, input json.RawMessage) (ToolResponse, error) {
			var params BashParams
			if err := json.Unmarshal(input, &params); err != nil {
				return ErrorResponse("invalid parameters"), nil
			}

			if params.Command == "" {
				return ErrorResponse("missing command"), nil
			}

			// Check for banned commands
			baseCmd := strings.Fields(params.Command)[0]
			for _, banned := range bannedCommands {
				if strings.EqualFold(baseCmd, banned) {
					return ErrorResponse(fmt.Sprintf("command '%s' is not allowed", baseCmd)), nil
				}
			}

			timeout := params.Timeout
			if timeout > MaxTimeout {
				timeout = MaxTimeout
			} else if timeout <= 0 {
				timeout = DefaultTimeout
			}

			workDir := params.WorkDir
			if workDir == "" {
				workDir = "."
			}

			sh := shell.GetPersistentShell(workDir)
			stdout, stderr, exitCode, interrupted, err := sh.Exec(ctx, params.Command, timeout)
			if err != nil {
				return ErrorResponse(err.Error()), nil
			}

			stdout = truncateOutput(stdout)
			stderr = truncateOutput(stderr)

			errorMessage := stderr
			if interrupted {
				if errorMessage != "" {
					errorMessage += "\n"
				}
				errorMessage += "Command was aborted before completion"
			} else if exitCode != 0 {
				if errorMessage != "" {
					errorMessage += "\n"
				}
				errorMessage += fmt.Sprintf("Exit code %d", exitCode)
			}

			result := stdout
			if errorMessage != "" {
				if result != "" {
					result += "\n"
				}
				result += errorMessage
			}

			if result == "" {
				return TextResponse("no output"), nil
			}
			return TextResponse(result), nil
		},
	)
}

// IsSafeReadOnlyCommand returns true if the command is a known safe read-only
// command that doesn't need permission approval.
func IsSafeReadOnlyCommand(command string) bool {
	cmdLower := strings.ToLower(strings.TrimSpace(command))
	for _, safe := range safeReadOnlyCommands {
		if strings.HasPrefix(cmdLower, strings.ToLower(safe)) {
			rest := cmdLower[len(safe):]
			if rest == "" || rest[0] == ' ' || rest[0] == '-' {
				return true
			}
		}
	}
	return false
}

func truncateOutput(content string) string {
	if len(content) <= MaxOutputLength {
		return content
	}
	half := MaxOutputLength / 2
	start := content[:half]
	end := content[len(content)-half:]
	lines := strings.Count(content[half:len(content)-half], "\n")
	return fmt.Sprintf("%s\n\n... [%d lines truncated] ...\n\n%s", start, lines, end)
}
