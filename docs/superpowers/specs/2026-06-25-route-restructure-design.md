# Design: Standardize API Routes with /v1/agents/{agent_id}/ Prefix

## Overview

Restructure talos-agentd API routes from `/api/v1/agent/` to `/v1/agents/{agent_id}/` to support multi-agent deployments and follow REST conventions. This is a pure route structure change with no behavioral changes.

## Current State

Routes in `server/server.go`:
- `/api/v1/agent/chat` (POST)
- `/api/v1/agent/chat/{sessionID}/stream` (GET)
- `/api/v1/agent/sessions` (GET)
- `/api/v1/agent/sessions/{sessionID}` (GET)
- `/api/v1/agent/tools/register` (POST)
- `/api/v1/agent/tools` (GET)
- `/api/v1/agent/tools/{name}` (DELETE)

All routes are under auth middleware that extracts `organization_id` from JWT.

## New Route Structure

New routes with `/v1/agents/{agent_id}/` prefix:
- `/v1/agents/{agent_id}/chat` (POST)
- `/v1/agents/{agent_id}/chat/{sessionID}/stream` (GET)
- `/v1/agents/{agent_id}/sessions` (GET)
- `/v1/agents/{agent_id}/sessions/{sessionID}` (GET)
- `/v1/agents/{agent_id}/tools/register` (POST)
- `/v1/agents/{agent_id}/tools` (GET)
- `/v1/agents/{agent_id}/tools/{name}` (DELETE)

Old routes remain for backward compatibility with deprecation headers.

## Implementation Plan

### Step 1: Add agent_id to context

Create helper functions in `handler/errors.go`:
- `setAgentID(ctx, agentID) context.Context` - stores agent_id in context
- `getAgentID(ctx) string` - retrieves agent_id from context

### Step 2: Update handlers to extract agent_id

Modify each handler to:
1. Extract `agent_id` from URL path using `chi.URLParam(r, "agent_id")`
2. Store it in request context
3. Continue with existing logic (service calls still use `organization_id`)

### Step 3: Update router configuration

In `server/server.go`:
1. Add new route group with prefix `/v1/agents/{agent_id}`
2. Add all existing routes under new prefix
3. Add deprecation middleware to old routes that sets:
   - `Deprecation: true` header
   - `Sunset: Sat, 01 Jan 2027 00:00:00 GMT` header (6 months from now)
   - `Link: <new-route>; rel="successor-version"` header

### Step 4: Maintain backward compatibility

Old routes continue to work exactly as before, just with added deprecation headers.

## Files to Modify

1. `apps/talos-agentd/handler/errors.go` - Add context helper functions
2. `apps/talos-agentd/handler/chat.go` - Extract agent_id
3. `apps/talos-agentd/handler/session.go` - Extract agent_id
4. `apps/talos-agentd/handler/stream.go` - Extract agent_id
5. `apps/talos-agentd/handler/tools.go` - Extract agent_id
6. `apps/talos-agentd/server/server.go` - Add new routes and deprecation headers

## Testing Strategy

1. Verify new routes work with agent_id parameter
2. Verify old routes still work and return deprecation headers
3. Verify agent_id is available in request context
4. Ensure no breaking changes to existing functionality

## Trade-offs

**Pros:**
- Clear REST naming convention
- Supports future multi-agent deployments
- Backward compatible during transition
- Minimal code changes (no service layer changes)

**Cons:**
- Duplicate routes during transition period
- Need to maintain both old and new routes
- Deprecation headers require date management

## Recommendation

Proceed with Option 1 (extract agent_id only) as it meets the task requirements with minimal risk. The agent_id is stored in context for future use when agent registries are implemented.