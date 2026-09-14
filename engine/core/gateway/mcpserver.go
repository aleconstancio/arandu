package gateway

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"sync"
)

// MCPServer exposes a ToolRegistry over the Model Context Protocol (MCP).
// It handles JSON-RPC 2.0 requests for initialize, tools/list, and tools/call.
type MCPServer struct {
	registry *DefaultToolRegistry
	logger   *slog.Logger
}

// NewMCPServer creates an MCPServer backed by the given registry.
func NewMCPServer(registry *DefaultToolRegistry) *MCPServer {
	return &MCPServer{
		registry: registry,
		logger:   slog.Default().With("component", "mcp-server"),
	}
}

// mcp JSON-RPC types (server-side).

type jsonrpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type jsonrpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *jsonrpcError   `json:"error,omitempty"`
}

type jsonrpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type mcpTool struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"inputSchema"`
}

type mcpListToolsResult struct {
	Tools []mcpTool `json:"tools"`
}

type mcpCallToolParams struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments,omitempty"`
}

type mcpContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type mcpCallToolResult struct {
	Content []mcpContent `json:"content"`
	IsError bool         `json:"isError,omitempty"`
}

// ServeStdio reads JSON-RPC requests from stdin and writes responses to stdout.
// It blocks until ctx is cancelled.
func (s *MCPServer) ServeStdio(ctx context.Context) error {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	for scanner.Scan() {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		resp := s.handleRequest(line)
		if resp != nil {
			respJSON, err := json.Marshal(resp)
			if err != nil {
				s.logger.Error("marshal response", "error", err)
				continue
			}
			_, _ = fmt.Fprintf(os.Stdout, "%s\n", respJSON)
		}
	}

	return scanner.Err()
}

// ServeHTTP starts an HTTP server that accepts JSON-RPC requests via POST.
func (s *MCPServer) ServeHTTP(addr string) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleHTTP)
	s.logger.Info("MCP HTTP server starting", "addr", addr)
	return http.ListenAndServe(addr, mux)
}

func (s *MCPServer) handleHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "failed to read body", http.StatusBadRequest)
		return
	}

	resp := s.handleRequest(body)
	if resp == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func (s *MCPServer) handleRequest(raw []byte) *jsonrpcResponse {
	var req jsonrpcRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		return &jsonrpcResponse{
			JSONRPC: "2.0",
			Error: &jsonrpcError{
				Code:    -32700,
				Message: fmt.Sprintf("parse error: %v", err),
			},
		}
	}

	switch req.Method {
	case "initialize":
		return s.handleInitialize(req)
	case "notifications/initialized":
		return nil // notification, no response
	case "tools/list":
		return s.handleToolsList(req)
	case "tools/call":
		return s.handleToolsCall(req)
	default:
		return &jsonrpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &jsonrpcError{
				Code:    -32601,
				Message: fmt.Sprintf("method not found: %s", req.Method),
			},
		}
	}
}

func (s *MCPServer) handleInitialize(req jsonrpcRequest) *jsonrpcResponse {
	result := map[string]any{
		"protocolVersion": "2024-11-05",
		"capabilities": map[string]any{
			"tools": map[string]any{},
		},
		"serverInfo": map[string]string{
			"name":    "arandu-mcp-server",
			"version": "0.1.0",
		},
	}
	return &jsonrpcResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result:  result,
	}
}

func (s *MCPServer) handleToolsList(req jsonrpcRequest) *jsonrpcResponse {
	tools := s.registry.List()
	mcpTools := make([]mcpTool, 0, len(tools))

	for _, tool := range tools {
		schemaJSON, err := json.Marshal(tool.Schema())
		if err != nil {
			s.logger.Warn("marshal schema", "tool", tool.Name(), "error", err)
			schemaJSON = []byte(`{}`)
		}

		mcpTools = append(mcpTools, mcpTool{
			Name:        tool.Name(),
			Description: tool.Description(),
			InputSchema: schemaJSON,
		})
	}

	result := mcpListToolsResult{Tools: mcpTools}
	return &jsonrpcResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result:  result,
	}
}

func (s *MCPServer) handleToolsCall(req jsonrpcRequest) *jsonrpcResponse {
	var params mcpCallToolParams
	if err := json.Unmarshal(req.Params, &params); err != nil {
		return &jsonrpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &jsonrpcError{
				Code:    -32602,
				Message: fmt.Sprintf("invalid params: %v", err),
			},
		}
	}

	tool, ok := s.registry.Get(params.Name)
	if !ok {
		return &jsonrpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &jsonrpcError{
				Code:    -32602,
				Message: fmt.Sprintf("unknown tool: %s", params.Name),
			},
		}
	}

	result, err := tool.Execute(context.Background(), params.Arguments)
	if err != nil {
		return &jsonrpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &jsonrpcError{
				Code:    -32603,
				Message: fmt.Sprintf("tool error: %v", err),
			},
		}
	}

	content := string(result.Output)
	callResult := mcpCallToolResult{
		Content: []mcpContent{
			{Type: "text", Text: content},
		},
		IsError: result.IsError,
	}

	return &jsonrpcResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result:  callResult,
	}
}

// MCPServerTestHelper provides methods for testing the MCP server without
// spawning real processes.
type MCPServerTestHelper struct {
	Server *MCPServer
	mu     sync.Mutex
}

// NewMCPServerTestHelper creates a test helper for MCPServer.
func NewMCPServerTestHelper(registry *DefaultToolRegistry) *MCPServerTestHelper {
	return &MCPServerTestHelper{
		Server: NewMCPServer(registry),
	}
}

// HandleRequest processes a raw JSON-RPC request and returns the response bytes.
func (h *MCPServerTestHelper) HandleRequest(raw []byte) []byte {
	h.mu.Lock()
	defer h.mu.Unlock()

	resp := h.Server.handleRequest(raw)
	if resp == nil {
		return nil
	}
	b, _ := json.Marshal(resp)
	return b
}
