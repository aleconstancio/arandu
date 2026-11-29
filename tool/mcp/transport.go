package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/aleconstancio/arandu"
)

var (
	_ mcpTransport = (*stdioTransport)(nil)
	_ mcpTransport = (*httpTransport)(nil)
	_ mcpTransport = (*sseTransport)(nil)
)

type mcpTransport interface {
	execute(ctx context.Context, toolName string, args json.RawMessage) (json.RawMessage, error)
	listTools(ctx context.Context) ([]arandu.ToolDefinition, error)
	close() error
}

type jsonRPCRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int64           `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type jsonRPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int64           `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *jsonRPCError   `json:"error,omitempty"`
}

type jsonRPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *jsonRPCError) Error() string {
	return fmt.Sprintf("jsonrpc error %d: %s", e.Code, e.Message)
}

type mcpTool struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"inputSchema"`
}

type mcpListToolsResult struct {
	Tools []mcpTool `json:"tools"`
}

type mcpContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type mcpCallToolResult struct {
	Content []mcpContent `json:"content"`
	IsError bool         `json:"isError,omitempty"`
}

// parseToolList parses the raw JSON result from tools/list into ToolDefinitions.
func parseToolList(data []byte) ([]arandu.ToolDefinition, error) {
	var listResult mcpListToolsResult
	if err := json.Unmarshal(data, &listResult); err != nil {
		return nil, fmt.Errorf("unmarshal list result: %w", err)
	}

	tools := make([]arandu.ToolDefinition, 0, len(listResult.Tools))
	for _, mt := range listResult.Tools {
		tools = append(tools, arandu.ToolDefinition{
			Name:        mt.Name,
			Description: mt.Description,
			Parameters:  mt.InputSchema,
			Privilege:   arandu.PrivilegePrivileged,
		})
	}

	return tools, nil
}

// parseCallResult parses the raw JSON result from tools/call into a ToolResult.
func parseCallResult(data []byte) (arandu.ToolResult, error) {
	var callResult mcpCallToolResult
	if err := json.Unmarshal(data, &callResult); err != nil {
		return arandu.ToolResult{}, fmt.Errorf("unmarshal call result: %w", err)
	}

	if callResult.IsError {
		if len(callResult.Content) > 0 {
			return arandu.ToolResult{}, fmt.Errorf("tool error: %s", callResult.Content[0].Text)
		}
		return arandu.ToolResult{}, fmt.Errorf("tool returned error")
	}

	var content string
	if len(callResult.Content) > 0 {
		content = callResult.Content[0].Text
	}

	return arandu.ToolResult{
		Output: json.RawMessage(fmt.Sprintf("%q", content)),
		Trust:  arandu.TrustUntrustedExternal,
	}, nil
}

type stdioTransport struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout io.ReadCloser
	reader *bufio.Reader
	mu     sync.Mutex
	reqID  int64
}

func newStdioTransport(command string, env map[string]string) (*stdioTransport, error) {
	parts := strings.Fields(command)
	if len(parts) == 0 {
		return nil, fmt.Errorf("empty command")
	}

	cmd := exec.CommandContext(context.Background(), parts[0], parts[1:]...)
	cmd.Env = append(cmd.Env, os.Environ()...)
	for k, v := range env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("stdin pipe: %w", err)
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("stdout pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start command: %w", err)
	}

	t := &stdioTransport{
		cmd:    cmd,
		stdin:  stdin,
		stdout: stdout,
		reader: bufio.NewReader(stdout),
	}

	if err := t.initialize(context.Background()); err != nil {
		_ = t.close()
		return nil, fmt.Errorf("mcp initialize: %w", err)
	}

	return t, nil
}

func (t *stdioTransport) initialize(ctx context.Context) error {
	initParams := map[string]any{
		"protocolVersion": "2024-11-05",
		"capabilities":    map[string]any{},
		"clientInfo": map[string]string{
			"name":    "arandu-gateway",
			"version": "0.1.0",
		},
	}

	paramsJSON, err := json.Marshal(initParams)
	if err != nil {
		return fmt.Errorf("marshal init params: %w", err)
	}
	_, err = t.sendRequest(ctx, "initialize", paramsJSON)
	if err != nil {
		return fmt.Errorf("initialize request: %w", err)
	}

	if err := t.sendNotification(ctx, "notifications/initialized", nil); err != nil {
		slog.Default().Debug("init notification failed", "error", err)
	}
	return nil
}

func (t *stdioTransport) sendRequest(ctx context.Context, method string, params json.RawMessage) (json.RawMessage, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	t.mu.Lock()
	defer t.mu.Unlock()

	t.reqID++
	expectedID := t.reqID
	req := jsonRPCRequest{
		JSONRPC: "2.0",
		ID:      expectedID,
		Method:  method,
		Params:  params,
	}

	reqJSON, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	if _, err = t.stdin.Write(append(reqJSON, '\n')); err != nil {
		return nil, fmt.Errorf("write request: %w", err)
	}

	type readRes struct {
		line []byte
		err  error
	}
	for {
		ch := make(chan readRes, 1)
		go func() {
			line, rErr := t.reader.ReadBytes('\n')
			ch <- readRes{line: line, err: rErr}
		}()

		var res readRes
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case res = <-ch:
		}
		if res.err != nil {
			return nil, fmt.Errorf("read response: %w", res.err)
		}

		var resp jsonRPCResponse
		if err = json.Unmarshal(res.line, &resp); err != nil {
			continue
		}
		// Skip server notifications or mismatched IDs.
		if resp.ID != expectedID {
			continue
		}
		if resp.Error != nil {
			return nil, fmt.Errorf("jsonrpc error %d: %s", resp.Error.Code, resp.Error.Message)
		}
		return resp.Result, nil
	}
}

func (t *stdioTransport) sendNotification(ctx context.Context, method string, params json.RawMessage) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	t.mu.Lock()
	defer t.mu.Unlock()

	req := jsonRPCRequest{
		JSONRPC: "2.0",
		Method:  method,
		Params:  params,
	}

	reqJSON, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("marshal notification: %w", err)
	}

	if _, err := t.stdin.Write(append(reqJSON, '\n')); err != nil {
		return fmt.Errorf("write notification: %w", err)
	}

	return nil
}

func (t *stdioTransport) execute(ctx context.Context, toolName string, args json.RawMessage) (json.RawMessage, error) {
	params := map[string]any{
		"name":      toolName,
		"arguments": args,
	}

	paramsJSON, err := json.Marshal(params)
	if err != nil {
		return nil, fmt.Errorf("marshal params: %w", err)
	}

	result, err := t.sendRequest(ctx, "tools/call", paramsJSON)
	if err != nil {
		return nil, fmt.Errorf("tools/call: %w", err)
	}

	toolResult, err := parseCallResult(result)
	if err != nil {
		return nil, err
	}
	return toolResult.Output, nil
}

func (t *stdioTransport) listTools(ctx context.Context) ([]arandu.ToolDefinition, error) {
	result, err := t.sendRequest(ctx, "tools/list", nil)
	if err != nil {
		return nil, fmt.Errorf("tools/list: %w", err)
	}

	return parseToolList(result)
}

func (t *stdioTransport) close() error {
	if t.stdin != nil {
		_ = t.stdin.Close()
	}
	if t.stdout != nil {
		_ = t.stdout.Close()
	}
	if t.cmd != nil && t.cmd.Process != nil {
		_ = t.cmd.Process.Kill()
		_ = t.cmd.Wait()
	}
	return nil
}

type httpTransport struct {
	url     string
	headers map[string]string
	timeout time.Duration
	client  *http.Client
	mu      sync.Mutex
	reqID   int64
}

func newHTTPTransport(url string, headers map[string]string, timeout time.Duration) *httpTransport {
	return &httpTransport{
		url:     url,
		headers: headers,
		timeout: timeout,
		client:  &http.Client{Timeout: timeout},
	}
}

func (t *httpTransport) execute(ctx context.Context, toolName string, args json.RawMessage) (json.RawMessage, error) {
	params := map[string]any{
		"name":      toolName,
		"arguments": args,
	}

	paramsJSON, err := json.Marshal(params)
	if err != nil {
		return nil, fmt.Errorf("marshal params: %w", err)
	}

	result, err := t.sendRequest(ctx, "tools/call", paramsJSON)
	if err != nil {
		return nil, fmt.Errorf("tools/call: %w", err)
	}

	toolResult, err := parseCallResult(result)
	if err != nil {
		return nil, err
	}
	return toolResult.Output, nil
}

func (t *httpTransport) listTools(ctx context.Context) ([]arandu.ToolDefinition, error) {
	result, err := t.sendRequest(ctx, "tools/list", nil)
	if err != nil {
		return nil, fmt.Errorf("tools/list: %w", err)
	}

	return parseToolList(result)
}

func (t *httpTransport) sendRequest(ctx context.Context, method string, params json.RawMessage) (json.RawMessage, error) {
	t.mu.Lock()
	t.reqID++
	id := t.reqID
	t.mu.Unlock()

	req := jsonRPCRequest{
		JSONRPC: "2.0",
		ID:      id,
		Method:  method,
		Params:  params,
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, t.url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	for k, v := range t.headers {
		httpReq.Header.Set(k, v)
	}

	resp, err := t.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("http request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("http status %d: %s", resp.StatusCode, string(respBody))
	}

	var rpcResp jsonRPCResponse
	if err := json.Unmarshal(respBody, &rpcResp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}

	if rpcResp.Error != nil {
		return nil, fmt.Errorf("jsonrpc error %d: %s", rpcResp.Error.Code, rpcResp.Error.Message)
	}

	return rpcResp.Result, nil
}

func (t *httpTransport) close() error {
	return nil
}

type sseTransport struct {
	url     string
	headers map[string]string
	timeout time.Duration
	mu      sync.Mutex
	reqID   int64
}

func newSSETransport(url string, headers map[string]string, timeout time.Duration) *sseTransport {
	return &sseTransport{
		url:     url,
		headers: headers,
		timeout: timeout,
	}
}

func (t *sseTransport) execute(ctx context.Context, toolName string, args json.RawMessage) (json.RawMessage, error) {
	result, err := t.sendSSERequest(ctx, "tools/call", map[string]any{
		"name":      toolName,
		"arguments": args,
	})
	if err != nil {
		return nil, err
	}

	toolResult, err := parseCallResult(result)
	if err != nil {
		return nil, err
	}
	return toolResult.Output, nil
}

func (t *sseTransport) listTools(ctx context.Context) ([]arandu.ToolDefinition, error) {
	result, err := t.sendSSERequest(ctx, "tools/list", nil)
	if err != nil {
		return nil, fmt.Errorf("tools/list: %w", err)
	}

	return parseToolList(result)
}

func (t *sseTransport) sendSSERequest(ctx context.Context, method string, params any) (json.RawMessage, error) {
	t.mu.Lock()
	t.reqID++
	id := t.reqID
	t.mu.Unlock()

	var paramsJSON json.RawMessage
	if params != nil {
		pj, err := json.Marshal(params)
		if err != nil {
			return nil, fmt.Errorf("marshal params: %w", err)
		}
		paramsJSON = pj
	}

	req := jsonRPCRequest{
		JSONRPC: "2.0",
		ID:      id,
		Method:  method,
		Params:  paramsJSON,
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, t.url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "text/event-stream")
	for k, v := range t.headers {
		httpReq.Header.Set(k, v)
	}

	client := &http.Client{Timeout: t.timeout}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("http request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("http status %d: %s", resp.StatusCode, string(respBody))
	}

	var rpcResp jsonRPCResponse
	if err := json.Unmarshal(respBody, &rpcResp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}

	if rpcResp.Error != nil {
		return nil, fmt.Errorf("jsonrpc error %d: %s", rpcResp.Error.Code, rpcResp.Error.Message)
	}

	return rpcResp.Result, nil
}

func (t *sseTransport) close() error {
	return nil
}
