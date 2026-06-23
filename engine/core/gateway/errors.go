package gateway

import "errors"

var (
	// ErrToolNotFound is returned when a tool name is not in the registry.
	ErrToolNotFound = errors.New("tool not found")

	// ErrToolExecutionFailed is returned when a tool handler returns an error.
	ErrToolExecutionFailed = errors.New("tool execution failed")

	// ErrMaxRoundsExceeded is returned when the tool-calling loop exceeds maxRounds.
	ErrMaxRoundsExceeded = errors.New("max tool rounds exceeded")

	// ErrLLMCallFailed is returned when an LLM API call fails.
	ErrLLMCallFailed = errors.New("LLM call failed")
)
