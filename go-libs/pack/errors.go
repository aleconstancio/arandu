package pack

import "fmt"

// Error is a structured pack-loading error. It follows the
// util/errors {Op, Msg, Err} convention used across the Thoth Go libraries.
type Error struct {
	Op   string
	Msg  string
	Err  error
	Path string
}

func (e *Error) Error() string {
	if e.Path != "" {
		if e.Err != nil {
			return fmt.Sprintf("pack %s: %s: %s: %v", e.Op, e.Path, e.Msg, e.Err)
		}
		return fmt.Sprintf("pack %s: %s: %s", e.Op, e.Path, e.Msg)
	}
	if e.Err != nil {
		return fmt.Sprintf("pack %s: %s: %v", e.Op, e.Msg, e.Err)
	}
	return fmt.Sprintf("pack %s: %s", e.Op, e.Msg)
}

func (e *Error) Unwrap() error { return e.Err }
