package vcr

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
)

// RecordMode implements the type contract.
type RecordMode int

// ModeReplay and related constants.
const (
	ModeReplay      RecordMode = iota
	ModeRecord      RecordMode = iota
	ModePassthrough RecordMode = iota
)

// Recorder implements the type contract.
type Recorder struct {
	Mode        RecordMode
	CassetteDir string
	transport   http.RoundTripper
	mu          sync.Mutex
}

// NewRecorder creates a VCR HTTP RoundTripper.
func NewRecorder(mode RecordMode, cassetteDir string) *Recorder {
	return &Recorder{
		Mode:        mode,
		CassetteDir: cassetteDir,
		transport:   http.DefaultTransport,
	}
}

// RoundTrip implements the method contract.
func (r *Recorder) RoundTrip(req *http.Request) (*http.Response, error) {
	switch r.Mode {
	case ModeReplay:
		key, err := requestKey(req)
		if err != nil {
			return nil, err
		}
		return r.replay(key)
	case ModeRecord:
		key, err := requestKey(req)
		if err != nil {
			return nil, err
		}
		return r.record(req, key)
	case ModePassthrough:
		return r.transport.RoundTrip(req)
	default:
		return r.transport.RoundTrip(req)
	}
}

func (r *Recorder) replay(key string) (*http.Response, error) {
	c, err := LoadCassette(r.CassetteDir, key)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("cassette %s not found at %s", key, r.CassetteDir)
		}
		return nil, fmt.Errorf("load cassette %s: %w", key, err)
	}

	resp := &http.Response{
		Status:        c.Response.StatusCode,
		StatusCode:    c.Response.Status,
		Proto:         c.Response.Proto,
		ProtoMajor:    1,
		ProtoMinor:    1,
		Header:        make(http.Header),
		Body:          io.NopCloser(bytes.NewBufferString(c.Response.Body)),
		ContentLength: int64(len(c.Response.Body)),
	}

	for k, v := range c.Response.Headers {
		resp.Header.Set(k, v)
	}

	return resp, nil
}

func (r *Recorder) record(req *http.Request, key string) (*http.Response, error) {
	reqBody, err := readRequestBody(req)
	if err != nil {
		return nil, fmt.Errorf("read request body: %w", err)
	}

	resp, err := r.transport.RoundTrip(req)
	if err != nil {
		return nil, err
	}

	respBody, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		return nil, fmt.Errorf("read response body: %w", err)
	}

	respHeaders := make(map[string]string)
	for k := range resp.Header {
		respHeaders[k] = resp.Header.Get(k)
	}

	reqHeaders := make(map[string]string)
	for k := range req.Header {
		if isSensitiveHeader(k) {
			reqHeaders[k] = "[REDACTED]"
		} else {
			reqHeaders[k] = req.Header.Get(k)
		}
	}

	c := &Cassette{
		Request: CassetteRequest{
			Method:  req.Method,
			URL:     req.URL.String(),
			Headers: reqHeaders,
			Body:    string(reqBody),
		},
		Response: CassetteResponse{
			Status:     resp.StatusCode,
			StatusCode: resp.Status,
			Proto:      resp.Proto,
			Headers:    respHeaders,
			Body:       string(respBody),
		},
	}

	r.mu.Lock()
	saveErr := SaveCassette(r.CassetteDir, key, c)
	r.mu.Unlock()
	if saveErr != nil {
		return nil, fmt.Errorf("save cassette: %w", saveErr)
	}

	resp.Body = io.NopCloser(bytes.NewBuffer(respBody))
	return resp, nil
}

func isSensitiveHeader(name string) bool {
	switch strings.ToLower(name) {
	case "authorization", "x-goog-api-key", "x-api-key", "api-key", "x-auth-token", "cookie", "set-cookie":
		return true
	default:
		return false
	}
}

func requestKey(req *http.Request) (string, error) {
	body, err := readRequestBody(req)
	if err != nil {
		return "", fmt.Errorf("read request body: %w", err)
	}
	h := sha256.Sum256([]byte(req.Method + "\x00" + req.URL.String() + "\x00" + string(body)))
	return fmt.Sprintf("%x", h[:16]), nil
}

func readRequestBody(req *http.Request) ([]byte, error) {
	if req.Body == nil || req.Body == http.NoBody {
		return nil, nil
	}

	body, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}
	_ = req.Body.Close()

	req.Body = io.NopCloser(bytes.NewBuffer(body))
	return body, nil
}
