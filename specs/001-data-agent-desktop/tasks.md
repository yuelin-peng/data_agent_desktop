# Tasks: DataAgent-Desktop

**Input**: Design documents from `/specs/001-data-agent-desktop/`
**Prerequisites**: plan.md (required), spec.md (required for user stories), research.md, data-model.md, contracts/

**Tests**: Test tasks are included per the Integration Testing Standards constitution principle.
Tests marked with [P] can run in parallel with implementation tasks.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3, US4)
- Include exact file paths in descriptions

## Path Conventions

- **Backend**: `internal/`, `tests/` at repository root
- **Frontend**: `frontend/src/` for React components

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization and basic structure

- [x] T001 Initialize Wails v3 project with `wails3 init` and configure `build/config.yml`
- [x] T002 [P] Set up Go module with required backend dependencies (sqlx, modernc.org/sqlite, go-keyring, testcontainers-go)
- [x] T003 [P] Initialize React 19 + Vite frontend in `frontend/` with Tailwind CSS and Shadcn UI
- [x] T004 [P] Configure ESLint, Prettier, and Go vet/fmt for code quality
- [x] T005 [P] Set up frontend dependency management (Zustand, ECharts, react-grid-layout)
- [x] T006 Create project directory structure per plan.md (`internal/app/`, `internal/service/`, `internal/repository/`, `internal/auditor/`, `internal/model/`, `tests/`)

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure that MUST be complete before ANY user story can be implemented

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [x] T007 Create shared DTO models in `internal/model/dto.go` (ConnectionProfileDTO, QueryRequestDTO, QueryResultDTO, ErrorDTO)
- [x] T008 [P] Create entity models in `internal/model/entity.go` (ConnectionProfile, QuerySession, AuditLog)
- [x] T009 Implement SQLite database initialization and migration runner in `internal/repository/db.go`
- [x] T010 [P] Create local SQLite repository layer for connection_profiles in `internal/repository/connection.go`
- [x] T011 [P] Create local SQLite repository layer for query_sessions in `internal/repository/query.go`
- [x] T012 [P] Create local SQLite repository layer for audit_logs in `internal/repository/audit.go`
- [x] T013 Implement error handling infrastructure with structured JSON errors in `internal/model/error.go`
- [x] T014 [P] Implement Mock LLM adapter for testing in `internal/service/ai/mock_llm.go`
- [x] T015 [P] Implement Mock DB driver for UI testing in `internal/service/db/mock_driver.go`
- [x] T016 Set up Wails app bindings skeleton in `internal/app/app.go` with event publishing infrastructure
- [x] T017 Configure OS keyring integration wrapper in `internal/repository/keyring.go`
- [x] T018 Implement app configuration repository in `internal/repository/config.go`

**Checkpoint**: Foundation ready - user story implementation can now begin in parallel

---

## Phase 3: User Story 1 - Natural Language Data Query (Priority: P1) 🎯 MVP

**Goal**: Connect to a local/private database, ask questions in plain English, and receive accurate results in a structured data table.

**Independent Test**: Connect to a test database, ask a business question in natural language, and verify a correct data table is returned within 30 seconds.

### Tests for User Story 1

- [x] T019 [P] [US1] Contract test for Connection Management bindings in `tests/contract/connection_test.go`
- [x] T020 [P] [US1] Integration test for MySQL connector in `tests/integration/mysql_test.go`
- [x] T021 [P] [US1] Integration test for PostgreSQL connector in `tests/integration/postgres_test.go`
- [x] T022 [P] [US1] Security injection test suite setup (10 initial patterns) in `tests/security/injection_test.go`

### Implementation for User Story 1

- [x] T023 [P] [US1] Create database connector abstraction in `internal/service/db/connector.go`
- [x] T024 [P] [US1] Implement MySQL connector in `internal/service/db/mysql.go`
- [x] T025 [P] [US1] Implement PostgreSQL connector in `internal/service/db/postgres.go`
- [x] T026 [P] [US1] Implement SQL Server connector in `internal/service/db/sqlserver.go`
- [x] T027 [P] [US1] Implement SQLite connector in `internal/service/db/sqlite.go`
- [x] T027a [P] [US1] Implement privilege detection scanner in `internal/service/db/privilege.go`
- [x] T028 [US1] Implement schema harvester service in `internal/service/db/harvester.go` (depends on T023)
- [x] T029 [US1] Implement schema cache repository in `internal/repository/schema.go`
- [x] T030 [US1] Implement MCP protocol adapter in `internal/service/ai/mcp.go`
- [x] T031 [US1] Implement LLM prompt builder in `internal/service/ai/prompt.go`
- [x] T032 [US1] Implement SQL generation service in `internal/service/ai/generator.go` (depends on T030, T031)
- [x] T033 [US1] Implement SQL auditor service in `internal/auditor/auditor.go`:
  - AST-based parsing for PostgreSQL (via pg_query_go)
  - Regex deny-list + whitelist fallback for MySQL, SQL Server, SQLite
  - Statement-type enumeration ensuring only read operations pass
- [x] T034 [US1] Implement query execution orchestrator in `internal/service/db/executor.go` (depends on T023, T033)
- [x] T035 [US1] Implement Wails bindings for Connection Management in `internal/app/connection.go`
- [x] T036 [US1] Implement Wails bindings for Query Execution in `internal/app/query.go`
- [x] T037 [P] [US1] Create frontend Connection Settings page in `frontend/src/pages/ConnectionSettings.tsx`
- [x] T038 [P] [US1] Create frontend Query Input component in `frontend/src/components/QueryInput.tsx`
- [x] T039 [P] [US1] Create frontend Results Table component in `frontend/src/components/ResultsTable.tsx`
- [x] T040 [P] [US1] Create frontend connection store in `frontend/src/stores/connectionStore.ts`
- [x] T041 [P] [US1] Create frontend query store in `frontend/src/stores/queryStore.ts`

**Checkpoint**: At this point, User Story 1 should be fully functional and testable independently

---

## Phase 4: User Story 2 - Visual Analytics (Priority: P2)

**Goal**: Generate interactive charts (line, bar, pie, KPI cards) from natural language questions.

**Independent Test**: Ask "Show sales trend by region for the last quarter" and verify an interactive time-series chart with proper axes, legend, and data points is rendered correctly.

### Tests for User Story 2

- [x] T042 [P] [US2] Contract test for Query Execution with visualization in `tests/contract/query_visual_test.go`
- [x] T043 [P] [US2] Integration test for chart data transformation in `tests/integration/chart_data_test.go`

### Implementation for User Story 2

- [x] T044 [US2] Implement chart data transformer service in `internal/service/db/chart_transformer.go`
- [x] T045 [US2] Implement export service for PNG/SVG in `internal/service/export/image.go`
- [x] T046 [US2] Implement export service for PDF in `internal/service/export/pdf.go`
- [x] T047 [US2] Update Wails Query Execution binding to support visualization_type in `internal/app/query.go`
- [x] T048 [US2] Add Wails Export bindings in `internal/app/export.go`
- [x] T049 [P] [US2] Create frontend Line/Area Chart component in `frontend/src/components/charts/LineChart.tsx`
- [x] T050 [P] [US2] Create frontend Bar Chart component in `frontend/src/components/charts/BarChart.tsx`
- [x] T051 [P] [US2] Create frontend Pie/Donut Chart component in `frontend/src/components/charts/PieChart.tsx`
- [x] T052 [P] [US2] Create frontend KPI Card component in `frontend/src/components/charts/KpiCard.tsx`
- [x] T053 [P] [US2] Create frontend Chart Renderer wrapper in `frontend/src/components/ChartRenderer.tsx`
- [x] T054 [P] [US2] Create frontend visualization type selector in `frontend/src/components/VisualizationSelector.tsx`
- [x] T055 [P] [US2] Create frontend export dialog in `frontend/src/components/ExportDialog.tsx`

**Checkpoint**: At this point, User Stories 1 AND 2 should both work independently

---

## Phase 5: User Story 3 - Dashboard Builder (Priority: P3)

**Goal**: Create persistent dashboards by arranging multiple query results into a custom drag-and-drop canvas layout that automatically saves and restores across sessions.

**Independent Test**: Add multiple charts and tables to a canvas, arrange them in a custom layout, close the application, reopen it, and verify the exact same layout and widgets are restored.

### Tests for User Story 3

- [x] T056 [P] [US3] Contract test for Dashboard Management bindings in `tests/contract/dashboard_test.go`
- [x] T057 [P] [US3] Integration test for dashboard persistence in `tests/integration/dashboard_persist_test.go`

### Implementation for User Story 3

- [x] T058 [P] [US3] Create Dashboard repository in `internal/repository/dashboard.go`
- [x] T059 [P] [US3] Create DashboardWidget repository in `internal/repository/widget.go`
- [x] T060 [US3] Implement dashboard service in `internal/service/dashboard/service.go` (depends on T058, T059)
- [x] T061 [US3] Implement widget service in `internal/service/dashboard/widget.go` (depends on T060)
- [x] T062 [US3] Implement Wails bindings for Dashboard Management in `internal/app/dashboard.go`
- [x] T063 [US3] Implement Wails event publisher for dashboard:auto-saved in `internal/app/events.go`
- [x] T064 [P] [US3] Create frontend Dashboard Canvas page in `frontend/src/pages/DashboardCanvas.tsx`
- [x] T065 [P] [US3] Create frontend Dashboard Grid using react-grid-layout in `frontend/src/components/DashboardGrid.tsx`
- [x] T066 [P] [US3] Create frontend Widget Wrapper component in `frontend/src/components/WidgetWrapper.tsx`
- [x] T067 [P] [US3] Create frontend dashboard store in `frontend/src/stores/dashboardStore.ts`
- [x] T068 [P] [US3] Create frontend auto-save hook in `frontend/src/hooks/useAutoSave.ts`
- [x] T069 [P] [US3] Create frontend dashboard list page in `frontend/src/pages/DashboardList.tsx`

**Checkpoint**: At this point, User Stories 1, 2, AND 3 should all work independently

---

## Phase 6: User Story 4 - Business Knowledge Base (Priority: P4)

**Goal**: Define custom business metrics, map cryptic field names to friendly aliases, and upload business rule documentation.

**Independent Test**: Define a custom metric formula, ask a natural language question that references the metric by its business name, and verify the system applies the formula correctly in the generated query and results.

### Tests for User Story 4

- [x] T070 [P] [US4] Contract test for Knowledge Base bindings in `tests/contract/knowledge_test.go`
- [x] T071 [P] [US4] Integration test for metric formula application in `tests/integration/metric_formula_test.go`

### Implementation for User Story 4

- [x] T072 [P] [US4] Create BusinessMetric repository in `internal/repository/metric.go`
- [x] T073 [P] [US4] Create FieldAlias repository in `internal/repository/alias.go`
- [x] T074 [P] [US4] Create KnowledgeDocument repository in `internal/repository/document.go`
- [x] T075 [P] [US4] Create DocumentChunk repository in `internal/repository/chunk.go`
- [x] T076 [US4] Implement metric formula parser/evaluator in `internal/service/kb/formula.go` (depends on T072)
- [x] T077 [US4] Implement field alias resolution service in `internal/service/kb/alias.go` (depends on T073)
- [x] T078 [US4] Implement document chunking service in `internal/service/kb/chunker.go` (depends on T074)
- [x] T079 [US4] Implement lightweight vector/index service in `internal/service/kb/index.go` (depends on T078)
- [x] T080 [US4] Implement PII detection service with local pattern library in `internal/service/kb/pii.go`
- [x] T081 [US4] Update LLM prompt builder to include Knowledge Base context in `internal/service/ai/prompt.go`
- [x] T082 [US4] Implement Wails bindings for Knowledge Base in `internal/app/knowledge.go`
- [x] T083 [P] [US4] Create frontend Metric Builder page in `frontend/src/pages/MetricBuilder.tsx`
- [x] T084 [P] [US4] Create frontend Alias Manager page in `frontend/src/pages/AliasManager.tsx`
- [x] T085 [P] [US4] Create frontend Document Upload component in `frontend/src/components/DocumentUpload.tsx`
- [x] T086 [P] [US4] Create frontend knowledge base store in `frontend/src/stores/knowledgeStore.ts`
- [x] T087 [P] [US4] Create frontend PII masking indicator in `frontend/src/components/PiiMaskIndicator.tsx`

**Checkpoint**: All user stories should now be independently functional

---

## Phase 7: Polish & Cross-Cutting Concerns

**Purpose**: Improvements that affect multiple user stories

- [x] T088 [P] Implement remaining security injection tests (40+ patterns) in `tests/security/injection_test.go`
- [x] T089 [P] Implement SQL Server integration tests with testcontainers-go in `tests/integration/sqlserver_test.go`
- [x] T090 [P] Implement contract tests for all Wails bindings in `tests/contract/`
- [x] T090a [P] Implement E2E window test covering full lifecycle in `tests/e2e/lifecycle_test.go`:
  Connect DB → Ask Question → Generate Chart → Drag Layout → Restart App → Verify offline report loading
- [x] T091 [P] Add PII pattern library expansion (credit cards, national IDs, phone numbers) in `internal/service/kb/pii_patterns.go`
- [x] T092 Implement storage quota monitoring and FIFO cleanup in `internal/repository/cleanup.go`
- [x] T093 Implement Wails event publisher for storage:quota-warning in `internal/app/events.go`
- [x] T094 Implement offline mode detection and graceful degradation in `internal/app/system.go`
- [x] T095 [P] Add frontend error boundary and business-friendly error display in `frontend/src/components/ErrorBoundary.tsx`
- [x] T096 [P] Add frontend loading states and progress indicators in `frontend/src/components/QueryProgress.tsx`
- [x] T097 [P] Optimize ECharts rendering performance for large datasets in `frontend/src/lib/echarts-config.ts`
- [x] T098 [P] Add frontend keyboard navigation and accessibility attributes in `frontend/src/lib/a11y.ts`
- [x] T099 Implement build configuration for cross-platform compilation in `build/config.yml` and CI scripts
- [x] T099a [P] Configure Wails build pipeline for native installers (.exe for Windows, .dmg for macOS)
- [x] T100 Update quickstart.md with final developer instructions and troubleshooting

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies - can start immediately
- **Foundational (Phase 2)**: Depends on Setup completion - BLOCKS all user stories
- **User Stories (Phase 3+)**: All depend on Foundational phase completion
  - User stories can then proceed in parallel (if staffed)
  - Or sequentially in priority order (P1 → P2 → P3 → P4)
- **Polish (Final Phase)**: Depends on all desired user stories being complete

### User Story Dependencies

- **User Story 1 (P1)**: Can start after Foundational (Phase 2) - No dependencies on other stories
- **User Story 2 (P2)**: Can start after Foundational (Phase 2) - Integrates with US1 query execution but independently testable with mock data
- **User Story 3 (P3)**: Can start after Foundational (Phase 2) - Integrates with US1/US2 but independently testable with mock widgets
- **User Story 4 (P4)**: Can start after Foundational (Phase 2) - Enhances US1 query context but independently testable

### Within Each User Story

- Models before services
- Services before Wails bindings
- Backend bindings before frontend components
- Core implementation before integration
- Story complete before moving to next priority

### Parallel Opportunities

- All Setup tasks marked [P] can run in parallel
- All Foundational tasks marked [P] can run in parallel (within Phase 2)
- Once Foundational phase completes, all user stories can start in parallel (if team capacity allows)
- All tests for a user story marked [P] can run in parallel
- Models within a story marked [P] can run in parallel
- Frontend components within a story marked [P] can run in parallel
- Different user stories can be worked on in parallel by different team members

---

## Parallel Example: User Story 1

```bash
# Launch all backend models for User Story 1 together:
Task: "Create database connector abstraction in internal/service/db/connector.go"
Task: "Implement MySQL connector in internal/service/db/mysql.go"
Task: "Implement PostgreSQL connector in internal/service/db/postgres.go"
Task: "Implement schema cache repository in internal/repository/schema.go"

# Launch all frontend components for User Story 1 together:
Task: "Create frontend Connection Settings page in frontend/src/pages/ConnectionSettings.tsx"
Task: "Create frontend Query Input component in frontend/src/components/QueryInput.tsx"
Task: "Create frontend Results Table component in frontend/src/components/ResultsTable.tsx"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational (CRITICAL - blocks all stories)
3. Complete Phase 3: User Story 1
4. **STOP and VALIDATE**: Test User Story 1 independently
   - Connect to test database
   - Ask natural language question
   - Verify correct data table within 30 seconds
5. Deploy/demo if ready

### Incremental Delivery

1. Complete Setup + Foundational → Foundation ready
2. Add User Story 1 → Test independently → Deploy/Demo (MVP!)
3. Add User Story 2 → Test independently → Deploy/Demo
4. Add User Story 3 → Test independently → Deploy/Demo
5. Add User Story 4 → Test independently → Deploy/Demo
6. Each story adds value without breaking previous stories

### Parallel Team Strategy

With multiple developers:

1. Team completes Setup + Foundational together
2. Once Foundational is done:
   - Developer A: User Story 1 (core query pipeline)
   - Developer B: User Story 2 (visualizations + export)
   - Developer C: User Story 3 (dashboard builder)
   - Developer D: User Story 4 (knowledge base + PII)
3. Stories complete and integrate independently
4. Team converges on Phase 7: Polish & Security Hardening

---

## Notes

- [P] tasks = different files, no dependencies
- [Story] label maps task to specific user story for traceability
- Each user story should be independently completable and testable
- Verify tests fail before implementing
- Commit after each task or logical group
- Stop at any checkpoint to validate story independently
- Avoid: vague tasks, same file conflicts, cross-story dependencies that break independence
- Per Dual-Core Isolation principle: NO business logic in `internal/app` binding methods
- Per Data Sovereignty principle: NO raw data transmitted to external services
- Per Security & Defense principle: ALL SQL MUST pass auditor before execution
