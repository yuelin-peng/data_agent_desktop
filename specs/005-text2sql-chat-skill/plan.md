# Implementation Plan: Text2SQL Chat Skill Module

**Branch**: `005-text2sql-chat-skill` | **Date**: 2026-05-19 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `/specs/005-text2sql-chat-skill/spec.md`
**Reference Implementation**: `/Users/pengyuelin/llm/text2sql-skill` (Go-based Text2SQL skill engine)

## Summary

Implement a Text2SQL skill module embedded in the chat interface that converts natural language queries into executable SQL using a local LLM (Ollama via langchaingo), with vectorless table discovery, security auditing, and real-time streaming to the React frontend. The module operates entirely offline within the **Wails Go backend**, exposed to the frontend via Wails bindings. The Text2SQL pipeline is adapted from the reference implementation (`text2sql-skill`), replacing its template-based SQL generation with LLM-driven generation while preserving its five-layer guard system, audit logging, and execution control patterns.

## Technical Context

**Language/Version**: 
- TypeScript 5.3 for Wails frontend (React + Vite)
- Go 1.21+ for Wails backend and Text2SQL pipeline
**Primary Dependencies**: 
- Frontend: Wails v3, React 18, Vite 6, Tailwind CSS v4, Zustand
- Go backend: langchaingo (Ollama adapter), database/sql, go-sql-driver/mysql, lib/pq, modernc.org/sqlite, wails
- Reference: `text2sql-skill` core components (guard system, permission controller, execution controller, audit logger)
**Storage**: 
- SQLite (local application data via Wails storage)
- External databases (MySQL, PostgreSQL, SQL Server, SQLite) for query targets via Go backend
**Testing**: Vitest (frontend), Go testing (backend), Playwright (E2E)
**Target Platform**: Desktop (Windows 10+, macOS Ventura+)
**Project Type**: Desktop application (Wails + Go + React)
**Performance Goals**: NL→SQL pipeline completes within 10 seconds; stream events flush within 500ms; table discovery for 100-table schemas under 1 second
**Constraints**: 
- No external vector databases (in-memory heuristic routing only)
- Read-only execution (auditor blocks all non-SELECT)
- Hard LIMIT 100 on all queries with Load More pagination
- Maximum 3 self-correction retries
- Support up to 3 concurrent query pipelines
- All SQL execution in Go backend; no raw SQL in renderer
- Direct Go function calls via Wails bindings (no network ports, no subprocess)
**Scale/Scope**: Single-user desktop; connection pools sized for 1-5 concurrent queries; target databases up to 1000 tables

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

### Principle I: Data Sovereignty ✅
- All SQL execution happens in the local Go backend
- No raw data leaves the customer's machine
- Schema metadata only transmitted to local Ollama LLM
- Go backend runs entirely on localhost with no outbound network calls

### Principle II: Business-Centric Design ✅
- All database errors translated to user-friendly messages via structured error events
- No raw SQL stack traces exposed to users
- Structured error format: `{code: int, message: string, detail: string}`

### Principle III: Dual-Core Isolation ✅
- Text2SQL pipeline lives in `internal/text2sql/` Go package (business logic)
- Wails backend (`internal/app/`) serves as the binding layer:
  - Exposes Text2SQL methods via Wails bindings
  - Receives frontend requests and delegates to the pipeline
  - Receives stream events and emits them via Wails Events
- Frontend stores only UI state; all pipeline orchestration delegated to Go backend
- **Constitution Note**: The Text2SQL package follows the Wails architecture — `internal/service/text2sql/` contains all business logic, while `internal/app/` acts as the binding layer.

### Principle IV: Integration Testing Standards ⚠️
- Mock LLM mode: Provide a mock Ollama adapter that returns fixed SQL responses
- Mock DB driver: Already exists for UI testing
- Need Go test integration with testcontainers for dialect-specific validation
- E2E tests must cover: "Connect DB → Ask Question → View SQL → View Results → Load More → Restart App"

### Principle V: Security & Defense ✅
- Reference implementation's five-layer guard system adapted for LLM-generated SQL
- SQL Auditor blocks non-SELECT (DROP, DELETE, UPDATE, INSERT, ALTER, TRUNCATE)
- Audit logging for all generated SQL via reference `AuditLogger`
- LIMIT injection enforced before execution
- Input entropy validation via reference `PermissionController`

### Principle VI: Technical Evolution ✅
- Go backend aligns with Constitution's Go preference for core logic
- Wails v3 provides the desktop framework
- MCP protocol compatibility preserved (Go backend can expose MCP methods)
- langchaingo provides standardized LLM interface

## Project Structure

### Documentation (this feature)

```text
specs/005-text2sql-chat-skill/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/           # Phase 1 output
│   ├── frontend-backend-api.md
│   └── text2sql-pipeline-contract.md
└── tasks.md             # Phase 2 output (/speckit.tasks)
```

### Source Code (repository root)

```text
internal/
├── app/                        # Wails binding layer
│   └── text2sql.go             # Expose Text2SQL methods to frontend
├── service/                    # Pure Go business logic
│   └── text2sql/
│       ├── pipeline.go         # Main pipeline orchestrator
│       ├── discovery.go        # Vectorless table discovery
│       ├── llm.go              # langchaingo SQL generation
│       ├── audit.go            # Security audit + LIMIT injection
│       ├── selfcorrection.go   # Error feedback loop
│       ├── stream.go           # Event stream manager
│       └── cache.go            # Query result cache
├── db/                         # Database repositories
│   ├── schema.go               # SQLite schema (text2sql tables)
│   ├── text2sql_session.go     # Session persistence
│   ├── text2sql_result.go      # Result persistence
│   └── text2sql_event.go       # Event audit log
├── driver/                     # Database drivers
│   ├── mysql.go
│   ├── postgres.go
│   ├── sqlserver.go
│   └── sqlite.go
├── model/                      # Domain models
│   └── text2sql.go             # Session, Result, Event types
└── pkg/
    └── text2sql/
        └── events.go           # Stream event types

frontend/
├── src/
│   ├── components/
│   │   └── chat/
│   │       ├── Text2SqlSkill.tsx   # Skill activation UI
│   │       ├── SqlPreviewCard.tsx  # Generated SQL display
│   │       ├── ResultTable.tsx     # Paginated query results
│   │       ├── LoadMoreButton.tsx  # Pagination control
│   │       ├── SecurityViolationCard.tsx  # Blocked query display
│   │       ├── TableTags.tsx       # Matched table names
│   │       └── Text2SqlHistory.tsx # Query history/replay
│   ├── stores/
│   │   └── text2sqlStore.ts        # UI state for active pipelines
│   ├── hooks/
│   │   └── useText2SqlStream.ts    # Real-time stream consumer
│   └── types/
│       └── text2sql.ts             # Shared DTOs (mirror Go events)
└── tests/
    ├── unit/
    ├── integration/
    └── e2e/

go-text2sql/                    # Standalone CLI (optional)
├── main.go                     # Entry point for subprocess mode
└── ...                         # Same packages as internal/
```

**Structure Decision**: Wails v3 architecture with Go backend and React frontend. The Text2SQL pipeline is implemented as a Go package (`internal/service/text2sql/`) that is imported directly by the Wails backend (`internal/app/`). The frontend calls the backend via Wails bindings and receives real-time events via the Wails Events system. No subprocess or stdio communication is needed — the Go code runs in-process within the Wails runtime. This provides lower latency, simpler debugging, and direct function calls instead of NDJSON serialization.

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| Direct Go backend integration | User requires Wails (Go backend + React frontend); reference implementation is Go-based | Electron subprocess would add complexity and latency; Wails provides direct Go→JS bindings with lower overhead |
| Concurrent pipeline support (FR-014/015) | User explicitly requested multiple simultaneous queries; enables power-user workflows | Single-query-at-a-time would block UX and prevent comparing results side-by-side |
| In-memory table topology graph (FR-002) | Constitution requires no external vector DB; heuristic routing is the only lightweight offline approach | Vector DB would violate Principle I (external dependency) and require network |
| Self-correction loop (FR-009) | Production-quality Text2SQL requires graceful recovery from LLM hallucinations | Failing immediately on first error would produce poor UX and high support burden |

## Implementation Strategy

### Phase 0: Research & Design Decisions

1. **Table Discovery Algorithm**: 
   - Research fuzzy matching approach: custom Levenshtein vs. fuse.js port vs. trigram matching
   - Evaluate in-memory graph representation for FK topology (adjacency list)
   - Decision: Use simple trigram + prefix matching for speed; adjacency list for FK graph

2. **LLM Prompt Engineering**: 
   - Design prompt templates for SQL generation with schema injection
   - Research few-shot examples for MySQL, PostgreSQL, SQL Server, SQLite dialects
   - Evaluate langchaingo Ollama adapter capabilities for streaming
   - Decision: Use structured prompts with `<schema>` XML tags; stream via langchaingo callbacks

3. **Wails Events Protocol**: 
   - Design event schema for real-time frontend→backend→frontend streaming
   - Evaluate Wails Events vs. WebSocket vs. polling
   - Decision: Wails Events for native integration; zero-config real-time streaming

4. **Reference Adaptation Strategy**:
   - Copy `guard_system.go`, `permission_controller.go`, `execution_controller.go`, `audit_logger.go` with minimal changes
   - Replace `semantic_topology.go` + `schema_evolver.go` with `discovery_engine.go` + `llm_generator.go`
   - Add `self_correction.go` for error feedback loop
   - Add `stream_manager.go` for concurrent session isolation

### Phase 1: Go Subprocess Implementation

1. **Project Scaffold** (`go-text2sql/`):
   - Initialize Go module: `go mod init github.com/dataagent/desktop/go-text2sql`
   - Add dependencies: `langchaingo`, `go-sql-driver/mysql`, `lib/pq`, `microsoft/go-mssqldb`, `modernc.org/sqlite`
   - Copy reference core components (guard, permission, execution, audit, cache)

2. **Configuration** (`go-text2sql/config/config.go`):
   - Adapt from reference: add `llm` section (Ollama endpoint, model, temperature)
   - Add `discovery` section (max candidate tables, fuzzy threshold)
   - Add `streaming` section (buffer size, flush interval)

3. **Table Discovery Engine** (`go-text2sql/core/discovery_engine.go`):
   - On DB connection: scan `information_schema` or equivalent to build topology graph
   - Store `map[string]TableNode` in memory (table name → columns, comments, FKs)
   - Runtime: tokenize NL query, fuzzy match against table/column names/comments
   - Expand via FK adjacency (1-hop BFS)
   - Return candidate tables with DDL snippets for LLM context

4. **LLM SQL Generator** (`go-text2sql/core/llm_generator.go`):
   - Use langchaingo Ollama adapter
   - Construct prompt: system instructions + candidate schema DDL + user question
   - Stream generation progress via callback (emit `sql` event chunks)
   - Parse generated SQL from LLM response

5. **Security Audit** (`go-text2sql/core/security_audit.go`):
   - Static keyword scan: DROP, DELETE, UPDATE, INSERT, ALTER, TRUNCATE
   - LIMIT injection: parse trailing clause, append `LIMIT 100` if absent
   - Return audit result with modified SQL or rejection reason

6. **Pipeline Orchestrator** (`go-text2sql/core/skill_impl.go`):
   - Stage 1: Parse stdin JSON request
   - Stage 2: Invoke discovery → emit `tables` event
   - Stage 3: Invoke LLM generator → emit `sql` event
   - Stage 4: Invoke security audit → if failed, emit `error` event
   - Stage 5: Execute via `database/sql` → if error, invoke self-correction (max 3)
   - Stage 6: Format results → emit `result` event → persist to stdout
   - Each stage emits `status` event

7. **Self-Correction Loop** (`go-text2sql/core/self_correction.go`):
   - Capture faulty SQL + DB error message
   - Construct structured correction prompt for LLM
   - Re-invoke generator with correction context
   - Retry audit + execution
   - After 3 failures, emit `error` event with final context

8. **Stream Manager** (`go-text2sql/core/stream_manager.go`):
   - Maintain per-session goroutines
   - Route events to stdout with session_id
   - Handle concurrent pipelines (up to 3) without cross-contamination
   - Cleanup on session completion or error

9. **Wails Binding Methods** (`internal/app/text2sql.go`):
    - Expose `Execute(sessionId, connectionString, dialect, query string)` binding
    - Spawn pipeline goroutine per request
    - Emit events via `wails.EventsEmit` with session_id filter
    - Handle cancellation via context.Context
    - Graceful shutdown on app close

### Phase 2: Wails Integration

1. **Wails Bindings** (`internal/app/text2sql.go`):
   - Expose `Text2SqlExecute(sessionId, connectionId, query string) error` binding
   - Expose `Text2SqlCancel(sessionId string)` binding
   - Expose `Text2SqlLoadMore(sessionId, connectionId, sql string, offset int)` binding
   - Map frontend requests to `internal/service/text2sql/` methods

2. **Event Emitter** (`internal/app/events.go`):
   - Emit `Text2SqlStream` events via Wails Events system
   - Route pipeline events (status, tables, sql, result, error, complete) to frontend
   - Handle per-session event multiplexing

3. **Session Store** (`internal/service/text2sql/session_store.go`):
   - Map session_id to active pipeline goroutines
   - Enforce max 3 concurrent sessions
   - Cleanup on cancellation or completion

4. **Frontend Bridge** (`frontend/src/lib/wails.ts`):
   - Type-safe wrapper for Wails bindings (`Text2SqlExecute`, `Text2SqlCancel`, etc.)
   - Event listener for `Text2SqlStream` events
   - Connection status and error handling

### Phase 3: Frontend Implementation

1. **Text2SqlSkill Component** (`src/renderer/components/chat/Text2SqlSkill.tsx`):
   - Skill activation trigger in chat input ("/sql" prefix or button)
   - Pipeline state visualization (progress indicators per stage)

2. **Real-Time Stream Hook** (`src/renderer/hooks/useText2SqlStream.ts`):
   - Listen to `da:chat:text2sqlStream` IPC channel
   - Dispatch events to Zustand store by session_id
   - Handle reconnection if renderer reloads

3. **Result Components**:
   - `SqlPreviewCard`: Syntax-highlighted SQL display
   - `ResultTable`: Column headers + rows with type-aware formatting
   - `LoadMoreButton`: Fetch next LIMIT 100 batch

4. **Zustand Store** (`src/renderer/stores/text2sqlStore.ts`):
   - Active pipelines by session_id
   - Event buffers for rendering
   - Loading/error states per pipeline

### Phase 4: Testing & Validation

1. **Go Unit Tests**:
   - Discovery engine fuzzy matching accuracy
   - Security audit keyword detection
   - LIMIT injection correctness
   - Self-correction prompt construction
   - Stream manager concurrent isolation

2. **Go Integration Tests**:
   - End-to-end pipeline with mock LLM (fixed responses)
   - Table discovery against Docker databases (100+ tables)
   - Concurrent pipeline isolation

3. **Security Tests**:
   - Injection attempt suite (DROP, DELETE, UPDATE, etc.)
   - LIMIT bypass attempts
   - Permission escalation tests

4. **E2E Tests**:
   - "Connect DB → Ask Question → View SQL → View Results → Load More" lifecycle
   - Offline LLM error handling
   - History replay from SQLite

## Deliverables

1. Working Text2SQL Go pipeline with all 6 pipeline stages
2. Vectorless table discovery engine (no external dependencies)
3. Real-time streaming via Wails Events with 5 event types
4. Security audit with 100% mutation blocking + LIMIT injection
5. Self-correction loop (max 3 retries)
6. Full query history persistence in SQLite (Wails storage)
7. Load More pagination for result sets
8. Concurrent query support (up to 3 pipelines)
9. Frontend chat skill components with real-time updates
10. Go backend compiled into Wails binary (no separate subprocess)
11. Comprehensive test coverage (>80% Go, >80% TS)

## Success Criteria

All success criteria from the feature specification must be met:
- SC-001: 10-second end-to-end response time
- SC-002: 95% first-attempt success rate
- SC-003: 100% mutation blocking
- SC-004: 100% LIMIT enforcement
- SC-005: 500ms stream event latency
- SC-006: 90% table discovery accuracy
- SC-007: Offline operation
- SC-008: 3 concurrent pipelines without interference
