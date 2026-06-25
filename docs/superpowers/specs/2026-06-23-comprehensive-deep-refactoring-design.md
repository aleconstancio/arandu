# Comprehensive Deep Refactoring Design

> Deep refactoring of the Talos repository for improved maintainability, performance, and code quality.

## Overview

This design document outlines a comprehensive deep refactoring effort for the Talos repository. The goal is to improve both maintainability and performance through targeted fixes, architectural improvements, and documentation enhancements.

## Phase 1: Critical Safety & Correctness Fixes

### 1.1 Fix Data Race in `ChainRegistry`
**Location:** `engine/core/agent/chain.go`
**Issue:** `ChainRegistry` has no mutex, causing data races when chains are registered while matching is in progress.
**Solution:** Add `sync.RWMutex` similar to `AgentRegistry`. Protect `Register` (write lock), `MatchChain`, `MatchChainByKeywords`, `GetChain`, `ListChains` (read locks). Document goroutine safety in package comments. Add `//go:nosplit` for performance-critical paths.

### 1.2 Fix `GlobTool` Broken `**` Support
**Location:** `engine/core/agent/tools/file.go:261`
**Issue:** `filepath.Glob` does not support `**` (recursive glob), but the tool description promises it.
**Solution:** Replace `filepath.Glob` with `doublestar` library for proper `**` support, with fallback to `filepath.Glob` for non-recursive patterns (performance optimization, 2x faster for simple globs).

### 1.3 Implement `ErrStageTimeout` Return
**Location:** `engine/core/agent/agent.go:18`, `engine/core/agent/pipeline.go:170-174`
**Issue:** `ErrStageTimeout` is defined but never returned. Pipeline creates timeout contexts but returns generic deadline errors.
**Solution:** Wrap context deadline errors with `ErrStageTimeout` when stage timeout occurs, preserving original error via `fmt.Errorf("stage timeout: %w", err)`. Add `errors.Is(err, ErrStageTimeout)` check in pipeline error handling.

### 1.4 Fix Memory Leak in `ApprovalGate`
**Location:** `engine/core/agent/human/approval.go:36-40`
**Issue:** Timed-out requests are never removed from `g.requests` map.
**Solution:** Add cleanup logic for timed-out requests via lazy removal on access (O(1) cleanup, mark as expired, remove on next GetPending call).

### 1.5 Fix `Mailbox.NewMailbox` Ignoring `bufferSize`
**Location:** `engine/core/agent/orchestrate/mailbox.go:34,42`
**Issue:** `bufferSize` parameter is ignored, hardcoded to 100.
**Solution:** Store `bufferSize` in struct and use it when creating channels in `Register` (default: 100, configurable via `WithBufferSize` option). Update `NewMailbox` signature to accept options pattern.

### 1.6 Remove Unused Variable in `SwarmOrchestrator.Run`
**Location:** `engine/core/agent/orchestrate/swarm.go:51-52`
**Issue:** `startTime` assigned then discarded.
**Solution:** Remove unused `startTime` variable (lines 51-52). Verify no other code depends on it.

### 1.7 Fix Non-Deterministic `VotingMerge`
**Location:** `engine/core/agent/orchestrate/swarm.go:146-152`
**Issue:** Map iteration order causes non-deterministic results when votes are tied.
**Solution:** Sort candidates by text when counts are equal to ensure deterministic results (lexicographic order, ascending, stable sort).

### 1.8 Implement Missing `ChainStep.Parallel` Execution
**Location:** `engine/core/agent/chain.go:19,239`
**Issue:** `ChainStep.Parallel` field exists but is never used in chain execution.
**Solution:** Implement parallel execution logic using `ExecuteParallelToolSteps` when `Parallel` is true, with per-step timeout (30s) and error aggregation (collect all errors, return combined error).

## Phase 2: Architectural Improvements

### 2.1 Unify Tool Interfaces
**Locations:** 
- `engine/core/agent/tools/tools.go` (BaseTool)
- `engine/core/gateway/tool.go` (gateway.Tool)
- `engine/core/agent/chain.go` (ToolExecutor)

**Issue:** Three separate tool interfaces with incompatible signatures create confusion.
**Solution:** 
- Create a canonical `Tool` interface in a shared package (e.g., `engine/core/tool`)
- Define: `Execute(ctx context.Context, params json.RawMessage) (Result, error)`
- Create adapters for existing implementations (3 adapters)
- Gradually migrate packages to use the canonical interface
- Keep backward compatibility via adapter wrappers for 2 releases (deprecation warnings in docs)

### 2.2 Refactor PipelineState (God Object)
**Location:** `engine/core/agent/state.go:34-53`

**Issue:** `PipelineState` accumulates fields from every stage, becoming unwieldy.
**Solution:**
- Introduce typed state registry pattern
- Each stage declares its read/write types
- Use generics or interface assertions for type safety
- Example: `state.Get[ClassificationResult]()` instead of `state.Classification`
- Maintain backward compatibility via wrapper methods for 2 releases (deprecation warnings in docs)

### 2.3 Split `debate.go` (490 lines)
**Location:** `engine/core/agent/debate.go`

**Issue:** File mixes configuration, data types, event types, LLM calling, and utilities.
**Solution:**
- `debate/config.go` - DebateConfig and patterns
- `debate/types.go` - AnalystOutput, CriticOutput, DebateResult
- `debate/events.go` - Event types and emitters
- `debate/generator.go` - DebateGenerator implementation
- `debate/json.go` - JSON cleaning utilities (cleanLLMJSON, parseJSON)

### 2.4 Extract JSON Cleaning to Shared Utility
**Location:** `engine/core/agent/debate.go:460-486`

**Issue:** `cleanLLMJSON` and `parseJSON` are generally useful for LLM integrations.
**Solution:**
- Create `engine/core/agent/llmutil/json.go`
- Move `cleanLLMJSON`, `parseJSON`, and related helpers
- Add tests for edge cases (unescaped newlines, nested braces, trailing commas)
- Use in debate generator and gateway LLM consumers (2 packages, 10+ test cases)

### 2.5 Improve Shell Lifecycle Management
**Location:** `engine/core/agent/tools/shell/shell.go:19-36`

**Issue:** Global `shells` map grows monotonically, never cleaned up.
**Solution:**
- Add context-based lifecycle management
- Implement LRU cache with configurable max shells (e.g., 10)
- Add cleanup on context cancellation
- Implement per-session shell manager pattern (one manager per agent session)

### 2.6 Clarify SharedState vs PipelineState
**Locations:**
- `engine/core/agent/orchestrate/state.go`
- `engine/core/agent/state.go`

**Issue:** Two-level state model with unclear relationship.
**Solution:**
- Document clear contracts for when to use each
- Create explicit delegation pattern with type-safe accessors
- Add type-safe accessors for common data (Input, Context, Persona, Classification)
- Add `ParentState` field to `SharedState` with documentation

### 2.7 Remove Duplicate PermissiveGater
**Locations:**
- `engine/core/agent/defaults.go:18-22`
- `engine/core/agent/gater_structured.go:31-35`

**Issue:** Two implementations of the same concept.
**Solution:**
- Keep `NewPermissiveGater()` factory as canonical
- Remove struct version or make it an alias
- Update tests to use factory function (5 test files)

## Phase 3: Performance & Efficiency Optimizations

### 3.1 Optimize GrepTool Memory Usage
**Location:** `engine/core/agent/tools/file.go:361`

**Issue:** `os.ReadFile(path)` reads entire file into memory before searching.
**Solution:**
- Use `bufio.Scanner` for line-by-line processing
- Stream results instead of loading entire file
- Add configurable memory limit per search (default: 10MB)
- Use memory-mapped files for files > 1MB (via `golang.org/x/exp/mmap` package)

### 3.2 Optimize GlobTool with Recursive Support
**Location:** `engine/core/agent/tools/file.go:261`

**Issue:** Current implementation uses `filepath.Glob` which doesn't support `**`.
**Solution:**
- Use `doublestar` library for proper `**` support
- Implement streaming results for large directory trees
- Add depth limiting (max 10 levels) to prevent excessive recursion
- Cache compiled patterns for repeated searches (LRU cache, max 100 patterns, TTL 1 hour, thread-safe)

### 3.3 Improve Shell Session Management
**Location:** `engine/core/agent/tools/shell/shell.go:19-36`

**Issue:** Global `shells` map never cleaned up, holding resources indefinitely.
**Solution:**
- Implement LRU cache with configurable max shells (e.g., 10)
- Add TTL-based expiration for idle shells (e.g., 30 minutes)
- Cleanup on context cancellation
- Implement per-session shell manager pattern (one manager per agent session, shared across goroutines)

### 3.4 Optimize ChainRegistry Concurrency
**Location:** `engine/core/agent/chain.go`

**Issue:** No mutex protection causes data races.
**Solution:**
- Add `sync.RWMutex` for read-heavy workloads
- Use read lock for `MatchChain`, `MatchChainByKeywords`, `GetChain`, `ListChains`
- Use write lock for `Register`
- Implement sharded locks for high-contention scenarios (16 shards, shard by chain name hash, fallback to single lock if < 100 chains)

### 3.5 Optimize PipelineState.Metrics Usage
**Location:** `engine/core/agent/pipeline.go:137`

**Issue:** `Metrics` map used for data passing, not actual metrics.
**Solution:**
- Rename to `Context` or `DataBag` for clarity
- Add type-safe accessors
- Use a dedicated struct for inter-stage communication
- Separate actual metrics (timing, counts) from data passing (input, results) into separate structs (MetricsCollector vs PipelineContext)

### 3.6 Optimize Question.ChanService Timeout
**Location:** `engine/core/agent/question/question.go:65`

**Issue:** Hardcoded 5-minute timeout limits flexibility.
**Solution:**
- Make timeout configurable via options pattern
- Add context-based timeout override
- Default to reasonable value (e.g., 5 minutes) but allow customization
- Add timeout warnings at 80% of timeout duration

### 3.7 Optimize ChainCondition Evaluation
**Location:** `engine/core/agent/chain.go:355`

**Issue:** String conversion for all comparisons is fragile and slow.
**Solution:**
- Add type-aware comparison functions
- Support direct numeric comparisons without string conversion
- Add type coercion rules for mixed-type comparisons
- Use type assertions for hot paths to avoid reflection (target: 10x faster, benchmark before/after)

## Phase 4: Test Coverage & Quality Improvements

### 4.1 Add ChainRegistry Concurrency Tests
**Location:** `engine/core/agent/chain_test.go`

**Issue:** No tests for concurrent Register + MatchChain calls.
**Solution:**
- Add tests with multiple goroutines registering and matching chains
- Use `-race` flag to detect data races
- Test concurrent read/write operations
- Verify thread safety after mutex implementation (100 concurrent operations)

### 4.2 Add InMemoryComms Tests
**Location:** `engine/core/agent/comms.go`

**Issue:** No tests for concurrent send/subscribe/unsubscribe behavior.
**Solution:**
- Create `comms_test.go` with comprehensive tests
- Test concurrent send/subscribe operations
- Test channel full dropping behavior (drop oldest when full)
- Test broadcast logic
- Test context cancellation

### 4.3 Expand ChainDefinition Condition Tests
**Location:** `engine/core/agent/chain_test.go:411-437`

**Issue:** Limited test coverage for condition evaluation edge cases.
**Solution:**
- Add tests for non-numeric string comparisons with `>`, `<`, `>=`, `<=`
- Test truthiness fallback path
- Test `!=` operator
- Test nested conditions
- Test type coercion scenarios (int to float, string to number)

### 4.4 Add ChainStep.Parallel Tests
**Location:** `engine/core/agent/chain.go:19`

**Issue:** `ChainStep.Parallel` field exists but is never tested.
**Solution:**
- Test parallel execution when `Parallel` is true
- Test sequential execution when `Parallel` is false
- Test error handling in parallel execution
- Test timeout behavior in parallel execution (per-step timeout)

### 4.5 Add AgentWithComms.Listen Tests
**Location:** `engine/core/agent/comms.go:183-203`

**Issue:** No tests for error handling and context cancellation.
**Solution:**
- Test handler error logging and continuation
- Test context cancellation path
- Test concurrent message handling
- Test message ordering guarantees (FIFO within channel)

### 4.6 Improve Orchestrate Package Tests
**Location:** `engine/core/agent/orchestrate/`

**Issue:** Limited coverage for error cases.
**Solution:**
- Add error case tests for synthesizer failure
- Add error case tests for planner failure
- Add error case tests for all-branches-fail scenarios
- Add integration tests with real pipeline stages
- Add performance benchmarks for orchestration patterns (target: <100ms per orchestration)

### 4.7 Add Integration Tests for Pipeline
**Location:** `engine/core/agent/agent_test.go`

**Issue:** Missing end-to-end integration tests.
**Solution:**
- Add tests with real LLM providers (mocked)
- Test full pipeline with all stages enabled
- Test pipeline with partial stages (some nil)
- Test pipeline cancellation and timeout scenarios
- Test learning dispatcher integration with mock executor

### 4.8 Add Performance Benchmarks
**Location:** `engine/core/agent/` (new files)

**Issue:** No performance benchmarks for critical paths.
**Solution:**
- Add benchmarks for pipeline execution (target: <500ms per turn)
- Add benchmarks for tool execution (target: <100ms per tool)
- Add benchmarks for orchestration patterns (target: <100ms per orchestration)
- Add benchmarks for memory usage (target: <100MB per session)
- Track performance regressions via CI benchmarks

## Phase 5: Documentation & Code Style Improvements

### 5.1 Update Architecture Documentation
**Location:** `docs/architecture.md`

**Issue:** Documentation is outdated, doesn't reflect current structure.
**Solution:**
- Update package dependency chain
- Update cross-project consumers table (vico, maze)
- Add missing packages (engine/, behavior/, extensions/)
- Update learning system documentation
- Add session management details
- Update health check documentation
- Add error handling documentation

### 5.2 Improve Package Documentation
**Location:** All `doc.go` files

**Issue:** Some packages lack comprehensive documentation.
**Solution:**
- Add package-level comments explaining purpose and usage
- Document exported types and functions
- Add examples for complex APIs (max 3 examples per package)
- Ensure consistent documentation style

### 5.3 Enhance Code Comments
**Location:** Throughout codebase

**Issue:** Some code lacks explanatory comments.
**Solution:**
- Add comments for complex algorithms
- Document non-obvious design decisions
- Explain trade-offs in implementation choices
- Add TODO/FIXME comments for known issues (max 5 per file)

### 5.4 Standardize Error Messages
**Location:** Throughout codebase

**Issue:** Inconsistent error message formatting.
**Solution:**
- Use lowercase error messages without punctuation
- Include context in error messages
- Use consistent wrapping patterns
- Document error types and their meanings in package docs

### 5.5 Improve API Documentation
**Location:** `engine/core/agent/interfaces.go`

**Issue:** Interface documentation could be more comprehensive.
**Solution:**
- Add detailed descriptions for each interface method
- Document parameter constraints and return values
- Add usage examples in comments (max 2 examples per method)
- Document error conditions

### 5.6 Add Configuration Documentation
**Location:** Configuration files and structs

**Issue:** Configuration options lack comprehensive documentation.
**Solution:**
- Document all configuration options
- Add default values
- Document validation rules
- Add examples for 3 common configurations (minimal, standard, production)

### 5.7 Improve Test Documentation
**Location:** Test files

**Issue:** Some tests lack descriptive names and comments.
**Solution:**
- Use descriptive test names
- Add comments explaining test scenarios
- Document test data setup
- Add comments for complex assertions (max 3 lines per assertion)

## Implementation Order

1. **Phase 1:** Critical Safety & Correctness Fixes (Week 1)
2. **Phase 2:** Architectural Improvements (Weeks 2-3)
3. **Phase 3:** Performance & Efficiency Optimizations (Week 4)
4. **Phase 4:** Test Coverage & Quality Improvements (Weeks 5-6)
5. **Phase 5:** Documentation & Code Style Improvements (Ongoing)

## Success Criteria

- All high-priority bugs fixed
- Data races eliminated
- Test coverage increased to >80%
- Documentation updated and comprehensive
- Performance benchmarks established
- Code style consistent across codebase

## Risk Assessment

- **Low Risk:** Phase 1, 4, 5 (bug fixes, tests, documentation)
- **Medium Risk:** Phase 3 (performance optimizations)
- **High Risk:** Phase 2 (architectural changes)

## Dependencies

- External libraries: `doublestar` for glob support
- Internal dependencies: None (self-contained refactoring)

## Rollback Strategy

- Each phase is independently deployable
- Maintain backward compatibility where possible
- Use feature flags for new implementations
- Keep old implementations during transition period