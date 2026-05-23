# Tasks: Topology Sample Data Enhancement

**Input**: Design documents from `/specs/006-topology-sample-data/`
**Prerequisites**: plan.md (required), spec.md (required for user stories), research.md, data-model.md, contracts/

**Tests**: Tests ARE required per Constitution Principle IV. Test tasks included in Phase 2.5 and Phase 6.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization and basic structure

- [x] T001 Create sampling configuration structures in `internal/service/text2sql/sampling_config.go`
- [x] T002 [P] Define PII detection patterns in `internal/service/text2sql/pii_patterns.go`
- [x] T003 [P] Extend topology graph structures in `internal/service/text2sql/internal/topology/graph.go` (add SampleData, HasSampling fields to TableNode)
- [x] T004 Create sampler interface and errors in `internal/service/text2sql/sampler.go`

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure that MUST be complete before ANY user story can be implemented

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [x] T005 [P] Implement dialect-specific sampling query builders in `internal/service/text2sql/internal/topology/queries.go` (PostgreSQL, MySQL, SQLite, SQL Server LIMIT/TOP syntax)
- [x] T006 [P] Implement PII filter with regex pattern matching in `internal/service/text2sql/pii_filter.go`
- [x] T007 Implement database connection privilege checker in `internal/service/text2sql/sampler.go` (verify SELECT access before sampling)
- [x] T007a Handle empty tables in `internal/service/text2sql/sampler.go` (skip sampling, build topology from schema metadata only, log at debug level)
- [x] T008 Add sampling config to connection profile model in `internal/model/entity.go`

**Checkpoint**: Foundation ready - user story implementation can now begin in parallel

---

## Phase 2.5: Testing Infrastructure (Constitution IV Compliance)

**Purpose**: Mandatory test scaffolding per Principle IV — MUST complete before user stories.

- [x] T008a [P] Set up testcontainers-go integration test suite in `internal/service/text2sql/sampler_integration_test.go` (PostgreSQL, MySQL, SQLite, SQL Server)
- [x] T008b [P] Implement Mock LLM mode for testing prompt generation without Ollama calls
- [x] T008c [P] Implement Mock DB driver for testing UI rendering with large result sets
- [x] T008d Add security injection tests for sampling queries (DROP, TRUNCATE, DELETE) in `internal/service/text2sql/security_audit_test.go`

**Checkpoint**: All sampling logic can be tested with mock DB, mock LLM, and real containerized databases.

---

## Phase 3: User Story 1 - Accurate Enum Value Filtering (Priority: P1) 🎯 MVP

**Goal**: Detect enum-like columns and collect distinct values for accurate SQL WHERE clause generation

**Independent Test**: Connect to database with `articles` table having `status` column with values ['draft', 'published', 'archived']. Ask "show published articles" and verify SQL uses `status = 'published'`.

### Implementation for User Story 1

- [x] T009 [P] Implement enum column detection heuristic in `internal/service/text2sql/sampler.go` (naming patterns + cardinality check ≤ 50)
- [x] T010 [P] Implement enum value collection in `internal/service/text2sql/sampler.go` (SELECT DISTINCT with dialect-specific LIMIT)
- [x] T011 Integrate enum sampling into topology builder in `internal/service/text2sql/discovery_engine.go` (call sampler during BuildTopology)
- [x] T012 Implement enum prompt formatter in `internal/service/text2sql/prompt_formatter.go` (format as `Column: [value1, value2, ...]`)
- [x] T013 Integrate enum values into LLM prompts in `internal/service/text2sql/internal/prompt/templates.go` (include EnumValueSet in prompt context)
- [x] T014 Add frontend sampling toggle in `frontend/src/components/connection/ConnectionSettings.tsx` (enable/disable sampling)
- [x] T014a Create 50-query enum accuracy benchmark in `internal/service/text2sql/enum_accuracy_benchmark_test.go`. Queries MUST cover: exact match, partial match, negation, and case sensitivity. Target: 95% correct enum values.

**Checkpoint**: At this point, User Story 1 should be fully functional and testable independently

---

## Phase 4: User Story 2 - Data Pattern Awareness (Priority: P2)

**Goal**: Sample representative rows to help LLM understand data patterns (dates, formats, IDs)

**Independent Test**: Connect to database with timestamp columns. Ask "find users created last month" and verify SQL uses correct date format.

### Implementation for User Story 2

- [x] T015 [P] Implement row sampling logic in `internal/service/text2sql/sampler.go` (SELECT * with LIMIT, respect MaxRowsPerTable)
- [x] T016 [P] Implement sample row storage in `internal/service/text2sql/internal/topology/graph.go` (populate TableSample.Rows)
- [x] T017 Implement sample row prompt formatter in `internal/service/text2sql/prompt_formatter.go` (markdown table format)
- [x] T018 Integrate sample rows into LLM prompts in `internal/service/text2sql/internal/prompt/templates.go` (include SampleRow data)
- [x] T019 Implement context window priority fallback in `internal/service/text2sql/prompt_formatter.go` (enum values first, then sample rows, truncate if needed)

**Checkpoint**: At this point, User Stories 1 AND 2 should both work independently

---

## Phase 5: User Story 3 - Secure and Performant Sampling (Priority: P3)

**Goal**: Ensure sampling does not overwhelm databases or expose sensitive data

**Independent Test**: Run topology building against 100+ table database. Verify completion under 5 seconds and 100% SELECT-only compliance.

### Implementation for User Story 3

- [x] T020 Implement per-table sampling timeout in `internal/service/text2sql/sampler.go` (30-second default, abort and continue)
- [x] T021 Implement error handling and graceful degradation in `internal/service/text2sql/sampler.go` (timeout, access denied, network error → schema-only fallback)
- [x] T022 Implement views/procedures exclusion in `internal/service/text2sql/sampler.go` (skip non-base tables)
- [x] T023 [P] Implement observability metrics in `internal/service/text2sql/sampler.go` (duration, rows sampled, enum count, error rate)
- [x] T024 Add PII filter level UI in `frontend/src/components/connection/ConnectionSettings.tsx` (strict/moderate/off dropdown)
- [x] T025 Add sampling config UI controls in `frontend/src/components/connection/ConnectionSettings.tsx` (max rows, max enum values, timeout)

**Checkpoint**: All user stories should now be independently functional

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Improvements that affect multiple user stories

- [x] T026 [P] Add sampling metrics to audit logger in `internal/service/text2sql/audit_logger.go`
- [x] T027 [P] Update security audit to validate sampling queries in `internal/service/text2sql/security_audit.go` (ensure SELECT-only)
- [x] T028 Write quickstart documentation in `specs/006-topology-sample-data/quickstart.md` (user-facing guide)
- [x] T029 Performance optimization: add sampling query result caching within topology build session
- [x] T030 Validate memory usage stays under 10 MB for 50 tables via profiling
- [x] T030a Add E2E window test: "Connect DB → Build Topology → Ask Question → Verify Enum Accuracy" in `tests/e2e/topology_sampling_test.go`

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies - can start immediately
- **Foundational (Phase 2)**: Depends on Setup completion
- **Testing Infrastructure (Phase 2.5)**: Depends on Foundational completion — BLOCKS all user stories
- **User Stories (Phase 3+)**: All depend on Testing Infrastructure (Phase 2.5) completion
  - User stories can then proceed in parallel (if staffed)
  - Or sequentially in priority order (P1 → P2 → P3)
- **Polish (Final Phase)**: Depends on all desired user stories being complete

### User Story Dependencies

- **User Story 1 (P1)**: Can start after Testing Infrastructure (Phase 2.5) - No dependencies on other stories
- **User Story 2 (P2)**: Can start after Testing Infrastructure (Phase 2.5) - Uses prompt formatter from US1
- **User Story 3 (P3)**: Can start after Testing Infrastructure (Phase 2.5) - Uses sampler from US1/US2

### Within Each User Story

- Models before services
- Services before integration
- Core implementation before frontend
- Story complete before moving to next priority

### Parallel Opportunities

- All Setup tasks marked [P] can run in parallel
- All Foundational tasks marked [P] can run in parallel (within Phase 2)
- Once Foundational phase completes, all user stories can start in parallel (if team capacity allows)
- Models within a story marked [P] can run in parallel
- Different user stories can be worked on in parallel by different team members

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational (CRITICAL - blocks all stories)
3. Complete Phase 2.5: Testing Infrastructure (Constitution IV compliance)
4. Complete Phase 3: User Story 1
5. **STOP and VALIDATE**: Test User Story 1 independently
6. Deploy/demo if ready

### Incremental Delivery

1. Complete Setup + Foundational → Foundation ready
2. Add User Story 1 → Test independently → Deploy/Demo (MVP!)
3. Add User Story 2 → Test independently → Deploy/Demo
4. Add User Story 3 → Test independently → Deploy/Demo
5. Each story adds value without breaking previous stories

### Parallel Team Strategy

With multiple developers:

1. Team completes Setup + Foundational together
2. Once Foundational is done:
   - Developer A: User Story 1 (enum detection + prompt integration)
   - Developer B: User Story 2 (row sampling + pattern formatting)
   - Developer C: User Story 3 (security + performance + UI)
3. Stories complete and integrate independently
