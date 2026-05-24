# Tasks: Optimize UI and Storage

**Input**: Design documents from `/specs/012-optimize-ui-storage/`
**Prerequisites**: plan.md (required), spec.md (required for user stories), research.md, data-model.md, contracts/

**Tests**: Integration tests are included as this feature involves data persistence and cross-component interaction.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization and dependencies

- [x] T001 Add `github.com/zalando/go-keyring` dependency to `go.mod` and run `go mod tidy`
- [x] T002 [P] Create `frontend/src/stores/sessionStore.ts` — Zustand store for session state
- [x] T003 [P] Create `frontend/src/stores/settingsStore.ts` — Zustand store for config state

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure that MUST be complete before ANY user story can be implemented

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [x] T004 Create `internal/repository/sqlite.go` — SQLite DB initialization, connection pooling, WAL mode enablement, migration framework with `schema_migrations` table
- [x] T005 [P] Create SQLite migration `001_initial_schema.sql` — `chat_sessions`, `chat_messages`, `connection_profiles` tables with indexes (`idx_sessions_connection`, `idx_sessions_deleted`, `idx_sessions_created`, `idx_messages_session`)
- [x] T006 [P] Create `internal/model/chat.go` — `ChatSession` and `ChatMessage` structs with UUID v4, timestamps, soft-delete
- [x] T007 [P] Create `internal/model/config.go` — `AppConfigFile`, `ThemeConfig`, `LLMConfig`, `SystemConfig` structs with JSON tags
- [x] T008 Create `internal/repository/keyring_os.go` — OS-native keyring wrapper using `zalando/go-keyring` with fallback to existing `KeyringService` when OS keyring is unavailable
- [x] T009 Create `internal/repository/config_file.go` — JSON config file repository with atomic read/write, validation, default generation, SHA-256 checksum, backup creation, and owner-only permissions (FR-014, FR-015, FR-016, FR-017)
- [x] T009a [P] Create `internal/repository/mock_keyring.go` — in-memory keyring implementing same interface as `KeyringOS` for unit tests (Constitution IV)
- [x] T009b [P] Create `internal/repository/mock_sqlite.go` — in-memory SQLite (`:memory:`) wrapper for fast repository unit tests without disk I/O (Constitution IV)
- [x] T010 Create `internal/repository/chat_session.go` — `ChatSessionRepository` with `Create`, `Get`, `ListByConnection`, `Search`, `SoftDelete`, `UpdateName`
- [x] T011 Create `internal/repository/chat_message.go` — `ChatMessageRepository` with `Create`, `ListBySession` (paginated), `CountBySession`
- [x] T064 [P] Update `internal/repository/sqlite.go` — wrap schema migrations in transactions with rollback on failure (FR-035)
- [x] T060 [P] Update `internal/repository/keyring_os.go` — securely clear credential strings from memory after use (overwrite with zeros) (FR-039)

**Checkpoint**: Foundation ready — SQLite schema exists, repositories are functional, config file handling works with versioning/backup/checksum/permissions, keyring fallback tested, migrations are transactional, credentials cleared from memory

---

## Phase 3: User Story 1 — Persistent Chat Sessions with History (Priority: P1) 🎯 MVP

**Goal**: Users can create chat sessions, send messages, close the app, reopen it, and resume with full history intact. Sessions are auto-named via keyword extraction (first 3–5 words, max 50 chars, 500ms timeout).

**Independent Test**: Launch app → create session → send 3 messages → close app → reopen → verify all messages restored in correct order.

### Tests for User Story 1

> **NOTE: Write these tests FIRST, ensure they FAIL before implementation**

- [x] T012 [P] [US1] Integration test: `tests/integration/chat_session_test.go` — create session, persist messages, restart app, verify restoration
- [x] T015 [P] [US1] Performance test: verify message write completes within 200ms (SC-008)
- [x] T039 [US3] Wire up `settingsStore.ts` to Wails settings bindings
- [x] T052 Add `tests/e2e/session_flow.spec.ts` — Playwright E2E: create session → send message → search → delete → verify
- [x] T054 Validate `quickstart.md` — ensure all commands and paths are accurate after implementation
- [x] T055 Security review: verify SQLite file permissions (0600), config file excludes secrets (FR-011a), config file has owner-only permissions (FR-017), export ZIP warns about sensitive data
- [x] T059 [P] Create `internal/repository/audit_log.go` — `AuditLogRepository` with `LogEvent` for sensitive operations (session soft-delete, connection CRUD, export/import). Store in SQLite with append-only, write-once semantics (FR-043)
- [x] T068 [P] Add audit logging calls to `internal/app/chat.go`, `internal/app/connection.go`, `internal/app/export.go` — log all sensitive operations with timestamps and action details

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies — can start immediately
- **Foundational (Phase 2)**: Depends on Setup completion — BLOCKS all user stories
- **User Stories (Phase 3–5)**: All depend on Foundational phase completion
  - User stories can proceed in parallel (if staffed)
  - Or sequentially in priority order (P1 → P2 → P3)
- **Cross-Cutting (Phase 6)**: Depends on US1 (sessions/messages exist to export)
- **Polish (Phase 7)**: Depends on all desired user stories being complete

### User Story Dependencies

- **User Story 1 (P1)**: Can start after Foundational (Phase 2) — No dependencies on other stories
- **User Story 2 (P2)**: Can start after Foundational (Phase 2) — Integrates with US1 sessions but connection repo is independent
- **User Story 3 (P3)**: Can start after Foundational (Phase 2) — Settings are independent of chat/connection logic

### Within Each User Story

- Tests MUST be written and FAIL before implementation
- Models before repositories
- Repositories before services
- Services before Wails bindings
- Bindings before frontend integration
- Story complete before moving to next priority

### Parallel Opportunities

- All Setup tasks marked [P] can run in parallel
- All Foundational tasks marked [P] can run in parallel (within Phase 2)
- Once Foundational phase completes, all user stories can start in parallel (if team capacity allows)
- All tests for a user story marked [P] can run in parallel
- Frontend components within a story marked [P] can run in parallel
- Different user stories can be worked on in parallel by different team members

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational (CRITICAL — blocks all stories)
3. Complete Phase 3: User Story 1
4. **STOP and VALIDATE**: Test User Story 1 independently
5. Deploy/demo if ready

### Incremental Delivery

1. Complete Setup + Foundational → Foundation ready
2. Add User Story 1 → Test independently → Deploy/Demo (MVP!)
3. Add User Story 2 → Test independently → Deploy/Demo
4. Add User Story 3 → Test independently → Deploy/Demo
5. Add Export/Import → Test independently → Deploy/Demo
6. Polish → Final validation

### Parallel Team Strategy

With multiple developers:

1. Team completes Setup + Foundational together
2. Once Foundational is done:
   - Developer A: User Story 1 (chat sessions)
   - Developer B: User Story 2 (connection management)
   - Developer C: User Story 3 (settings)
3. Stories complete and integrate independently
4. Team combines for Export/Import and Polish

---

## Notes

- [P] tasks = different files, no dependencies
- [Story] label maps task to specific user story for traceability
- Each user story should be independently completable and testable
- Verify tests fail before implementing
- Commit after each task or logical group
- Stop at any checkpoint to validate story independently
- Avoid: vague tasks, same file conflicts, cross-story dependencies that break independence
