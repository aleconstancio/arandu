package lsp

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"sync"
)

// Diagnostic represents a language server diagnostic.
type Diagnostic struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Column  int    `json:"column"`
	Message string `json:"message"`
	Source  string `json:"source"`
	Severity int   `json:"severity"` // 1=Error, 2=Warning, 3=Info, 4=Hint
}

// Server represents a language server connection.
type Server struct {
	mu       sync.Mutex
	language string
	command  string
	args     []string
	running  bool
}

// Service manages multiple language server connections.
type Service interface {
	// Diagnostics returns diagnostics for a file or project.
	Diagnostics(ctx context.Context, filePath string) ([]Diagnostic, error)
	// SupportedLanguages returns configured languages.
	SupportedLanguages() []string
}

// MultiLSPService manages diagnostics from multiple language servers.
type MultiLSPService struct {
	mu      sync.RWMutex
	servers map[string]*Server
}

// NewService creates an LSP service with the given server configurations.
// Example: map[string]ServerConfig{"go": {Command: "gopls"}, "typescript": {Command: "typescript-language-server", Args: ["--stdio"]}}
func NewService(configs map[string]ServerConfig) *MultiLSPService {
	svc := &MultiLSPService{
		servers: make(map[string]*Server),
	}
	for lang, cfg := range configs {
		svc.servers[lang] = &Server{
			language: lang,
			command:  cfg.Command,
			args:     cfg.Args,
		}
	}
	return svc
}

// ServerConfig configures a language server.
type ServerConfig struct {
	Command string   `json:"command"`
	Args    []string `json:"args,omitempty"`
	Env     []string `json:"env,omitempty"`
}

func (s *MultiLSPService) Diagnostics(ctx context.Context, filePath string) ([]Diagnostic, error) {
	// Get servers without holding the lock during execution
	s.mu.RLock()
	servers := make(map[string]*Server, len(s.servers))
	for k, v := range s.servers {
		servers[k] = v
	}
	s.mu.RUnlock()

	// Try to find appropriate language server
	for _, server := range servers {
		diags, err := s.runDiagnostics(ctx, server, filePath)
		if err == nil && len(diags) > 0 {
			return diags, nil
		}
	}

	// Fallback: try go vet for Go files
	if len(servers) == 0 || filePath == "" {
		return s.runGoVet(ctx, filePath)
	}

	return nil, nil
}

func (s *MultiLSPService) SupportedLanguages() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

 langs := make([]string, 0, len(s.servers))
	for lang := range s.servers {
		langs = append(langs, lang)
	}
	return langs
}

func (s *MultiLSPService) runDiagnostics(ctx context.Context, server *Server, filePath string) ([]Diagnostic, error) {
	// For now, run the language server's check command
	switch server.language {
	case "go":
		return s.runGoVet(ctx, filePath)
	case "typescript":
		return s.runTSC(ctx, filePath)
	default:
		return nil, fmt.Errorf("unsupported language: %s", server.language)
	}
}

func (s *MultiLSPService) runGoVet(ctx context.Context, filePath string) ([]Diagnostic, error) {
	args := []string{"vet"}
	if filePath != "" {
		args = append(args, filePath)
	} else {
		args = append(args, "./...")
	}

	cmd := exec.CommandContext(ctx, "go", args...)
	output, err := cmd.CombinedOutput()
	if err == nil {
		return nil, nil
	}

	var diags []Diagnostic
	for _, line := range splitLines(string(output)) {
		if line == "" {
			continue
		}
		diags = append(diags, Diagnostic{
			File:    extractFile(line),
			Message: line,
			Source:  "go vet",
			Severity: 1,
		})
	}
	return diags, nil
}

func (s *MultiLSPService) runTSC(ctx context.Context, filePath string) ([]Diagnostic, error) {
	args := []string{"--noEmit", "--pretty", "false"}
	if filePath != "" {
		args = append(args, filePath)
	}

	cmd := exec.CommandContext(ctx, "npx", args...)
	output, err := cmd.CombinedOutput()
	if err == nil {
		return nil, nil
	}

	var diags []Diagnostic
	for _, line := range splitLines(string(output)) {
		if line == "" {
			continue
		}
		diags = append(diags, Diagnostic{
			File:    extractFile(line),
			Message: line,
			Source:  "tsc",
			Severity: 1,
		})
	}
	return diags, nil
}

func splitLines(s string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			lines = append(lines, s[start:i])
			start = i + 1
		}
	}
	if start < len(s) {
		lines = append(lines, s[start:])
	}
	return lines
}

func extractFile(line string) string {
	// Try to extract file path from error line
	for i := 0; i < len(line)-1; i++ {
		if line[i] == ':' {
			return line[:i]
		}
	}
	return ""
}

// MarshalJSON implements json.Marshaler for Diagnostic.
func (d Diagnostic) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		File         string `json:"file"`
		Line         int    `json:"line"`
		Column       int    `json:"column"`
		Message      string `json:"message"`
		Source       string `json:"source"`
		Severity     int    `json:"severity"`
		SeverityName string `json:"severity_name"`
	}{
		File:         d.File,
		Line:         d.Line,
		Column:       d.Column,
		Message:      d.Message,
		Source:       d.Source,
		Severity:     d.Severity,
		SeverityName: severityName(d.Severity),
	})
}

func severityName(sev int) string {
	switch sev {
	case 1:
		return "error"
	case 2:
		return "warning"
	case 3:
		return "info"
	case 4:
		return "hint"
	default:
		return "unknown"
	}
}
