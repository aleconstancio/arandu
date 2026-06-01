package testutil

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
)

type RecordMode int

const (
	ModeReplay      RecordMode = iota
	ModeRecord      RecordMode = iota
	ModePassthrough RecordMode = iota
)

type Recorder struct {
	Mode       RecordMode
	CassetteDir string
	client      *http.Client
	mu          sync.Mutex
}

func NewRecorder(mode RecordMode, cassetteDir string) *Recorder {
	return &Recorder{
		Mode:        mode,
		CassetteDir: cassetteDir,
		client:      &http.Client{},
	}
}

func (r *Recorder) RoundTrip(req *http.Request) (*http.Response, error) {
	key := requestKey(req)

	switch r.Mode {
	case ModeReplay:
		return r.replay(key)
	case ModeRecord:
		return r.record(req, key)
	case ModePassthrough:
		return r.client.Do(req)
	default:
		return r.client.Do(req)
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
	r.mu.Lock()
	defer r.mu.Unlock()

	reqBody, err := readRequestBody(req)
	if err != nil {
		return nil, fmt.Errorf("read request body: %w", err)
	}

	resp, err := r.client.Do(req)
	if err != nil {
		return nil, err
	}

	respBody, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		return nil, fmt.Errorf("read response body: %w", err)
	}

	respHeaders := make(map[string]string)
	for k := range resp.Header {
		respHeaders[k] = resp.Header.Get(k)
	}

	reqHeaders := make(map[string]string)
	for k := range req.Header {
		reqHeaders[k] = req.Header.Get(k)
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

	if err := SaveCassette(r.CassetteDir, key, c); err != nil {
		return nil, fmt.Errorf("save cassette: %w", err)
	}

	resp.Body = io.NopCloser(bytes.NewBuffer(respBody))
	return resp, nil
}

func requestKey(req *http.Request) string {
	body, _ := readRequestBody(req)
	h := sha256.Sum256([]byte(req.Method + "\x00" + req.URL.String() + "\x00" + string(body)))
	return fmt.Sprintf("%x", h[:16])
}

func readRequestBody(req *http.Request) ([]byte, error) {
	if req.Body == nil || req.Body == http.NoBody {
		return nil, nil
	}

	body, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}
	req.Body.Close()

	req.Body = io.NopCloser(bytes.NewBuffer(body))
	return body, nil
}
