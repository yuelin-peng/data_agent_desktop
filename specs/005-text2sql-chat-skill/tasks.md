# Tasks: Text2SQL Chat Skill Module

**Input**: Design documents from `/specs/005-text2sql-chat-skill/`  
**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/

**Tests**: Included — the feature specification mandates test coverage (FR-010, SC-002, SC-003, SC-004)

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization and basic structure

- [x] T001 Initialize Go module at `go-text2sql/` with `go mod init github.com/dataagent/desktop/go-text2sql`
- [x] T002 [P] Add Go dependencies: `go get github.com/tmc/langchaingo`, database drivers (mysql, pq, mssql, sqlite)
- [x] T003 [P] Create `go-text2sql/` directory structure: `core/`, `drivers/`, `interfaces/`, `internal/topology/`, `internal/prompt/`, `pkg/events/`, `tests/`
- [x] T004 [P] Copy reference implementation core files: `guard_system.go`, `permission_controller.go`, `execution_controller.go`, `audit_logger.go`, `query_cache.go` from `/Users/pengyuelin/llm/text2sql-skill/core/` to `go-text2sql/core/`
- [x] T005 Create shared event types in `go-text2sql/pkg/events/events.go` (StreamEvent, StatusPayload, TablesPayload, SqlPayload, ResultPayload, ErrorPayload)
- [x] T006 Create Wails subprocess bridge directory: `src/main/services/text2sql/`
- [x] T007 [P] Add `text2sql_sessions`, `text2sql_results`, `text2sql_events` tables to `src/main/db/schema.ts`

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure that MUST be complete before ANY user story can be implemented

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [x] T008 [P] Create `go-text2sql/config/config.go` with LLM, discovery, security, execution sections (adapted from reference)
- [x] T009 Create `go-text2sql/interfaces/skill.go` with Skill interface (CapabilityID, Execute, SafeShutdown)
- [x] T010 [P] Create `go-text2sql/drivers/mysql.go`, `postgres.go`, `sqlserver.go`, `sqlite.go` with driver registration
- [x] T011 Implement `go-text2sql/core/stream_manager.go` — per-session goroutine isolation and event routing
- [x] T012 Implement `src/main/services/text2sql/process-manager.ts` — spawn Go binary, health monitoring, restart logic
- [x] T013 Implement `src/main/services/text2sql/stdio-client.ts` — NDJSON read/write, parse error handling
- [x] T014 Implement `src/main/services/text2sql/session-store.ts` — session_id to BrowserWindow mapping
- [x] T015 Add `da:chat:text2sql*` channels to `src/preload/index.ts`
- [x] T016 [P] Create shared TypeScript types in `src/shared/types/text2sql.ts` mirroring Go event types
- [x] T066 [P] Create `go-text2sql/internal/topology/graph.go` — TableNode, ColumnNode, ForeignKey structs and adjacency list graph
- [x] T067 [P] Create `go-text2sql/core/discovery_engine.go` — BuildTopology (metadata scanning) + Discover (fuzzy match + FK expansion)
- [x] T068 [P] Add metadata queries for all 4 dialects in `go-text2sql/internal/topology/queries.go` — information_schema, sqlite_master, etc.
- [x] T069 [P] Create `go-text2sql/core/security_audit.go` — static keyword scan, AST validation, LIMIT injection
- [x] T070 [P] Create `go-text2sql/core/self_correction.go` — capture DB error, build correction prompt, retry loop (max 3)
- [x] T071 [P] Adapt reference `PermissionController` in `go-text2sql/core/permission_controller.go` for LLM-generated SQL (entropy check, forbidden keywords)
- [x] T072 [P] Adapt reference `GuardSystem` in `go-text2sql/core/guard_system.go` for pipeline stage gating

**Checkpoint**: Foundation ready — Go subprocess spawns, stdio communication works, discovery engine and security audit operational, events flow end-to-end with a dummy echo test

---

## Phase 3: User Story 1 - Natural Language to SQL Query Execution (Priority: P1) 🎯 MVP

**Goal**: Users can type a natural language question and receive an executable SQL query with results in the chat interface

**Independent Test**: Type "Show me top 10 products by revenue" in chat → see generated SQL and result table within 10 seconds

### Tests for User Story 1 ⚠️

- [x] T017 [P] [US1] Go unit test: `go-text2sql/tests/pipeline_test.go` — test full pipeline with mock LLM returning fixed SQL
- [x] T018 [P] [US1] Go unit test: `go-text2sql/tests/stream_test.go` — verify events emitted in correct order for successful query
- [x] T019 [P] [US1] Wails integration test: `tests/integration/text2sql-echo.spec.ts` — verify stdio roundtrip with mock Go binary

### Implementation for User Story 1

- [x] T020 [P] [US1] Implement `go-text2sql/core/llm_generator.go` — langchaingo Ollama adapter with SQL prompt templates
- [x] T021 [P] [US1] Create `go-text2sql/internal/prompt/templates.go` — system prompt + schema injection + few-shot examples per dialect
- [x] T022 [US1] Implement `go-text2sql/core/skill_impl.go` Execute method — 6-stage pipeline orchestrator using foundational discovery, security audit, and self-correction components (input → discovery → generation → audit → execution → result)
- [x] T023 [US1] Implement `go-text2sql/main.go` — stdio NDJSON loop: read requests, spawn pipeline goroutines, write events
- [x] T024 [US1] Add `da:chat:text2sqlExecute` handler in `src/main/ipc/handlers/chat.ts`
- [x] T025 [US1] Add `da:chat:text2sqlStream` event emitter in `src/main/ipc/handlers/chat.ts`
- [x] T026 [P] [US1] Create `src/renderer/hooks/useText2SqlStream.ts` — consume IPC stream events, dispatch to Zustand store
- [x] T027 [P] [US1] Create `src/renderer/stores/text2sqlStore.ts` — active pipeline state, event buffers per session_id
- [x] T028 [P] [US1] Create `src/renderer/components/chat/Text2SqlSkill.tsx` — skill activation UI ("/sql" trigger or button)
- [x] T029 [P] [US1] Create `src/renderer/components/chat/SqlPreviewCard.tsx` — display generated SQL with syntax highlighting
- [x] T030 [P] [US1] Create `src/renderer/components/chat/ResultTable.tsx` — render query results with ColumnHeader types
- [x] T031 [US1] Wire Text2SQL skill into existing chat flow in `src/renderer/components/chat/ChatBubble.tsx`

**Checkpoint**: At this point, User Story 1 should be fully functional — natural language queries generate SQL and return results in chat

---

## Phase 4: User Story 2 - Intelligent Table Discovery Without External Dependencies (Priority: P2)

**Goal**: Enhance discovery accuracy: improve fuzzy matching algorithms, add informal terminology support, optimize for 100+ table schemas

**Independent Test**: Ask "Show orders with customer names" against 200-table DB → verify only orders, customers, and FK-linked tables are selected

### Tests for User Story 2 ⚠️

- [x] T032 [P] [US2] Go unit test: `go-text2sql/tests/discovery_test.go` — fuzzy matching accuracy against synthetic schemas
- [x] T033 [P] [US2] Go integration test: `go-text2sql/tests/integration/discovery_integration_test.go` — discovery against Docker MySQL with 100+ tables

### Implementation for User Story 2

- [x] T037 [US2] Enhance discovery engine with informal terminology matching in `go-text2sql/core/discovery_engine.go`
- [x] T038 [US2] Emit `tables` event with match scores from discovery in `go-text2sql/core/stream_manager.go`
- [x] T039 [P] [US2] Create `src/renderer/components/chat/TableTags.tsx` — display matched table names as tags in chat UI
- [x] T074 [P] [US2] Handle "no tables matched" error path in `go-text2sql/core/discovery_engine.go` — emit clear error when query is ambiguous or unrelated to schema
- [x] T075 [P] [US2] Handle databases with no table comments or FK constraints in `go-text2sql/internal/topology/queries.go` — use name-only matching fallback

**Checkpoint**: At this point, User Stories 1 AND 2 should both work — queries discover relevant tables automatically before SQL generation

---

## Phase 5: User Story 3 - Secure and Safe Query Execution (Priority: P3)

**Goal**: Enhance security with advanced features: entropy-based input validation, resource limit enforcement, comprehensive audit logging, and security violation UI

**Independent Test**: Submit "DELETE FROM users" → verify execution blocked with security violation; submit "SELECT * FROM big_table" → verify LIMIT 100 injected

### Tests for User Story 3 ⚠️

- [x] T040 [P] [US3] Go unit test: `go-text2sql/tests/guard_test.go` — mutation keyword blocking (DROP, DELETE, UPDATE, INSERT, ALTER, TRUNCATE)
- [x] T041 [P] [US3] Go unit test: `go-text2sql/tests/limit_test.go` — LIMIT injection correctness for various query shapes
- [x] T042 [P] [US3] Go unit test: `go-text2sql/tests/self_correction_test.go` — max 3 retries, error prompt construction

### Implementation for User Story 3

- [x] T045 [US3] Enhance security audit with AST validation in `go-text2sql/core/security_audit.go`
- [x] T046 [US3] Enhance self-correction with structured error prompts in `go-text2sql/core/self_correction.go`
- [x] T049 [US3] Emit `error` events with security violations via `go-text2sql/core/stream_manager.go`
- [x] T050 [P] [US3] Create `src/renderer/components/chat/SecurityViolationCard.tsx` — display blocked query reason in chat
- [x] T051 [P] [US3] Create `src/renderer/components/chat/LoadMoreButton.tsx` — fetch next 100 rows for paginated results

**Checkpoint**: All user stories should now be independently functional with security guards active

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Improvements that affect multiple user stories

- [x] T052 [P] Add query result caching in `go-text2sql/core/query_cache.go` (adapted from reference)
- [x] T053 [P] Add audit logging integration in `go-text2sql/core/audit_logger.go` — log all pipeline events to file (adapted from reference)
- [x] T054 Implement `da:chat:text2sqlLoadMore` handler in `src/main/ipc/handlers/chat.ts` for pagination
- [x] T055 Implement `da:chat:text2sqlCancel` handler in `src/main/ipc/handlers/chat.ts` for pipeline cancellation
- [x] T056 [P] Add `text2sql_sessions` persistence in `src/main/db/chat-session.ts` — save query, SQL, status
- [x] T057 [P] Add `text2sql_results` persistence in `src/main/db/query-result.ts` — save full result sets
- [x] T058 [P] Add `text2sql_events` audit log in `src/main/db/` — persist pipeline events for replay
- [x] T059 [P] Add history/replay UI in `src/renderer/components/chat/` — list past queries, rerun from history
- [x] T060 [P] Add concurrent session limit enforcement (max 3) in `src/main/services/text2sql/session-store.ts`
- [x] T061 [P] Build Go binary bundling for Wails packaging — `npm run build:go` script in `package.json`
- [x] T062 E2E test: `tests/e2e/text2sql-lifecycle.spec.ts` — full flow: connect → ask → view SQL → view results → load more
- [x] T063 E2E test: `tests/e2e/text2sql-security.spec.ts` — mutation blocking, LIMIT injection, offline LLM error
- [x] T064 Performance test: verify 10-second end-to-end response time for 100-table schema
- [x] T073 Performance test: verify 500ms max latency between any two consecutive pipeline stage events
- [x] T076 Add lazy loading for large schemas (>1000 tables) in `go-text2sql/internal/topology/graph.go` — paginated metadata scanning with memory limits
- [x] T077 Add schema refresh trigger in `go-text2sql/core/discovery_engine.go` — compare cached topology hash with current schema on each new query session
- [x] T065 Update `AGENTS.md` SPECKIT block to reference 005-text2sql-chat-skill artifacts after implementation

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies — can start immediately
- **Foundational (Phase 2)**: Depends on Setup completion — BLOCKS all user stories
- **User Stories (Phase 3-5)**: All depend on Foundational phase completion
  - User stories can proceed sequentially in priority order (P1 → P2 → P3)
  - US2 (discovery) and US3 (security) have some components that can be worked in parallel with US1 after foundational is complete
- **Polish (Phase 6)**: Depends on all desired user stories being complete

### User Story Dependencies

- **User Story 1 (P1)**: Can start after Foundational (Phase 2) — MVP story
- **User Story 2 (P2)**: Can start after Foundational (Phase 2) — adds table discovery to US1 pipeline
- **User Story 3 (P3)**: Can start after Foundational (Phase 2) — adds security audit to US1 pipeline
- **Cross-story note**: US2 and US3 components are integrated into the US1 pipeline, but can be developed in parallel and plugged in independently

### Within Each User Story

- Tests (if included) MUST be written and FAIL before implementation
- Go core components before Wails integration
- Wails main services before renderer components
- Stream protocol before UI hooks

### Parallel Opportunities

- All Setup tasks marked [P] can run in parallel
- All Foundational tasks marked [P] can run in parallel (within Phase 2)
- Go core components (llm_generator, discovery_engine, security_audit) can be developed in parallel after foundational
- All renderer components marked [P] can run in parallel within each story phase
- Polish phase tasks marked [P] can run in parallel

---

## Parallel Example: User Story 1

```bash
# Launch all Go core components for US1 together:
Task: "go-text2sql/core/llm_generator.go"
Task: "go-text2sql/internal/prompt/templates.go"

# Launch all renderer components for US1 together:
Task: "src/renderer/components/chat/Text2SqlSkill.tsx"
Task: "src/renderer/components/chat/SqlPreviewCard.tsx"
Task: "src/renderer/components/chat/ResultTable.tsx"
Task: "src/renderer/hooks/useText2SqlStream.ts"
Task: "src/renderer/stores/text2sqlStore.ts"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational (CRITICAL — blocks all stories)
3. Complete Phase 3: User Story 1 (basic NL→SQL pipeline without full discovery or advanced security)
4. **STOP and VALIDATE**: Test User Story 1 independently with a simple schema
5. Deploy/demo if ready

### Incremental Delivery

1. Complete Setup + Foundational → Foundation ready
2. Add User Story 1 → Test independently → Deploy/Demo (MVP!)
3. Add User Story 2 → Table discovery enhances US1 → Deploy/Demo
4. Add User Story 3 → Security guards harden US1 → Deploy/Demo
5. Add Polish → Persistence, history, performance → Final release
6. Each story adds value without breaking previous stories

### Parallel Team Strategy

With multiple developers:

1. Team completes Setup + Foundational together
2. Once Foundational is done:
   - Developer A: US1 core pipeline (Go subprocess)
   - Developer B: US1 Wails bridge + frontend
   - Developer C: US2 discovery engine (parallel with US1 development)
   - Developer D: US3 security audit (parallel with US1 development)
3. Integrate US2 and US3 into US1 pipeline
4. Polish phase together

---

## Notes

- [P] tasks = different files, no dependencies
- [Story] label maps task to specific user story for traceability
- Each user story should be independently completable and testable
- Verify tests fail before implementing
- Commit after each task or logical group
- Stop at any checkpoint to validate story independently
- Avoid: vague tasks, same file conflicts, cross-story dependencies that break independence
- Go subprocess binary path: `bin/go-text2sql` (dev), bundled in Wails app resources (production)
