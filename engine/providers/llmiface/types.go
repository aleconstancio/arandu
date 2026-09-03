// Package llmiface provides platform-agnostic interfaces for LLM interactions.
// It defines the LLMClient interface, message types, tool definitions, and
// a provider registry for dynamically selecting LLM backends.
//
// Domain types are re-exported as type aliases from the domain package.
// The domain package is the canonical source; llmiface aliases exist for
// backward compatibility.
package llmiface

import "github.com/aleconstancio/arandu/v2/domain"

// Type aliases — canonical definitions live in the domain package.
type ToolCall = domain.ToolCall
type FunctionCall = domain.FunctionCall
type Completion = domain.Completion
type Usage = domain.Usage
type ToolResult = domain.ToolResult
type Function = domain.Function
type ToolCategory = domain.ToolCategory
type ToolDefinition = domain.ToolDefinition

// LLM types — canonical definitions live in the domain package.
type LLMClient = domain.LLMClient
type Message = domain.Message
type RequestOptions = domain.RequestOptions
type StreamChunk = domain.StreamChunk
type ProviderConfig = domain.ProviderConfig
type ModelInfo = domain.ModelInfo

const (
	CategoryInternal   = domain.CategoryInternal
	CategoryBrowser    = domain.CategoryBrowser
	CategoryCompliance = domain.CategoryCompliance
	CategoryMemory     = domain.CategoryMemory
	CategoryMCP        = domain.CategoryMCP
)
