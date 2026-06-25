# Talos Platform Consolidation Design

> Comprehensive restructuring to create a clean, consistent, and well-documented platform.

## Overview

This design addresses three major areas of the Talos project:
1. **Package Structure Consolidation** - Fix inconsistencies and boundary violations
2. **API Layer Standardization** - Create clean, consistent REST APIs
3. **Documentation Synchronization** - Update all documentation to match reality

## Current State Analysis

### Critical Issues Identified

1. **Package Name Mismatches**: Directory names don't match package names
   - `engine/classify` → package `intelligence`
   - `engine/core/context` → package `maat`
   - `behavior/persona` → package `minotaur`

2. **Architectural Boundary Violations**: Core depends on extensions/behavior
   - `engine/core/context` imports `extensions/compliance`
   - `engine/core/agent` imports `behavior/persona`
   - `engine/memory` imports `engine/providers/llmiface`

3. **Documentation Drift**: README.md describes completely outdated structure
   - Lists `core/`, `providers/`, `infra/` (actual: `engine/core/`, `engine/providers/`, `minos/`)
   - Missing `talos/` SDK package, `security/`, `examples/`

4. **Ghost Directories**: `util/middleware/` contains only doc.go, no Go code

5. **Duplicate Code**: `cmd/talos/pack.go` and `cmd/talos-pack/main.go` are near-identical

6. **API Inconsistencies**: No OpenAPI spec, inconsistent error responses

## Design Decisions

### Package Structure Approach

**Decision**: Rename directories to match package names for consistency.

**Rationale**: 
- Go convention dictates package name should match last element of import path
- Import aliases obscure code location
- Consistent naming reduces cognitive load

**Trade-offs**:
- Requires updating all imports (mechanical but extensive)
- May break external consumers during transition
- But creates long-term consistency

### Boundary Violation Resolution

**Decision**: Extract interfaces into core packages, implement in behavior/extensions.

**Rationale**:
- Inverts dependencies (core defines interfaces, others implement)
- Maintains clean architecture boundaries
- Allows core to be tested independently

**Implementation**:
- `engine/core/compliance/` - Interface for PII anonymization
- `engine/core/persona/` - Interface for persona selection
- `engine/memory/recall/` - Interface for LLM-based compilation

### API Standardization

**Decision**: Version API with `/v1/` prefix, add `agent_id` path parameter.

**Rationale**:
- Supports multi-agent deployments
- Clean URL structure without `/api/` prefix
- Consistent with REST conventions

**Changes**:
- `/api/v1/agent/chat` → `/v1/agents/{agent_id}/chat`
- Add typed request/response structs
- Standardize error responses with error codes

### Documentation Strategy

**Decision**: Fix documentation in place, create OpenAPI spec, add developer guides.

**Rationale**:
- Documentation should reflect current reality
- OpenAPI enables code generation and testing
- Developer guides reduce onboarding friction

## Implementation Plan

### Phase 1: Package Name Fixes (High Priority)

**Goal**: Align directory names with package names.

**Tasks**:
1. Rename `engine/classify` → `engine/intelligence` (package stays `intelligence`)
2. Rename `engine/core/context` → `engine/core/maat` (package stays `maat`)
3. Rename `behavior/persona` → `behavior/minotaur` (package stays `minotaur`)
4. Update all imports across the codebase
5. Run tests to verify no regressions

**Dependencies**: None
**Risk**: Medium (import updates are mechanical but extensive)

### Phase 2: Boundary Violation Resolution (High Priority)

**Goal**: Invert dependencies so core doesn't depend on extensions/behavior.

**Tasks**:
1. Create `engine/core/compliance/` with interface definitions
2. Create `engine/core/persona/` with interface definitions
3. Update `extensions/compliance` to implement core interface
4. Update `behavior/minotaur` to implement core interface
5. Update `engine/core/maat` to use compliance interface
6. Update `engine/core/agent` to use persona interface

**Dependencies**: Phase 1 complete
**Risk**: Medium (interface extraction requires careful design)

### Phase 3: Ghost Directory Cleanup (Medium Priority)

**Goal**: Remove empty directories and consolidate utilities.

**Tasks**:
1. Remove `util/middleware/` (empty, all code in minos)
2. Move `util/vcr/` to `engine/providers/shared/vcr/` (logical location)
3. Update imports for vcr package
4. Remove empty `util/` directory if no other contents

**Dependencies**: None
**Risk**: Low (mechanical changes)

### Phase 4: Pack CLI Deduplication (Medium Priority)

**Goal**: Eliminate duplicate pack CLI code.

**Tasks**:
1. Create `extensions/packs/cli/` package with shared implementation
2. Extract common types and functions from `cmd/talos/pack.go`
3. Extract common types and functions from `cmd/talos-pack/main.go`
4. Update both binaries to import from shared package
5. Remove duplicate code

**Dependencies**: None
**Risk**: Low (code consolidation)

### Phase 5: API Structure Standardization (High Priority)

**Goal**: Create consistent, versioned API endpoints.

**Tasks**:
1. Define new route structure with `/v1/agents/{agent_id}/` prefix
2. Update `apps/talos-agentd` router configuration
3. Add path parameter extraction for `agent_id`
4. Maintain backward compatibility during transition
5. Update API documentation

**Dependencies**: None
**Risk**: Medium (API changes may affect clients)

### Phase 6: Typed Request/Response Structs (High Priority)

**Goal**: Create strongly-typed API contracts.

**Tasks**:
1. Create `apps/talos-agentd/api/types.go` with all request/response types
2. Add JSON tags and validation tags
3. Update handlers to use typed structs
4. Add swagger/jsonschema annotations
5. Generate OpenAPI spec from types

**Dependencies**: Phase 5 complete
**Risk**: Low (additive changes)

### Phase 7: Error Response Standardization (High Priority)

**Goal**: Consistent error responses across all endpoints.

**Tasks**:
1. Create `apps/talos-agentd/api/errors.go` with error types
2. Define error codes and response structure
3. Update all handlers to use standardized errors
4. Add error documentation to API spec

**Dependencies**: Phase 6 complete
**Risk**: Low (additive changes)

### Phase 8: OpenAPI Specification (Medium Priority)

**Goal**: Generate comprehensive API documentation.

**Tasks**:
1. Create `docs/openapi.yaml` manually or via code generation
2. Document all endpoints, parameters, and responses
3. Add authentication requirements
4. Include examples for common workflows
5. Set up CI to validate spec stays current

**Dependencies**: Phases 5-7 complete
**Risk**: Low (documentation only)

### Phase 9: README.md Structure Fix (High Priority)

**Goal**: Update repository structure to match actual layout.

**Tasks**:
1. Rewrite Repository Structure section with correct paths
2. Update Go Libraries table with current import paths
3. Remove references to moved packages (infra/, etc.)
4. Add documentation for talos/, security/, examples/
5. Verify all links and references

**Dependencies**: Phases 1-4 complete
**Risk**: Low (documentation only)

### Phase 10: Architecture Documentation Update (Medium Priority)

**Goal**: Keep architecture docs current with codebase.

**Tasks**:
1. Update `docs/architecture.md` with actual structure
2. Document talos/ SDK package and public API
3. Add engine/core/tool/ package documentation
4. Document engine/core/agent/ sub-packages
5. Add security/ and examples/ documentation

**Dependencies**: Phase 9 complete
**Risk**: Low (documentation only)

### Phase 11: Developer Guides (Medium Priority)

**Goal**: Create comprehensive developer documentation.

**Tasks**:
1. Create `docs/getting-started.md` with setup instructions
2. Create `docs/integration.md` for library consumers
3. Create `docs/api-reference.md` from OpenAPI spec
4. Create `docs/architecture-guide.md` explaining component interactions
5. Add examples and code samples

**Dependencies**: Phases 9-10 complete
**Risk**: Low (documentation only)

### Phase 12: AGENTS.md Update (Low Priority)

**Goal**: Keep agent configuration current.

**Tasks**:
1. Update module list to match actual structure
2. Remove references to moved packages
3. Add missing modules (talos/, security/, examples/)
4. Verify routing rules are current

**Dependencies**: All other phases complete
**Risk**: Low (configuration only)

## Success Metrics

1. **Package Consistency**: All directory names match package names
2. **Clean Boundaries**: No core packages depend on extensions/behavior
3. **API Consistency**: All endpoints follow `/v1/agents/{agent_id}/` pattern
4. **Documentation Accuracy**: README.md matches actual structure
5. **OpenAPI Coverage**: 100% of endpoints documented
6. **Test Coverage**: All changes covered by tests

## Risk Mitigation

1. **Backward Compatibility**: Maintain old API endpoints during transition with deprecation headers
2. **Import Updates**: Use IDE refactoring tools for mechanical changes
3. **Testing**: Run full test suite after each phase
4. **Rollback Plan**: Each phase is independently revertible
5. **External Consumers**: Notify Maze/Vico teams of breaking changes

## Timeline Estimate

- **Phase 1-2**: 2-3 hours (package fixes + boundary violations)
- **Phase 3-4**: 1-2 hours (cleanup + deduplication)
- **Phase 5-8**: 3-4 hours (API standardization)
- **Phase 9-12**: 2-3 hours (documentation)
- **Total**: 8-12 hours for complete consolidation

## Next Steps

1. Begin with Phase 1 (Package Name Fixes)
2. Run tests after each change
3. Update documentation as changes are made
4. Coordinate with consumers for breaking changes
