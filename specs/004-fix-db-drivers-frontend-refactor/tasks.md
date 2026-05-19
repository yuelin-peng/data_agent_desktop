# Tasks: Database Driver Fixes and Frontend Backend Separation

**Input**: Design documents from `/specs/004-fix-db-drivers-frontend-refactor/`
**Prerequisites**: plan.md (required), spec.md (required for user stories), research.md, data-model.md, contracts/

**Tests**: Tests are included as explicitly requested in the feature specification.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization and dependency setup

- [x] T001 Add database driver dependencies to go.mod (github.com/go-sql-driver/mysql, github.com/lib/pq, github.com/microsoft/go-mssqldb, modernc.org/sqlite)
- [x] T002 [P] Create test database container scripts in scripts/test-db-setup.sh and scripts/test-db-teardown.sh
- [x] T003 [P] Update frontend package.json with any required Wails runtime bindings updates
- [x] T004 Run go mod tidy to resolve all backend dependencies

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure that MUST be complete before ANY user story can be implemented

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [x] T005 [P] Implement ConnectionProfileDTO in internal/model/dto.go with validation rules
- [x] T006 [P] Implement QueryResultDTO and QueryRequestDTO in internal/model/dto.go
- [x] T007 [P] Implement ErrorDTO with structured error format in internal/model/error.go
- [x] T008 Implement ErrorRecord entity in internal/model/entity.go
- [x] T009 Update Connector interface in internal/service/db/connector.go with connection pooling support
- [x] T010 Implement connection pool configuration (max open, max idle, lifetime) in internal/service/db/connector.go
- [x] T011 Implement TestConnection helper in internal/service/db/connector.go with timeout handling

**Checkpoint**: Foundation ready - user story implementation can now begin in parallel

---

## Phase 3: User Story 1 - Connect to Real Databases (Priority: P1) 🎯 MVP

**Goal**: Implement working database drivers for SQL Server, MySQL, SQLite, and PostgreSQL that connect to actual databases

**Independent Test**: Configure each database driver type, attempt connection to a live database instance, and verify queries execute successfully

### Tests for User Story 1

> **NOTE: Write these tests FIRST, ensure they FAIL before implementation**

- [x] T012 [P] [US1] Write unit tests for ConnectorFactory in internal/service/db/db_test.go
- [x] T013 [P] [US1] Write unit tests for MySQL connection string construction in internal/service/db/mysql_test.go
- [x] T014 [P] [US1] Write unit tests for PostgreSQL connection string construction in internal/service/db/postgres_test.go
- [x] T015 [P] [US1] Write unit tests for SQL Server connection string construction in internal/service/db/sqlserver_test.go
- [x] T016 [P] [US1] Write unit tests for SQLite file path handling in internal/service/db/sqlite_test.go
- [x] T017 [P] [US1] Write integration test for MySQL with Docker in tests/integration/mysql_test.go
- [x] T018 [P] [US1] Write integration test for PostgreSQL with Docker in tests/integration/postgres_test.go
- [x] T019 [P] [US1] Write integration test for SQL Server with Docker in tests/integration/sqlserver_test.go
- [x] T020 [P] [US1] Write integration test for SQLite with temp files in tests/integration/sqlite_test.go

### Implementation for User Story 1

- [x] T021 [P] [US1] Implement MySQL driver with connection string builder in internal/service/db/mysql.go
- [x] T022 [P] [US1] Implement PostgreSQL driver with connection string builder in internal/service/db/postgres.go
- [x] T023 [P] [US1] Implement SQL Server driver with connection string builder in internal/service/db/sqlserver.go
- [x] T024 [P] [US1] Implement SQLite driver with file path handling in internal/service/db/sqlite.go
- [x] T025 [US1] Update ConnectorFactory to instantiate real drivers in internal/service/db/connector.go
- [x] T026 [US1] Implement connection error formatting with structured messages in internal/service/db/connector.go
- [x] T027 [US1] Add connection pooling configuration per driver type in internal/service/db/connector.go
- [x] T028 [US1] Implement connection timeout and context cancellation in internal/service/db/connector.go

**Checkpoint**: At this point, User Story 1 should be fully functional - all 4 database drivers connect to real databases

---

## Phase 4: User Story 2 - Clean Frontend Backend Separation (Priority: P1)

**Goal**: Remove all business logic from frontend and delegate to backend Go functions through Wails bindings

**Independent Test**: Perform UI actions requiring backend processing and verify no business logic exists in frontend code

### Tests for User Story 2

> **NOTE: Write these tests FIRST, ensure they FAIL before implementation**

- [x] T029 [P] [US2] Write contract test for connection management bindings in tests/contract/connection_test.go
- [x] T030 [P] [US2] Write contract test for query execution bindings in tests/contract/query_test.go
- [x] T031 [P] [US2] Write integration test for frontend-backend data flow in tests/integration/frontend_backend_test.go

### Implementation for User Story 2

- [x] T032 [US2] Implement ConnectionList binding in internal/app/connection.go
- [x] T033 [US2] Implement ConnectionCreate binding with validation in internal/app/connection.go
- [x] T034 [US2] Implement ConnectionTest binding with real driver testing in internal/app/connection.go
- [x] T035 [US2] Implement ConnectionDelete binding in internal/app/connection.go
- [x] T036 [US2] Implement ConnectionGetSchema binding in internal/app/connection.go
- [x] T037 [US2] Implement QueryExecute binding with AI service routing in internal/app/query.go
- [x] T038 [US2] Implement QueryReExecute binding in internal/app/query.go
- [x] T039 [US2] Implement QueryHistoryList binding in internal/app/query.go
- [x] T040 [US2] Refactor QueryInput.tsx to remove SQL generation and delegate to backend QueryExecute
- [x] T041 [US2] Refactor ConnectionSettings.tsx to remove local connection storage and delegate to backend bindings
- [x] T042 [US2] Update queryStore.ts to hold only UI state (remove data transformation)
- [x] T043 [US2] Update connectionStore.ts to hold only UI state (remove credential handling)
- [x] T044 [US2] Update dashboardStore.ts to hold only UI state
- [x] T045 [US2] Update knowledgeStore.ts to hold only UI state
- [x] T046 [US2] Add frontend error display component for structured errors in frontend/src/components/ErrorDisplay.tsx
- [x] T047 [US2] Add frontend loading states for backend operations in frontend/src/components/QueryProgress.tsx

**Checkpoint**: At this point, User Stories 1 AND 2 should both work independently - drivers connect and frontend delegates all operations

---

## Phase 5: User Story 3 - Production Quality Code (Priority: P2)

**Goal**: Ensure all code meets production standards with proper error handling, logging, security, and resource management

**Independent Test**: Run static code analysis, security scanning, and review error handling patterns across the codebase

### Tests for User Story 3

> **NOTE: Write these tests FIRST, ensure they FAIL before implementation**

- [x] T048 [P] [US3] Write security injection tests in tests/security/injection_test.go
- [x] T049 [P] [US3] Write panic recovery tests in internal/app/app_test.go
- [x] T050 [P] [US3] Write input validation tests in internal/app/validation_test.go

### Implementation for User Story 3

- [x] T051 [US3] Implement input validation middleware in internal/app/validation.go
- [x] T052 [US3] Implement structured error response builder in internal/model/error.go
- [x] T053 [US3] Implement panic recovery in all Wails binding methods in internal/app/*.go
- [x] T054 [US3] Implement secure credential storage using OS keyring in internal/repository/keyring.go
- [x] T055 [US3] Implement structured logging with log levels in internal/app/logging.go
- [x] T056 [US3] Add sensitive data redaction to logs in internal/app/logging.go
- [x] T057 [US3] Verify SQL Auditor integration blocks non-SELECT by default in internal/auditor/auditor.go
- [x] T058 [US3] Implement connection leak detection and cleanup in internal/service/db/connector.go
- [x] T059 [US3] Add query timeout handling (30s default) in internal/service/db/executor.go
- [x] T060 [US3] Implement graceful connection closure on application shutdown in internal/app/app.go
- [x] T061 [US3] Add resource cleanup for cancelled queries in internal/service/db/executor.go

**Checkpoint**: At this point, code meets production standards with error handling, logging, and security in place

---

## Phase 6: User Story 4 - Comprehensive Test Coverage (Priority: P2)

**Goal**: Ensure every feature has automated tests covering normal, edge, and abnormal cases

**Independent Test**: Run the complete test suite and verify coverage metrics meet 80% target

### Tests for User Story 4

> **NOTE: Write these tests FIRST, ensure they FAIL before implementation**

- [x] T062 [P] [US4] Write unit tests for backend service functions in internal/service/db/db_test.go
- [x] T063 [P] [US4] Write unit tests for error handling in internal/model/error_test.go
- [x] T064 [P] [US4] Write unit tests for input validation in internal/app/validation_test.go
- [x] T065 [P] [US4] Write E2E test for database connection workflow in tests/e2e/connection_e2e_test.go
- [x] T066 [P] [US4] Write E2E test for query execution workflow in tests/e2e/query_e2e_test.go
- [x] T067 [P] [US4] Write E2E test for export workflow in tests/e2e/export_e2e_test.go
- [x] T068 [P] [US4] Write contract tests for all Wails bindings in tests/contract/*_test.go
- [x] T069 [P] [US4] Write integration tests for database driver error scenarios in tests/integration/driver_error_test.go

### Implementation for User Story 4

- [x] T070 [US4] Add test coverage reporting configuration in Taskfile.yml or Makefile
- [x] T071 [US4] Ensure mock driver tests pass and maintain parity in internal/service/db/mock_driver.go
- [x] T072 [US4] Add build tags for integration tests (//go:build integration) in tests/integration/*_test.go
- [x] T073 [US4] Configure CI pipeline to run unit tests, integration tests, and security tests
- [x] T074 [US4] Add test data fixtures for consistent test scenarios in tests/fixtures/

**Checkpoint**: All user stories should now be independently functional with comprehensive test coverage

---

## Phase 7: Polish & Cross-Cutting Concerns

**Purpose**: Final improvements affecting all user stories

- [x] T075 [P] Run go vet, go fmt, and static analysis across all modified code
- [x] T076 [P] Update AGENTS.md with any final documentation changes
- [x] T077 [P] Update quickstart.md with testing instructions and troubleshooting
- [x] T078 Verify all success criteria (SC-001 through SC-010) are met
- [x] T079 Perform security audit of all modified files
- [x] T080 Run full test suite and verify 80% coverage target
- [x] T081 [P] Clean up any TODO comments or temporary code
- [x] T082 [P] Update README.md with any architecture changes
- [x] T083 Generate updated Wails bindings after all API changes
- [x] T084 Verify no database credentials exist in frontend build artifacts

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies - can start immediately
- **Foundational (Phase 2)**: Depends on Setup completion - BLOCKS all user stories
- **User Stories (Phase 3-6)**: All depend on Foundational phase completion
  - User stories can then proceed in parallel (if staffed)
  - Or sequentially in priority order (P1 → P2)
- **Polish (Phase 7)**: Depends on all desired user stories being complete

### User Story Dependencies

- **User Story 1 (P1)**: Can start after Foundational (Phase 2) - No dependencies on other stories
- **User Story 2 (P1)**: Can start after Foundational (Phase 2) - Integrates with US1 drivers but should be independently testable
- **User Story 3 (P2)**: Can start after Foundational (Phase 2) - Cross-cutting concerns applied to all code
- **User Story 4 (P2)**: Can start after Foundational (Phase 2) - Tests all previous stories

### Within Each User Story

- Tests (if included) MUST be written and FAIL before implementation
- Models/DTOs before services
- Services before bindings
- Core implementation before integration
- Story complete before moving to next priority

### Parallel Opportunities

- All Setup tasks marked [P] can run in parallel
- All Foundational tasks marked [P] can run in parallel (within Phase 2)
- All 4 database driver implementations (T021-T024) can run in parallel
- All frontend store updates (T042-T045) can run in parallel
- All test writing tasks within a story marked [P] can run in parallel
- Different user stories can be worked on in parallel by different team members

---

## Parallel Example: User Story 1

```bash
# Launch all driver implementations together:
Task: "Implement MySQL driver in internal/service/db/mysql.go"
Task: "Implement PostgreSQL driver in internal/service/db/postgres.go"
Task: "Implement SQL Server driver in internal/service/db/sqlserver.go"
Task: "Implement SQLite driver in internal/service/db/sqlite.go"

# Launch all integration tests together:
Task: "Write integration test for MySQL in tests/integration/mysql_test.go"
Task: "Write integration test for PostgreSQL in tests/integration/postgres_test.go"
Task: "Write integration test for SQL Server in tests/integration/sqlserver_test.go"
Task: "Write integration test for SQLite in tests/integration/sqlite_test.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational (CRITICAL - blocks all stories)
3. Complete Phase 3: User Story 1 (Database drivers)
4. **STOP and VALIDATE**: Test all database drivers independently
5. Demo driver connectivity

### Incremental Delivery

1. Complete Setup + Foundational → Foundation ready
2. Add User Story 1 → Test all drivers → Demo (MVP!)
3. Add User Story 2 → Test frontend/backend separation → Demo
4. Add User Story 3 → Test production quality → Demo
5. Add User Story 4 → Verify test coverage → Release ready
6. Each story adds value without breaking previous stories

### Parallel Team Strategy

With multiple developers:

1. Team completes Setup + Foundational together
2. Once Foundational is done:
   - Developer A: User Story 1 (drivers) + User Story 4 (driver tests)
   - Developer B: User Story 2 (frontend/backend separation)
   - Developer C: User Story 3 (production quality - cross-cutting)
3. Stories complete and integrate independently

---

## Notes

- [P] tasks = different files, no dependencies
- [Story] label maps task to specific user story for traceability
- Each user story should be independently completable and testable
- Verify tests fail before implementing
- Commit after each task or logical group
- Stop at any checkpoint to validate story independently
- Avoid: vague tasks, same file conflicts, cross-story dependencies that break independence
- Tests are mandatory per feature specification - do not skip test tasks
