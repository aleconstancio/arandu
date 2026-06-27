// Package prompt is a context engineering engine for assembling budgeted,
// grounded LLM prompts from relational data.
package prompt

import (
	"github.com/aleconstancio/talos/engine/core/prompt/promptcore"
)

// Re-export promptcore types for backward compatibility.
type ContextItem = promptcore.ContextItem
type BudgetReport = promptcore.BudgetReport
type GateStatus = promptcore.GateStatus
type GateResult = promptcore.GateResult
type GroundingResult = promptcore.GroundingResult
type AssembledContext = promptcore.AssembledContext
type ContextWindow = promptcore.ContextWindow
type Preamble = promptcore.Preamble
type GroundingRule = promptcore.GroundingRule
type Layer = promptcore.Layer
type Retriever = promptcore.Retriever
type Gate = promptcore.Gate
type Renderer = promptcore.Renderer
type ComplianceProfile = promptcore.ComplianceProfile
type DataLineageConfig = promptcore.DataLineageConfig
type AuditPolicy = promptcore.AuditPolicy

const (
	GatePass   = promptcore.GatePass
	GateBlock  = promptcore.GateBlock
	GateModify = promptcore.GateModify
)

func containsStr(s []string, val string) bool { return promptcore.ContainsStr(s, val) }

// Compile-time interface compliance checks.
var (
	_ Retriever    = (*StaticRetriever)(nil)
	_ Retriever    = (*PostgresRetriever)(nil)
	_ Retriever    = (*HibridoSearchRetriever)(nil)
	_ Retriever    = (*MemoryRetriever)(nil)
	_ Gate         = (*RegexGate)(nil)
	_ OutputGate   = (*OutputGateFunc)(nil)
	_ Renderer     = (*XMLRenderer)(nil)
	_ TokenCounter = (*SimpleTokenCounter)(nil)
	_ TokenCounter = (*TiktokenCounter)(nil)
)
