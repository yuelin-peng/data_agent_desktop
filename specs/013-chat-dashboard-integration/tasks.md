# Tasks: Chat Page Enhancements with Dashboard Integration

**Input**: Design documents from `/specs/013-chat-dashboard-integration/`  
**Prerequisites**: plan.md, spec.md, data-model.md, contracts/wails-bindings.md, research.md  

**Tests**: Not explicitly requested — test tasks omitted. Add test tasks if TDD approach is adopted later.

**Organization**: Tasks grouped by user story to enable independent implementation and testing.

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Verify dependencies and install missing packages

- [X] T001 Verify react-grid-layout is installed in `frontend/package.json` and add if missing
- [X] T002 Verify echarts-for-react is installed in `frontend/package.json` and add if missing
- [X] T003 [P] Run `wails dev` smoke test to confirm project builds after dependency changes

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Database schema migrations and shared model updates that ALL user stories depend on

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [X] T004 [P] Add `draft_content` column to `chat_sessions` via SQLite migration script in `internal/repository/sqlite.go`
- [X] T005 [P] Create `dashboards` table in SQLite via migration in `internal/repository/sqlite.go`
- [X] T006 [P] Create `pinned_charts` table in SQLite via migration in `internal/repository/sqlite.go`
- [X] T007 [P] Create `dashboard_inputs` table in SQLite via migration in `internal/repository/sqlite.go`
- [X] T008 Extend `model.ChatSession` with `DraftContent` field in `internal/model/chat.go`
- [X] T009 Extend `model.Dashboard` with soft-delete and auto-refresh fields in `internal/model/entity.go`
- [X] T010 Create `model.DashboardInput` entity in `internal/model/entity.go`
- [X] T011 Create `model.PinnedChart` entity in `internal/model/entity.go`
- [X] T012 Create `model.ExtractedFieldDTO` in `internal/model/dto.go`

**Checkpoint**: Foundation ready — all tables exist, models updated, user story implementation can now begin in parallel

---

## Phase 2b: Integration Tests (Constitution Requirement)

**Purpose**: Integration tests using testcontainers-go per Constitution Principle IV

**⚠️ CRITICAL**: These tests MUST pass before any user story is marked complete

- [X] T072 [P] Integration test: Session rename/delete with SQLite persistence in `tests/integration/session_management_test.go`
- [X] T073 [P] Integration test: Dashboard CRUD and pinning with testcontainers-go in `tests/integration/dashboard_pinning_test.go`
- [X] T074 [P] Integration test: Draft persistence across session switches in `tests/integration/draft_persistence_test.go`
- [X] T075 [P] Integration test: Message copy clipboard verification in `tests/integration/message_copy_test.go`
- [X] T076 [P] Integration test: LLM input extraction with Mock LLM mode in `tests/integration/llm_extraction_test.go`

---

## Phase 3: User Story 1 — Session Management (Priority: P1) 🎯 MVP

**Goal**: Enable users to rename and soft-delete chat sessions with persistent changes

**Independent Test**: Create sessions, rename them, delete them, restart app — verify all changes persisted and soft-deleted sessions are hidden

### Implementation for User Story 1

- [X] T013 [P] [US1] Extend `ChatSessionRepository.UpdateName` with name validation in `internal/repository/chat_session.go`
- [X] T014 [P] [US1] Add `ChatSessionRepository.GetDraft` and `SaveDraft` methods in `internal/repository/chat_session.go`
- [X] T015 [US1] Extend `ChatBindings.RenameSession` with validation and structured errors in `internal/app/chat.go`
- [X] T016 [US1] Extend `ChatBindings.DeleteSession` with confirmation flow and audit logging in `internal/app/chat.go`
- [X] T017 [US1] Add `GetSessionDraft` and `SaveSessionDraft` bindings in `internal/app/chat.go`
- [X] T018 [US1] Extend `sessionStore.ts` with per-session draft map and rename/delete actions in `frontend/src/stores/sessionStore.ts`
- [X] T019 [US1] Add rename action (inline edit or modal) to `SessionSidebar.tsx` in `frontend/src/components/chat/SessionSidebar.tsx`
- [X] T020 [US1] Add delete action with confirmation dialog to `SessionSidebar.tsx` in `frontend/src/components/chat/SessionSidebar.tsx`
- [X] T021 [US1] Add duplicate name discriminator display logic in `frontend/src/components/chat/SessionSidebar.tsx`
- [X] T022 [US1] Handle active session deletion redirect in `ChatPage.tsx` in `frontend/src/pages/ChatPage.tsx`
- [X] T023 [US1] Add soft-deleted session hidden-state filtering in `frontend/src/components/chat/SessionGroup.tsx`

**Checkpoint**: User Story 1 fully functional — sessions can be renamed, soft-deleted, and drafts persisted

---

## Phase 4: User Story 2 — SQL Pinning and Dashboard Integration (Priority: P2)

**Goal**: Allow users to pin SQL query results from chat to dashboards with multiple chart types and persistent layouts

**Independent Test**: Run SQL in chat, pin to a new dashboard, select chart type, verify chart renders and layout persists after restart

### Implementation for User Story 2

- [X] T024 [P] [US2] Create `DashboardRepository` (SQLite) in `internal/repository/dashboard.go` (replaces FileDB)
- [X] T025 [P] [US2] Create `PinnedChartRepository` in `internal/repository/pinned_chart.go`
- [X] T026 [US2] Extend `dashboard.Service` with SQLite-backed CRUD and soft-delete in `internal/service/dashboard/service.go`
- [X] T027 [US2] Create `chart_service.go` with SQL execution and data transformation in `internal/service/dashboard/chart_service.go`
- [X] T028 [US2] Extend `DashboardBindings` with full CRUD operations in `internal/app/dashboard.go`
- [X] T029 [US2] Add `DashboardPinChart` binding with SQL validation in `internal/app/dashboard.go`
- [X] T030 [US2] Add `DashboardRefreshChart` binding in `internal/app/dashboard.go`
- [X] T031 [US2] Add `DashboardSetAutoRefresh` binding in `internal/app/dashboard.go`
- [X] T032 [US2] Extend `dashboardStore.ts` with CRUD, layout, and auto-refresh state in `frontend/src/stores/dashboardStore.ts`
- [X] T033 [US2] Extend `DashboardList.tsx` with create/rename/delete dashboard UI in `frontend/src/pages/DashboardList.tsx`
- [X] T034 [US2] Extend `DashboardCanvas.tsx` with chart rendering and auto-refresh toggle in `frontend/src/pages/DashboardCanvas.tsx`
- [X] T035 [US2] Extend `DashboardGrid.tsx` with react-grid-layout persistence in `frontend/src/components/DashboardGrid.tsx`
- [X] T036 [US2] Create `PinChartModal.tsx` for chart type selection and dashboard choice in `frontend/src/components/dashboard/PinChartModal.tsx`
- [X] T037 [US2] Create `ChartRenderer.tsx` wrapper for all 7 ECharts types in `frontend/src/components/dashboard/ChartRenderer.tsx`
- [X] T038 [P] [US2] Create `AreaChart.tsx` component in `frontend/src/components/charts/AreaChart.tsx`
- [X] T039 [P] [US2] Create `ScatterChart.tsx` component in `frontend/src/components/charts/ScatterChart.tsx`
- [X] T040 [P] [US2] Create `TableChart.tsx` component in `frontend/src/components/charts/TableChart.tsx`
- [X] T041 [US2] Add pin action button to chat message bubbles in `frontend/src/components/chat/ChatBubble.tsx`
- [X] T042 [US2] Handle "no dashboards exist" flow during pinning in `frontend/src/components/dashboard/PinChartModal.tsx`
- [X] T080 [US2] Add chart type switcher UI in chart configuration panel in `frontend/src/components/dashboard/ChartConfigPanel.tsx`
- [X] T081 [US2] Add `DashboardUpdateChartType` binding implementation in `internal/app/dashboard.go`

**Checkpoint**: User Stories 1 and 2 both work independently — dashboards can be created, SQL pinned, charts rendered

---

## Phase 5: User Story 3 — Draft Input Independence (Priority: P3)

**Goal**: Each chat session maintains its own draft input, saved on blur and session switch

**Independent Test**: Type drafts in multiple sessions, switch between them, close and reopen app — verify each session retains its unique draft

### Implementation for User Story 3

- [X] T043 [US3] Extend `ChatInput.tsx` to load session-specific draft on mount in `frontend/src/components/chat/ChatInput.tsx`
- [X] T044 [US3] Add window blur draft save handler in `frontend/src/pages/ChatPage.tsx`
- [X] T045 [US3] Add session switch draft save handler in `frontend/src/pages/ChatPage.tsx`
- [X] T046 [US3] Add draft clear on message send in `frontend/src/components/chat/ChatInput.tsx`
- [X] T047 [US3] Add draft restore when returning to a session in `frontend/src/components/chat/ChatInput.tsx`

**Checkpoint**: All user stories 1–3 independently functional — draft independence works across sessions

---

## Phase 6: User Story 4 — Chat Message Copy (Priority: P4)

**Goal**: Users can copy any chat message (user or assistant) to clipboard

**Independent Test**: Click copy on various message types, paste externally, verify exact match including special characters

### Implementation for User Story 4

- [X] T048 [US4] Add copy button to user message bubbles in `frontend/src/components/chat/ChatBubble.tsx`
- [X] T049 [US4] Add copy button to assistant message bubbles in `frontend/src/components/chat/ChatBubble.tsx`
- [X] T050 [US4] Implement clipboard copy logic using browser Clipboard API in `frontend/src/lib/clipboard.ts`
- [X] T051 [US4] Handle copy for messages with markdown/code blocks in `frontend/src/components/chat/ChatBubble.tsx`

**Checkpoint**: All user stories 1–4 independently functional — message copy works for all content types

---

## Phase 7: User Story 5 — Smart Input Field Extraction (Priority: P5)

**Goal**: LLM-powered identification of dashboard input fields with dropdown and date filter support

**Independent Test**: Pin SQL with LLM extraction enabled, verify suggested fields populate dropdown/date controls, verify filtering applies to compatible charts

### Implementation for User Story 5

- [X] T052 [US5] Create `llm/extractor.go` with prompt template and field extraction logic in `internal/service/llm/extractor.go`
- [X] T053 [US5] Add `ExtractInputFields` binding with 5s timeout in `internal/app/dashboard.go`
- [X] T054 [US5] Create `dashboard_input.go` repository in `internal/repository/dashboard_input.go`
- [X] T055 [US5] Create `input_service.go` with dropdown population and date filtering in `internal/service/dashboard/input_service.go`
- [X] T056 [US5] Add `DashboardAddInput`, `DashboardRemoveInput`, `DashboardGetInputValues` bindings in `internal/app/dashboard.go`
- [X] T057 [US5] Extend `PinChartModal.tsx` with LLM extraction trigger and review step in `frontend/src/components/dashboard/PinChartModal.tsx`
- [X] T058 [US5] Create `DashboardInputConfig.tsx` for LLM suggestion review UI in `frontend/src/components/dashboard/DashboardInputConfig.tsx`
- [X] T059 [US5] Create `DashboardInputBar.tsx` for global filter controls in `frontend/src/components/dashboard/DashboardInputBar.tsx`
- [X] T060 [US5] Implement dropdown input with distinct value population in `frontend/src/components/dashboard/DashboardInputBar.tsx`
- [X] T061 [US5] Implement date/time range input in `frontend/src/components/dashboard/DashboardInputBar.tsx`
- [X] T062 [US5] Add global filter application to compatible charts in `frontend/src/components/dashboard/ChartRenderer.tsx`
- [X] T063 [US5] Add LLM unavailable fallback handling in `frontend/src/components/dashboard/PinChartModal.tsx`

**Checkpoint**: All five user stories independently functional — LLM extraction, input configuration, and global filtering work end-to-end

---

## Phase 8: Polish & Cross-Cutting Concerns

**Purpose**: Migration, error handling, performance, and integration validation

- [X] T064 Create FileDB-to-SQLite dashboard migration script in `scripts/migrate-dashboards.go`
- [X] T065 Add error boundary for dashboard components in `frontend/src/components/ErrorBoundaries.tsx`
- [X] T066 Add loading states for chart refresh and input population in `frontend/src/components/dashboard/ChartRenderer.tsx`
- [X] T067 [P] Add structured error codes (4500–4599 range) for dashboard operations in `internal/model/error.go`
- [X] T068 Add audit logging for dashboard create/delete/pin actions in `internal/service/dashboard/service.go`
- [X] T071 [P] Extend `DashboardBindings` to delegate audit calls to service layer in `internal/app/dashboard.go`
- [X] T069 Verify Dual-Core Isolation: ensure no business logic in bindings (code review checkpoint)
- [X] T070 Run quickstart.md validation scenarios end-to-end

### Security Tests (Constitution Requirement)

- [X] T077 Add security injection tests for pinned chart SQL refresh in `tests/security/chart_sql_injection_test.go`
- [X] T078 Add security injection tests for dashboard pin SQL validation in `tests/security/pin_sql_injection_test.go`
- [X] T079 [P] Verify SQL Auditor intercepts DROP/TRUNCATE in chart re-execution paths in `tests/security/auditor_interception_test.go`

---

## Dependencies & Execution Order

### Phase Dependencies

- **Phase 1 (Setup)**: No dependencies — can start immediately
- **Phase 2 (Foundational)**: Depends on Setup — BLOCKS all user stories
- **Phase 3–7 (User Stories)**: All depend on Foundational (Phase 2)
  - Can proceed sequentially in priority order (P1 → P2 → P3 → P4 → P5)
  - Or in parallel if team capacity allows
- **Phase 8 (Polish)**: Depends on all desired user stories being complete

### User Story Dependencies

- **US1 (P1)**: No dependencies on other stories — can ship as MVP alone
- **US2 (P2)**: Independent of US1 but shares database connection context
- **US3 (P3)**: Builds on US1's session infrastructure
- **US4 (P4)**: Independent — can be implemented in parallel with any story
- **US5 (P5)**: Builds on US2's dashboard and chart infrastructure

### Within Each User Story

- Models before repositories
- Repositories before services
- Services before bindings
- Bindings before frontend components
- Core UI before integration logic

### Parallel Opportunities

- All Setup tasks (T001–T003) can run in parallel
- All Foundational migrations (T004–T007) can run in parallel
- All model updates (T008–T012) can run in parallel
- Within US1: T013–T014 and T018–T021 can run in parallel
- Within US2: T024–T025, T038–T040 can run in parallel
- Within US5: T052–T056 can run in parallel with frontend work
- US4 (copy) can be implemented fully in parallel with any other story

---

## Parallel Example: User Story 1

```bash
# Launch repository and store work in parallel:
Task: "Extend ChatSessionRepository.UpdateName with name validation in internal/repository/chat_session.go"
Task: "Add ChatSessionRepository.GetDraft and SaveDraft methods in internal/repository/chat_session.go"
Task: "Extend sessionStore.ts with per-session draft map and rename/delete actions in frontend/src/stores/sessionStore.ts"

# Then UI components:
Task: "Add rename action to SessionSidebar.tsx in frontend/src/components/chat/SessionSidebar.tsx"
Task: "Add delete action with confirmation dialog to SessionSidebar.tsx in frontend/src/components/chat/SessionSidebar.tsx"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational (CRITICAL — blocks all stories)
3. Complete Phase 3: User Story 1 (Session Management)
4. **STOP and VALIDATE**: Test rename, delete, draft persistence independently
5. Deploy/demo if ready

### Incremental Delivery

1. Complete Setup + Foundational → Foundation ready
2. Add User Story 1 → Test independently → Deploy/Demo (MVP!)
3. Add User Story 2 → Test independently → Deploy/Demo
4. Add User Story 3 → Test independently → Deploy/Demo
5. Add User Story 4 → Test independently → Deploy/Demo
6. Add User Story 5 → Test independently → Deploy/Demo
7. Each story adds value without breaking previous stories

### Parallel Team Strategy

With multiple developers:

1. Team completes Setup + Foundational together
2. Once Foundational is done:
   - Developer A: User Story 1 + User Story 3 (session-focused)
   - Developer B: User Story 2 + User Story 5 (dashboard-focused)
   - Developer C: User Story 4 (copy — independent, can help others)
3. Stories complete and integrate independently

---

## Notes

- Total tasks: 81
- Tasks with [P] marker: 20 parallelizable
- MVP scope: User Story 1 only (T001–T023)
- Each user story is independently completable and testable
- Stop at any checkpoint to validate a story independently
- Avoid cross-story dependencies that break independence
