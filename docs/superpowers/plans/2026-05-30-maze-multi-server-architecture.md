# Maze Multi-Server Architecture

**Date:** 2026-05-30
**Status:** Draft
**Context:** Maze currently operates as a single-tenant, single-guild Discord bot backed by SQLite. This document describes the architecture to support N Discord guilds, each as an isolated tenant sharing one PostgreSQL database.

---

## 1. Tenant Model Design

### Guild → Tenant Mapping

Each Discord **guild** maps 1:1 to a **tenant** in the Talos auth schema (`tenants` table). The mapping is:

| Concept | Auth Schema Field | Value |
|---------|------------------|-------|
| Tenant ID | `tenants.id` | UUID (e.g., `uuid.New()`) |
| Tenant Name | `tenants.name` | Discord guild name (e.g., `"Maze Community"`) |
| Tenant Slug | `tenants.slug` | `"discord_guild_{guildID}"` — deterministic, enables `GetTenantBySlug` lookup |
| Discord Guild ID | (not in tenants table) | Stored in a new `guild_tenants` join table: `guild_id TEXT UNIQUE` → `tenant_id UUID` |

The `guild_tenants` table bridges Discord's opaque guild ID to Maze's tenant UUID:

```sql
CREATE TABLE guild_tenants (
    guild_id   TEXT PRIMARY KEY,         -- Discord snowflake
    tenant_id  UUID NOT NULL REFERENCES tenants(id),
    name       TEXT NOT NULL,            -- cached guild name
    owner_id   TEXT NOT NULL DEFAULT '', -- Discord user ID of guild owner
    joined_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    left_at    TIMESTAMPTZ              -- set when bot is removed
);
CREATE INDEX idx_guild_tenants_tenant ON guild_tenants(tenant_id);
```

### Tenant-Scoped vs. Global Data

**Tenant-scoped** (per-guild, filtered by `tenant_id`):
- All messages, memory capsules, annotations
- All member profiles, member events
- All moderation data (warnings, audit log)
- All persona data (identities, overlays, policies, adaptive memory)
- Forum templates and posts
- Gateway state, sync state
- Budget/token tracking
- Guild configuration
- System metrics

**Global** (shared across all tenants):
- Core identity profiles and persona overlays (if intended to be shared templates)
- Agent profiles (if re-usable)
- System configuration (global defaults)
- The tenant registry itself (tenants, users, guild_tenants, sessions)

**Key insight:** Persona data (identities, overlays) could be either. Most deployments will want per-guild personas. If you want persona templates shared across guilds, keep them global and let each guild override via `persona_policy`. For simplicity, **default is tenant-scoped**.

### Self-Registration vs. Pre-Provisioning

**Recommendation: Self-registration on bot invite.**

Flow:
1. Bot receives `guildCreate` event (Discord invites the bot to a guild)
2. A new tenant is created (`tenants` + `guild_tenants`)
3. The guild's owner (or configured admins) are provisioned as tenant users with role `"admin"`
4. Maze starts processing events for that guild

The bot should also handle `guildDelete` → disable the tenant (set `left_at`, stop processing).

Pre-provisioning is not needed — Discord guilds are ephemeral and resource-heavy bots should auto-provision.

---

## 2. Data Isolation Strategy

### Recommended Approach: Application-Level Filtering with `WHERE tenant_id = $1`

**Do NOT use RLS (Row-Level Security).** Reasons:
- RLS adds cognitive overhead (policies, a separate security model)
- RLS makes bulk migrations and debugging harder
- Application-level filtering is explicit, testable, and familiar to the team
- Talos's `AuthRepository` already assumes app-level filtering (it doesn't set RLS)
- RLS would require Maze to use Talos's DB connection responsibly anyway
- RLS can have subtle interactions with connection pooling

Instead, every tenant-scoped table gets a `tenant_id UUID NOT NULL` column, and every query filters on it. This mirrors Vico's approach but implemented in Go code rather than Postgres policies.

### Tables Needing `tenant_id`

**Tables that ALREADY have `guild_id`** (rename to `tenant_id` and re-point to UUID):

| Current Table | Current Key | Migration |
|--------------|-------------|-----------|
| `guild_config` | `guild_id TEXT PK` | Add `tenant_id UUID`, migrate data via `guild_tenants`, replace PK with `tenant_id` |
| `guild_warnings` | `guild_id TEXT` | Add `tenant_id UUID`, migrate |
| `member_events` | `guild_id TEXT` | Add `tenant_id UUID`, migrate |
| `audit_log` | `guild_id TEXT` | Add `tenant_id UUID`, migrate |
| `welcome_config` | `guild_id TEXT PK` | Add `tenant_id UUID`, migrate |
| `role_policies` | `guild_id TEXT` | Add `tenant_id UUID`, migrate |
| `forum_templates` | `guild_id TEXT` | Add `tenant_id UUID`, migrate |
| `forum_posts` | `guild_id TEXT` | Add `tenant_id UUID`, migrate |

**Tables that NEED `tenant_id` added:**

| Current Table | Key/Query Pattern | Action |
|--------------|-------------------|--------|
| `messages` | Filtered by `channel_id` | Add `tenant_id UUID NOT NULL`, populate from context |
| `memory_capsules` | Filtered by `channel_id` | Add `tenant_id UUID NOT NULL` |
| `budget_events` | No guild filter | Add `tenant_id UUID NOT NULL` |
| `gateway_state` | PK = `channel_id` | Add `tenant_id UUID`, make PK = `(tenant_id, channel_id)` |
| `message_artifacts` | Filtered by `message_id` | Add `tenant_id UUID NOT NULL` |
| `stance_events` | Filtered by `channel_id` | Add `tenant_id UUID NOT NULL` |
| `behavior_events` | Filtered by `channel_id` | Add `tenant_id UUID NOT NULL` |
| `message_annotations` | PK = `message_id` | Add `tenant_id UUID`, make PK = `(tenant_id, message_id)` |
| `persona_policy` | PK = `channel_id` | Add `tenant_id UUID`, make PK = `(tenant_id, channel_id)` |
| `adaptive_persona_memory` | PK = `(channel_id, ...)` | Add `tenant_id UUID`, make PK = `(tenant_id, channel_id, identity_id, persona_id)` |
| `persona_delta_proposals` | Filtered by `channel_id` | Add `tenant_id UUID NOT NULL` |
| `sync_state` | PK = `channel_id` | Add `tenant_id UUID`, make PK = `(tenant_id, channel_id)` |
| `capsule_hwm` | PK = `channel_id` | Add `tenant_id UUID`, make PK = `(tenant_id, channel_id)` |
| `pending_turns` | UNIQUE `(channel_id, message_id)` | Add `tenant_id UUID`, make UNIQUE `(tenant_id, channel_id, message_id)` |
| `system_metrics` | No filter | Add `tenant_id UUID NOT NULL` |
| `member_profiles` | PK = `discord_id` | Tricky — a Discord user may be in multiple guilds. Make PK = `(tenant_id, discord_id)` |

**Tables that stay GLOBAL** (no `tenant_id`):

| Table | Reason |
|-------|--------|
| `tenants` | Auth schema, identifies tenants |
| `users` | Auth schema, cross-tenant users |
| `user_tenants` | Auth schema, maps users to tenants |
| `sessions` | Auth schema |
| `guild_tenants` | Maps Discord guild IDs to tenant UUIDs |
| `system_config` | If truly global (e.g., `passive_mode` could be per-tenant though) |
| `agent_profiles` | If shared across guilds; could also be tenant-scoped |
| `core_identity_profiles` | Only if you want shared identity templates |

### Indexing Strategy

Every tenant-scoped table needs `CREATE INDEX IF NOT EXISTS idx_{table}_tenant ON {table}(tenant_id)` and compound indexes where queries already use `(tenant_id, channel_id)` or `(tenant_id, guild_id)`. Existing per-channel indexes become `(tenant_id, channel_id, ...)`.

### Connection Architecture

Use Talos's `db.Connect()` with a single connection pool to PostgreSQL. Maze no longer opens per-guild connections. The `Repository` wraps `*sql.DB` and all methods accept a `tenantID` parameter (or derive it from context).

---

## 3. Auth Flow for Multi-Guild

### Two Auth Paths

**Path A: Discord interactions (bot ↔ Discord).** The bot's Discord session receives events with `GuildID`. Maze resolves `guildID → tenantID` via the `guild_tenants` table. No JWT, no user-facing auth — the Discord API token is the "auth" for bot operations.

**Path B: Dashboard API (browser ↔ Maze API).** The Svelte dashboard needs tenant-aware access. The dashboard user authenticates via Discord OAuth, Maze issues a JWT (using Talos's `auth` package) containing `{user_id, tenant_id, role}`:

```
Flow:
1. User clicks "Login with Discord" in dashboard
2. Maze exchanges Discord OAuth code for access token
3. Maze fetches user's Discord identity (ID, guilds where they have "Manage Server" permission)
4. User selects which guild to manage
5. Maze looks up `guild_tenants` → `tenant_id`
6. Maze issues JWT: `{user_id: discord_user_id, tenant_id: resolved_uuid, role: "admin"}` (or "viewer")
7. Dashboard sends JWT in `Authorization: Bearer <token>` header
8. Talos's `authmw.Auth()` middleware validates and injects `user_id`, `tenant_id`, `role` into context
9. API handlers call `authmw.GetTenantID(ctx)` and pass it to repository methods
```

### Where Tenant ID Comes From

| Context | Source of Tenant ID |
|---------|-------------------|
| Discord event handler | `guildID` field on the event → lookup in `guild_tenants` |
| Dashboard API request | JWT claim injected by `authmw.Auth()` middleware |
| Background workers | Stored in the worker struct (one worker per tenant) or derived from event data |

---

## 4. Bot Architecture Changes

### One Bot Process for All Guilds (Recommended)

**Absolutely do NOT run one process per guild.** That would be:
- N Discord sessions, each requiring a separate bot token (Discord limits this)
- N process management overhead (restarts, monitoring)
- Nx the memory footprint (LLM clients, caches)
- No shared state (memory, analytics across guilds)

Instead, run **one Discord session, one process, one worker pool**:

```
┌─────────────────────────────────────────────────────────┐
│                    Maze Process                          │
│                                                          │
│  ┌──────────────────┐                                    │
│  │  discordgo.Session│ (single Discord connection)       │
│  └──────┬───────────┘                                    │
│         │ Events stream (all guilds)                     │
│         ▼                                                 │
│  ┌──────────────────┐                                    │
│  │  Handler          │── filters events by guild         │
│  └──────┬───────────┘                                    │
│         │ TriggerEvent{GuildID, ChannelID, ...}           │
│         ▼                                                 │
│  ┌──────────────────┐                                    │
│  │  TenantRouter     │── routes to per-guild queues      │
│  └──────┬───────────┘                                    │
│         │                                                  │
│  ┌──────┴──────┐  ┌──────┴──────┐  ┌──────┴──────┐       │
│  │ Guild A Q   │  │ Guild B Q   │  │ Guild C Q   │       │
│  │ (channel)   │  │ (channel)   │  │ (channel)   │       │
│  └──────┬──────┘  └──────┬──────┘  └──────┬──────┘       │
│         │                 │                 │              │
│  ┌──────┴──────┐  ┌──────┴──────┐  ┌──────┴──────┐       │
│  │ GatewayWkr A│  │ GatewayWkr B│  │ GatewayWkr C│       │
│  │ (guildID,   │  │ (guildID,   │  │ (guildID,   │       │
│  │  tenantID)  │  │  tenantID)  │  │  tenantID)  │       │
│  └─────────────┘  └─────────────┘  └─────────────┘       │
│                                                          │
│  ┌──────────────────┐                                    │
│  │ CapsuleWorker     │── per-tenant or global?           │
│  │ Compactor         │── runs for all tenants            │
│  │ ForumWorker       │── routed by guild_id              │
│  └──────────────────┘                                    │
└─────────────────────────────────────────────────────────┘
```

### TenantRouter: New Component

A `TenantRouter` sits between the Handler and the GatewayWorkers. It:
1. Receives `TriggerEvent{GuildID, ChannelID, ...}`
2. Resolves `guildID → tenantID` (from cache, occasionally refreshed)
3. Pushes to the appropriate guild's queue (buffered channel)
4. Each guild's queue feeds its own `GatewayWorker` goroutine

This is essentially a `map[guildID]chan TriggerEvent` with dynamic add/remove on `guildCreate`/`guildDelete`.

### GatewayWorker Changes

Each `GatewayWorker` becomes per-guild:
- Holds `guildID`, `tenantID` (added)
- All repo calls receive `tenantID`
- `channelID` is still the guild's primary/configured channel
- `guildID` is already present in the struct, just needs `tenantID` alongside it

The Discord `Messenger` is shared (single `discordgo.Session`) but each worker calls `session.ChannelMessageSend(channelID, ...)` — channel IDs are globally unique across Discord, so this is safe.

### CapsuleWorker / Compactor / ForumWorker Changes

These workers also need to be per-tenant or iterate over all tenants:
- **CapsuleWorker**: One per guild, each with its own `channelID` + `tenantID`. Or a single CapsuleWorker that loops through tenants.
- **Compactor**: Runs across all tenants' capsules.
- **ForumWorker**: Already has `SetSession(session)` — needs `tenantID` and guild-to-tenant resolution.

**Recommendation:** Create one CapsuleWorker per guild (alongside GatewayWorker). This keeps each guild's memory processing independent and parallelizable. The `worker.Pool` from Talos can manage the fan-out.

### Pipeline Changes to Gateway

The current gateway pipeline is:
```
Discord event → Handler → TriggerEvent chan → GatewayWorker.processEvent()
```

The `processEvent` method currently gates on `ev.ChannelID != w.channelID`. With TenantRouter, this gating moves to the routing layer.

The pipeline becomes:
```
Discord event → Handler (still filters by guild_tenants membership, not by hardcoded ID)
  → Handler sends TriggerEvent to TenantRouter
  → TenantRouter resolves guildID → tenantID, queues to per-guild channel
  → GatewayWorker (per-guild) processes event with tenant-aware repo
```

### Session Sharing

The single `discordgo.Session` is set on all workers via `SetSession()`. This is already thread-safe for concurrent channel message sends because `discordgo` uses its own internal ratelimiting per channel/endpoint.

---

## 5. Integration Points with Talos

### Packages Maze Would Use

| Talos Package | Purpose | Usage |
|--------------|---------|-------|
| `github.com/aleconstancio/talos/go-libs/auth` | JWT Claims and token generation | Dashboard login: issue JWTs with `{UserID, TenantID, Role}` |
| `github.com/aleconstancio/talos/go-libs/db` | Postgres connection, migration runner, transaction runner | Replace `sql.Open("sqlite3", ...)` with `db.Connect(postgresDSN)` |
| `github.com/aleconstancio/talos/go-libs/db` (AuthRepository) | Auth schema CRUD | `CreateTenant()`, `AddUserToTenant()`, `GetTenantBySlug()` for guild onboarding |
| `github.com/aleconstancio/talos/go-libs/util/middleware/auth` | JWT validation middleware | Dashboard API routes: validate JWTs, extract `tenant_id` from context |
| `github.com/aleconstancio/talos/go-libs/util/sse` | SSE broker with tenant isolation | Replace hand-rolled SSE in `api/server.go` with `SSEBroker(tenantID, ...)` |
| `github.com/aleconstancio/talos/go-libs/worker` | Generic async executor pool | Manage per-guild gateway workers, capsule workers via `worker.Pool` |
| `github.com/aleconstancio/talos/go-libs/memory/providers` | Postgres-backed MemoryProvider | Replace SQLite FTS5 memory search with Postgres tsvector |

### New Talos Packages Needed

All the pieces already exist. The work is in **integration wiring**, not new packages:

1. **Add `db` to `go.work`** — currently missing from `/home/ale/Projects/go.work`
2. **Add `sse` to `go.work`** — currently missing
3. **Add `db` as a dependency of Maze** — Maze's `go.mod` needs `github.com/aleconstancio/talos/go-libs/db`
4. **Add `sse` as a dependency of Maze** — SSE broker can replace `api/server.go` hand-rolled SSE
5. **Add `authmw` as a dependency of Maze** — for dashboard auth middleware
6. **Add `auth` as a dependency of Maze** — if Maze itself needs to issue JWTs (it will, for dashboard OAuth)

### Changes to Talos Packages

**`go-libs/db`:**
- The `AuthRepository` currently uses `$1` Postgres placeholders — verify compatibility with Maze's planned query style
- Consider adding a `GetTenantByGuildID(guildID string) (*Tenant, error)` method that queries via `guild_tenants` table
- The migration runner should support running Maze's own schema migrations alongside Talos's auth migrations

**`go-libs/memory/providers/postgres`:**
- The `PostgresProvider` needs a `tenantID` filter parameter added to `Recall()`, `GetByTier()`, etc.
- Or: add a `WithTenant(tenantID string)` option that scopes queries

---

## 6. Migration Path

### Phase 0: Preparation (no downtime)

1. **Provision PostgreSQL** — set up a Postgres instance (or managed service)
2. **Add `db` to `go.work`** — unblock imports
3. **Create Postgres schema** — run `db/migrate.Run()` with the auth migration + custom Maze schema:
   - Copy all Maze tables from SQLite DDL to Postgres DDL with `tenant_id` columns added
   - Create `guild_tenants` table
   - Create Postgres indexes
4. **Write migration script** — Go CLI command that:
   - Reads SQLite database
   - Creates a tenant for the existing guild
   - Copies all data row-by-row, adding `tenant_id`
   - Verifies row counts match

### Phase 1: Dual-Write Mode (minimal downtime)

1. Add `*sql.DB` Postgres connection alongside the existing SQLite connection
2. All write operations go to **both** SQLite (existing) and Postgres (new)
3. Reads continue from SQLite
4. Run in production for a few days, monitoring for errors
5. Run nightly reconciliation: compare SQLite vs Postgres row counts and checksums

### Phase 2: Cutover

1. Switch reads from SQLite to Postgres
2. Remove SQLite writes
3. Remove SQLite connection code
4. The existing bot continues to work with its single guild — now backed by Postgres
5. Remove the `TargetGuildID`/`TargetChannelID` hardcoded config (or treat as default/primary)

### Phase 3: Multi-Guild Enable

1. Implement `TenantRouter`
2. Handle `guildCreate`/`guildDelete` events
3. Each new guild gets its own tenant on invite
4. Dashboard becomes tenant-aware via JWT
5. Per-guild config (models, channels) becomes settable per-guild instead of global env vars

### What Happens to Existing Deployments

Existing single-guild deployments get a CLI migration tool:
```bash
# Export SQLite data for re-import
maze export-sqlite --db data/memory.db --output migration.json

# Or direct migrate (if Postgres is accessible)
maze migrate-to-pg --sqlite data/memory.db --postgres "postgres://..."
```

The env var `DISCORD_GUILD_ID` becomes optional — if set, the bot only serves that guild (backward compat). If not set, it serves all guilds that invite it.

The `DISCORD_CHANNEL_ID` env var becomes guild-scoped config (stored in `guild_config`) rather than global config.

---

## Appendix: Table Isolation Summary

| # | Table | Has `guild_id`? | Needs `tenant_id`? | Global? |
|---|-------|-----------------|-------------------|---------|
| 1 | messages | No | **Yes** | No |
| 2 | memory_capsules | No | **Yes** | No |
| 3 | budget_events | No | **Yes** | No |
| 4 | gateway_state | No | **Yes** | No |
| 5 | message_artifacts | No | **Yes** | No |
| 6 | stance_events | No | **Yes** | No |
| 7 | behavior_events | No | **Yes** | No |
| 8 | agent_profiles | No | Maybe | **Maybe** (shared templates?) |
| 9 | core_identity_profiles | No | Maybe | **Maybe** (shared templates?) |
| 10 | persona_overlays | No | Maybe | **Maybe** (shared templates?) |
| 11 | adaptive_persona_memory | No | **Yes** | No |
| 12 | persona_delta_proposals | No | **Yes** | No |
| 13 | message_annotations | No | **Yes** | No |
| 14 | persona_policy | No | **Yes** | No |
| 15 | sync_state | No | **Yes** | No |
| 16 | system_metrics | No | **Yes** | No |
| 17 | system_config | No | Maybe | **Probably yes** |
| 18 | capsule_hwm | No | **Yes** | No |
| 19 | pending_turns | No | **Yes** | No |
| 20 | member_profiles | No | **Yes** (make PK composite) | No |
| 21 | guild_config | **Yes** | Migrate `guild_id→tenant_id` | No |
| 22 | guild_warnings | **Yes** | Add `tenant_id` | No |
| 23 | forum_templates | **Yes** | Add `tenant_id` | No |
| 24 | forum_posts | **Yes** | Add `tenant_id` | No |
| 25 | member_events | **Yes** | Add `tenant_id` | No |
| 26 | audit_log | **Yes** | Add `tenant_id` | No |
| 27 | welcome_config | **Yes** | Add `tenant_id` | No |
| 28 | role_policies | **Yes** | Add `tenant_id` | No |
| 29 | tenants | - | - | **Global** |
| 30 | users | - | - | **Global** |
| 31 | user_tenants | - | - | **Global** |
| 32 | sessions | - | - | **Global** |
| 33 | guild_tenants | - | - | **Global** (maps guild↔tenant) |
