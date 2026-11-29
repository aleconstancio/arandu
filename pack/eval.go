package pack

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func loadEval(path string) (Eval, error) {
	f, err := os.Open(path)
	if err != nil {
		return Eval{}, fmt.Errorf("read: %w", err)
	}
	defer func() { _ = f.Close() }()

	e := Eval{
		Name: filepath.Base(path),
		Path: path,
	}
	scanner := bufio.NewScanner(f)
	line := 0
	for scanner.Scan() {
		line++
		raw := scanner.Bytes()
		if len(raw) == 0 {
			continue
		}
		var fix Fixture
		if err := json.Unmarshal(raw, &fix); err != nil {
			return Eval{}, fmt.Errorf("parse line %d: %w", line, err)
		}
		e.Fixtures = append(e.Fixtures, fix)
	}
	if err := scanner.Err(); err != nil {
		return Eval{}, fmt.Errorf("scan: %w", err)
	}
	return e, nil
}
