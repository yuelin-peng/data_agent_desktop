# Tasks: Wails Desktop Application Refactor

**Input**: Design documents from `/specs/003-wails-desktop-refactor/`
**Prerequisites**: plan.md (required), spec.md (required for user stories), research.md, data-model.md, contracts/

**Tests**: Tests are included because the feature specification explicitly mandates comprehensive test coverage (US2, FR-003 through FR-006, SC-002 through SC-007).

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Audit existing codebase, identify discrepancies, and plan the refactor

- [x] T001 Audit existing project structure in `internal/`, `frontend/`, `tests/` and map all files to target architecture defined in plan.md
- [x] T002 Identify dead code (unreferenced functions, unreachable branches) across `internal/` and `frontend/src/`
- [x] T003 [P] Identify unused dependencies in `go.mod` and `frontend/package.json`
- [x] T004 Inventory existing tests and document coverage gaps per domain (`ai`, `db`, `kb`, `dashboard`, `export`, `repository`, `auditor`)

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core layer restructuring that MUST be complete before ANY user story can be validated

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [x] T005 [P] Refactor `internal/model/` — consolidate DTOs in `dto.go`, entities in `entity.go`, errors in `error.go` with clear separation
- [x] T006 [P] Refactor `internal/repository/` — ensure each entity has dedicated storage file (`connection.go`, `query.go`, `dashboard.go`, `widget.go`, `config.go`, `audit.go`, `alias.go`, `document.go`, `chunk.go`, `metric.go`, `keyring.go`, `schema.go`, `cleanup.go`) with clear interfaces
- [x] T007 [P] Refactor `internal/auditor/` — ensure `auditor.go` has no external dependencies violating layer rules; preserve `auditor_test.go`
- [x] T008 Refactor `internal/app/` — verify all binding files (`app.go`, `connection.go`, `dashboard.go`, `events.go`, `export.go`, `knowledge.go`, `query.go`, `system.go`) contain ONLY bridge logic and delegate to services
- [x] T009 Verify unidirectional dependency flow: Frontend → App Binding → Service → Repository using `go list -deps` or static analysis; document any violations
- [x] T073 [P] Implement panic recovery middleware in `internal/app/app.go` that catches all panics and returns structured JSON errors with code, message, and detail fields
- [x] T074 [P] Add unit tests in `internal/app/app_test.go` verifying panic recovery returns correct structured JSON error format
- [x] T075 [P] Audit all files in `internal/app/` (`app.go`, `connection.go`, `dashboard.go`, `events.go`, `export.go`, `knowledge.go`, `query.go`, `system.go`) and remove any business logic, SQL execution, or direct database access; delegate to service layer
- [x] T076 [P] Add architecture test in `tests/contract/` verifying `internal/app/` imports do not include `internal/service/db` drivers or SQL execution packages directly
- [x] T077 [P] Verify `internal/service/ai/mock_llm.go` implements a complete Mock LLM interface matching the production LLM adapter; add missing methods if needed
- [x] T078 [P] Add abnormal-case test in `internal/service/ai/ai_test.go` verifying Mock LLM returns expected fixed responses and handles error injection
- [x] T079 [P] Verify `internal/service/db/mock_driver.go` implements a complete Mock DB interface capable of simulating large result sets (>10,000 rows) for UI performance testing
- [x] T080 [P] Add edge-case test in `internal/service/db/db_test.go` verifying Mock DB driver simulates timeout and connection failure scenarios
- [x] T081 [P] Add import rule verification script or test that enforces Frontend → App Binding → Service → Repository dependency direction; `internal/app/` MUST NOT import `internal/repository/`
- [x] T082 [P] Run dependency analysis (`go list -deps`) and document any circular dependencies; resolve all violations before proceeding to user stories
- [x] T083 [P] Add edge-case test in `internal/auditor/auditor_test.go` verifying the auditor blocks each dangerous command type (UPDATE, DELETE, DROP, INSERT, ALTER, TRUNCATE) by default
- [x] T084 [P] Add normal-case test in `internal/auditor/auditor_test.go` verifying SELECT statements are permitted without blocking
- [x] T085 [P] Implement privilege detection in `internal/service/db/privilege.go` that checks connection credentials for elevated write permissions
- [x] T086 [P] Add abnormal-case test in `internal/service/db/db_test.go` verifying privilege detection correctly identifies elevated vs read-only connections
- [x] T087 [P] Add frontend warning display test in `frontend/src/stores/` or component tests verifying the warning UI renders when elevated privileges are detected

**Checkpoint**: Foundation ready — core layers are correctly separated and user story implementation can now begin in parallel

---

## Phase 3: User Story 1 - Maintain All Existing Functionality (Priority: P1) 🎯 MVP

**Goal**: Preserve all existing behavior so that 100% of previously passing tests continue to pass after the structural refactor

**Independent Test**: Run the full existing test suite (`go test ./...`, `npm test`, contract tests, integration tests, security tests, E2E tests) and confirm zero failures with identical assertions

### Tests for User Story 1

> **NOTE: These validation tests run AFTER refactor moves to confirm nothing broke**

- [x] T010 [P] [US1] Run Go unit tests for all `internal/service/` domains and verify no regressions
- [x] T011 [P] [US1] Run Go unit tests for `internal/repository/` and `internal/auditor/` and verify no regressions
- [x] T012 [P] [US1] Run contract tests in `tests/contract/` and verify all pass
- [x] T013 [P] [US1] Run integration tests in `tests/integration/` and verify all pass
- [x] T014 [P] [US1] Run security injection tests in `tests/security/` and verify all pass
- [x] T015 [P] [US1] Run E2E tests in `tests/e2e/` and verify all pass
- [x] T016 [P] [US1] Run frontend unit tests and verify all pass

### Implementation for User Story 1

- [x] T017 [P] [US1] Refactor `internal/service/ai/` — ensure `generator.go`, `mcp.go`, `prompt.go`, `mock_llm.go` are properly organized and preserve behavior
- [x] T018 [P] [US1] Refactor `internal/service/db/` — ensure `connector.go`, `executor.go`, `harvester.go`, `privilege.go`, `chart_transformer.go` and all driver files (`mysql.go`, `postgres.go`, `sqlserver.go`, `sqlite.go`, `mock_driver.go`) preserve behavior
- [x] T019 [P] [US1] Refactor `internal/service/kb/` — ensure `alias.go`, `chunker.go`, `formula.go`, `index.go`, `pii.go`, `pii_patterns.go` preserve behavior
- [x] T020 [P] [US1] Refactor `internal/service/dashboard/` — ensure `service.go` preserves behavior
- [x] T021 [P] [US1] Refactor `internal/service/export/` — ensure `image.go` and `pdf.go` preserve behavior
- [x] T022 [P] [US1] Refactor `frontend/src/` — ensure `main.tsx`, `App.tsx`, `components/`, `pages/`, `stores/`, `hooks/`, `lib/` preserve behavior

**Checkpoint**: At this point, User Story 1 should be fully functional — all existing tests pass and all features work identically to pre-refactor

---

## Phase 4: User Story 2 - Comprehensive Test Coverage (Priority: P1)

**Goal**: Achieve minimum 80% code coverage with every function tested for normal, edge, and abnormal cases

**Independent Test**: Run coverage analysis (`go test -cover`, frontend coverage) and verify every exported/significant function has tests for all three case types and overall coverage is >= 80%

### Tests for User Story 2

> **NOTE: Write these tests for currently untested or under-tested functions**

- [x] T023 [P] [US2] Add missing normal-case unit tests for `internal/service/ai/` functions in `internal/service/ai/ai_test.go`
- [x] T024 [P] [US2] Add missing edge-case unit tests for `internal/service/ai/` functions in `internal/service/ai/ai_test.go`
- [x] T025 [P] [US2] Add missing abnormal-case unit tests for `internal/service/ai/` functions in `internal/service/ai/ai_test.go`
- [x] T026 [P] [US2] Add missing normal-case unit tests for `internal/service/db/` functions in `internal/service/db/db_test.go`
- [x] T027 [P] [US2] Add missing edge-case unit tests for `internal/service/db/` functions in `internal/service/db/db_test.go`
- [x] T028 [P] [US2] Add missing abnormal-case unit tests for `internal/service/db/` functions in `internal/service/db/db_test.go`
- [x] T029 [P] [US2] Add missing normal-case unit tests for `internal/service/kb/` functions in `internal/service/kb/kb_test.go`
- [x] T030 [P] [US2] Add missing edge-case unit tests for `internal/service/kb/` functions in `internal/service/kb/kb_test.go`
- [x] T031 [P] [US2] Add missing abnormal-case unit tests for `internal/service/kb/` functions in `internal/service/kb/kb_test.go`
- [x] T032 [P] [US2] Add missing normal-case unit tests for `internal/service/dashboard/` functions in new `internal/service/dashboard/service_test.go`
- [x] T033 [P] [US2] Add missing edge-case unit tests for `internal/service/dashboard/` functions in `internal/service/dashboard/service_test.go`
- [x] T034 [P] [US2] Add missing abnormal-case unit tests for `internal/service/dashboard/` functions in `internal/service/dashboard/service_test.go`
- [x] T035 [P] [US2] Add missing normal-case unit tests for `internal/service/export/` functions in new `internal/service/export/export_test.go`
- [x] T036 [P] [US2] Add missing edge-case unit tests for `internal/service/export/` functions in `internal/service/export/export_test.go`
- [x] T037 [P] [US2] Add missing abnormal-case unit tests for `internal/service/export/` functions in `internal/service/export/export_test.go`
- [x] T038 [P] [US2] Add missing normal-case unit tests for `internal/repository/` functions in `internal/repository/repository_test.go`
- [x] T039 [P] [US2] Add missing edge-case unit tests for `internal/repository/` functions in `internal/repository/repository_test.go`
- [x] T040 [P] [US2] Add missing abnormal-case unit tests for `internal/repository/` functions in `internal/repository/repository_test.go`
- [x] T041 [P] [US2] Add missing normal-case unit tests for `internal/auditor/` functions in `internal/auditor/auditor_test.go`
- [x] T042 [P] [US2] Add missing edge-case unit tests for `internal/auditor/` functions in `internal/auditor/auditor_test.go`
- [x] T043 [P] [US2] Add missing abnormal-case unit tests for `internal/auditor/` functions in `internal/auditor/auditor_test.go`
- [x] T044 [P] [US2] Add frontend utility function tests in `frontend/src/lib/` (new or existing test files)
- [x] T045 [P] [US2] Add frontend store tests in `frontend/src/stores/` (new or existing test files)

### Implementation for User Story 2

- [x] T046 [US2] Run full test suite (`go test ./...`, `npm test`, all test categories) and generate coverage report
- [x] T047 [US2] Verify code coverage meets minimum 80% threshold across all backend service domains, repository layers, and frontend utility functions
- [x] T048 [US2] Document any functions that cannot reasonably be tested and justify exclusions in coverage report

**Checkpoint**: At this point, User Stories 1 AND 2 should both work — existing functionality preserved AND comprehensive test coverage achieved

---

## Phase 5: User Story 3 - Desktop-Native Architecture (Priority: P2)

**Goal**: Ensure the application runs as a native desktop window with clear backend/frontend separation via Wails v3

**Independent Test**: Build and launch the application; verify a native window opens, the React UI renders, and frontend actions trigger backend responses through the bridge

### Tests for User Story 3

- [x] T049 [US3] Verify `main.go` initializes Wails v3 application with correct `application.Options` and `WebviewWindowOptions`
- [x] T050 [US3] Verify `build/config.yml` contains valid Wails v3 desktop configuration
- [x] T051 [US3] Verify frontend `index.html` loads correctly in the embedded WebView
- [x] T052 [US3] Verify frontend-backend bridge communication works for all `internal/app/` binding methods

### Implementation for User Story 3

- [x] T053 [P] [US3] Ensure `main.go` only contains Wails initialization and service wiring (no business logic)
- [x] T054 [P] [US3] Ensure `internal/app/app.go` exposes the `App` struct with all binding methods delegating to services
- [x] T055 [P] [US3] Verify backend business logic runs in the native Go process while frontend renders in embedded WebView
- [x] T056 [US3] Verify application launches as native desktop window within 3 seconds on supported platforms

**Checkpoint**: All user stories 1-3 should now be independently functional and verifiable

---

## Phase 6: User Story 4 - Organized Project Structure (Priority: P2)

**Goal**: Ensure the codebase follows the well-defined project structure with clear separation of concerns

**Independent Test**: Inspect the directory structure and verify every file resides in its designated location according to the architecture specification in plan.md

### Tests for User Story 4

- [x] T057 [P] [US4] Verify top-level repository structure matches spec (`main.go`, `build/config.yml`, `Taskfile.yml`, `internal/`, `frontend/`, `scripts/`, `tests/`)
- [x] T058 [P] [US4] Verify `internal/` structure matches spec (`app/`, `service/ai|db|kb|dashboard|export`, `repository/`, `auditor/`, `model/`)
- [x] T059 [P] [US4] Verify `frontend/src/` structure matches spec (`main.tsx`, `App.tsx`, `components/`, `pages/`, `stores/`)

### Implementation for User Story 4

- [x] T060 [P] [US4] Remove identified dead code (unreferenced functions, unreachable branches) from `internal/` and `frontend/src/`
- [x] T061 [P] [US4] Remove identified unused dependencies from `go.mod` and `frontend/package.json`
- [x] T062 [P] [US4] Move any misplaced files to their designated architectural locations
- [x] T063 [P] [US4] Verify all source files reside in correct locations per the architecture spec; document any justified exceptions
- [x] T088 [P] [US4] Implement `frontend/src/components/TitleBar.tsx` with native window controls (close, minimize, maximize) and drag support integrating with Wails v3 window chrome
- [x] T089 [P] [US4] Add unit tests for `frontend/src/components/TitleBar.tsx` verifying window control events and platform-specific behavior
- [x] T090 [US4] Verify frontend state management in `frontend/src/stores/` follows a predictable unidirectional pattern with immutable updates, devtool integration, and clear event sourcing from backend bindings

**Checkpoint**: All user stories 1-4 complete; structure is clean and consistent

---

## Phase 7: Polish & Cross-Cutting Concerns

**Purpose**: Final validation, build tooling, and documentation alignment

- [x] T064 [P] Update `Taskfile.yml` with consistent `build`, `dev`, `test`, and `coverage` tasks
- [x] T065 [P] Update `scripts/start.sh` to launch desktop app correctly
- [x] T066 [P] Update `scripts/test.sh` to run full Go + frontend test suite with coverage reporting
- [x] T067 [P] Update `build/config.yml` with Wails v3 desktop configuration if missing or outdated
- [x] T068 Run final full test suite validation — all tests must pass with zero failures
- [x] T069 Run final coverage validation — minimum 80% across all domains must be met
- [x] T070 Verify `quickstart.md` instructions work end-to-end on a clean checkout
- [x] T071 Final review against `spec.md` success criteria (SC-001 through SC-007)
- [x] T072 Update `AGENTS.md` SPECKIT references if any artifact paths changed during refactor
- [x] T091 [P] Optimize Go test suite execution time to meet <5 minute target; investigate slow tests, parallelize where safe, and document any tests that cannot be sped up
- [x] T092 [P] Optimize application launch time to meet <3 second target; profile `main.go` and Wails initialization, defer non-critical setup, and document any platform-specific limitations

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies — can start immediately
- **Foundational (Phase 2)**: Depends on Setup completion — BLOCKS all user stories
- **User Stories (Phase 3-6)**: All depend on Foundational phase completion
  - User stories can then proceed in parallel (if staffed)
  - Or sequentially in priority order (US1 → US2 → US3 → US4)
- **Polish (Phase 7)**: Depends on all desired user stories being complete

### User Story Dependencies

- **User Story 1 (P1)**: Can start after Foundational (Phase 2) — No dependencies on other stories
- **User Story 2 (P1)**: Can start after Foundational (Phase 2) — Depends on US1 being stable (tests must pass before coverage analysis is meaningful)
- **User Story 3 (P2)**: Can start after Foundational (Phase 2) — Depends on US1 (app must function before architecture is validated)
- **User Story 4 (P2)**: Can start after Foundational (Phase 2) — Depends on US1 and US2 (structure cleanup should happen after functionality and tests are stable)

### Within Each User Story

- Tests (if included) MUST be written and FAIL before implementation (for new tests in US2)
- For US1: Run existing tests AFTER refactor moves to verify no regression
- Core implementation before integration
- Story complete before moving to next priority

### Parallel Opportunities

- All Setup tasks marked [P] can run in parallel
- All Foundational tasks marked [P] can run in parallel (within Phase 2)
- Once Foundational phase completes:
  - US1 service refactor tasks (T017-T021) can run in parallel
  - US1 test validation tasks (T010-T016) can run in parallel
- US2 test writing tasks (T023-T045) can run in parallel by domain
- US3 verification tasks (T049-T052) can run in parallel
- US4 verification tasks (T057-T059) can run in parallel
- Polish tasks marked [P] can run in parallel

---

## Parallel Example: User Story 2

```bash
# Launch all test-writing tasks for a single domain together:
Task: "Add missing normal-case unit tests for internal/service/ai/ in internal/service/ai/ai_test.go"
Task: "Add missing edge-case unit tests for internal/service/ai/ in internal/service/ai/ai_test.go"
Task: "Add missing abnormal-case unit tests for internal/service/ai/ in internal/service/ai/ai_test.go"

# Launch all test-writing tasks for different domains together:
Task: "Add tests for internal/service/ai/"
Task: "Add tests for internal/service/db/"
Task: "Add tests for internal/service/kb/"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational (CRITICAL — blocks all stories)
3. Complete Phase 3: User Story 1 (Preserve functionality, all tests pass)
4. **STOP and VALIDATE**: Test User Story 1 independently — all existing tests must pass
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
   - Developer A: User Story 1 (service refactoring + test validation)
   - Developer B: User Story 2 (test coverage — can start once US1 is stable)
   - Developer C: User Story 3 + 4 (architecture validation + structure cleanup)
3. Stories complete and integrate independently

---

## Notes

- [P] tasks = different files, no dependencies
- [Story] label maps task to specific user story for traceability
- Each user story should be independently completable and testable
- For US2: Verify tests fail before implementing (TDD approach for new tests)
- For US1: Run existing tests AFTER refactor to verify no regression
- Commit after each task or logical group
- Stop at any checkpoint to validate story independently
- Avoid: vague tasks, same file conflicts, cross-story dependencies that break independence
