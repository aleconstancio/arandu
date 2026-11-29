package vcr

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Cassette implements the type contract.
type Cassette struct {
	Request  CassetteRequest  `json:"request"`
	Response CassetteResponse `json:"response"`
}

// CassetteRequest implements the type contract.
type CassetteRequest struct {
	Method  string            `json:"method"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers"`
	Body    string            `json:"body"`
}

// CassetteResponse implements the type contract.
type CassetteResponse struct {
	Status     int               `json:"status"`
	StatusCode string            `json:"status_code"`
	Proto      string            `json:"proto"`
	Headers    map[string]string `json:"headers"`
	Body       string            `json:"body"`
}

// SaveCassette writes a recorded HTTP cassette to dir.
func SaveCassette(dir, key string, c *Cassette) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal cassette: %w", err)
	}

	path := filepath.Join(dir, key+".json")
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return fmt.Errorf("create cassette dir: %w", err)
	}

	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("write cassette: %w", err)
	}

	return nil
}

// LoadCassette reads a recorded HTTP cassette from dir.
func LoadCassette(dir, key string) (*Cassette, error) {
	path := filepath.Join(dir, key+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read cassette %s: %w", key, err)
	}

	var c Cassette
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("unmarshal cassette %s: %w", key, err)
	}

	return &c, nil
}
