# Implementation Plan: Database Driver Fixes and Frontend Backend Separation

**Branch**: `004-fix-db-drivers-frontend-refactor` | **Date**: 2026-05-19 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `/specs/004-fix-db-drivers-frontend-refactor/spec.md`

## Summary

Refactor the DataAgent Desktop application to fix all four database drivers (SQL Server, MySQL, SQLite, PostgreSQL) so they connect to actual databases using standard Go driver libraries. Audit and refactor all existing frontend code to remove business logic, delegating all data operations to backend Go functions through Wails v3 bindings. Ensure all code meets production standards with comprehensive test coverage.

## Technical Context

**Language/Version**: Go 1.26, TypeScript/React 18  
**Primary Dependencies**: 
- Backend: Wails v3, database/sql, go-sql-driver/mysql, lib/pq, microsoft/go-mssqldb, modernc.org/sqlite
- Frontend: React 18, Vite, Tailwind CSS, Zustand
**Storage**: SQLite (local application data), MySQL, PostgreSQL, SQL Server (external query targets)
**Testing**: Go testing (builtin), Docker containers for integration tests, Playwright for E2E
**Target Platform**: Desktop (Windows 10+, macOS Ventura+)
**Project Type**: Desktop application (Wails v3 + React)
**Performance Goals**: Database connections establish within 3 seconds; queries return results within 5 seconds for datasets under 1M rows
**Constraints**: 
- No CGO (use modernc.org/sqlite instead of mattn/go-sqlite3)
- Zero database credentials in frontend code or logs
- SQL Auditor blocks all non-SELECT by default
**Scale/Scope**: Single-user desktop application; connection pools sized for 1-5 concurrent queries

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

### Principle I: Data Sovereignty ✅
- All SQL execution happens in the local Go backend process
- No raw data leaves the customer's machine
- Schema metadata only transmitted to LLM for SQL generation

### Principle II: Business-Centric Design ✅
- All database errors translated to user-friendly messages in the frontend
- No raw SQL stack traces exposed to users
- Structured error format: `{code: int, message: string, detail: string}`

### Principle III: Dual-Core Isolation ⚠️
**Current Violation**: Frontend `QueryInput.tsx` generates SQL locally and returns mock data. Frontend stores contain connection profiles with potential credential exposure.
**Resolution**: Move all query generation, SQL execution, and data transformation to backend services. Frontend stores keep only UI state.

### Principle IV: Integration Testing Standards ✅
- Docker containers provide ephemeral databases for integration tests
- Mock LLM and Mock DB modes preserved and maintained
- Security injection tests execute on every CI run

### Principle V: Security & Defense ✅
- SQL Auditor continues blocking non-SELECT operations
- Audit logging for all executed queries
- Credentials stored in backend keyring, never in frontend

### Principle VI: Technical Evolution ✅
- Go backend with Wails v3 frontend maintained
- Standard Go database drivers chosen for long-term support

## Project Structure

### Documentation (this feature)

```text
specs/004-fix-db-drivers-frontend-refactor/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/           # Phase 1 output
│   ├── frontend-backend-api.md
│   └── database-driver-interface.md
└── tasks.md             # Phase 2 output (created by /speckit.tasks)
```

### Source Code (repository root)

```text
# Backend (Go)
internal/
├── app/                    # Wails binding layer (thin, no business logic)
│   ├── app.go
│   ├── connection.go       # Connection management bindings
│   ├── query.go            # Query execution bindings
│   ├── dashboard.go        # Dashboard bindings
│   ├── export.go           # Export bindings
│   ├── knowledge.go        # Knowledge base bindings
│   └── events.go           # Event bindings
├── service/                # Business logic layer
│   ├── db/                 # Database services
│   │   ├── connector.go    # Connector interface & factory
│   │   ├── mysql.go        # MySQL driver implementation
│   │   ├── postgres.go     # PostgreSQL driver implementation
│   │   ├── sqlserver.go    # SQL Server driver implementation
│   │   ├── sqlite.go       # SQLite driver implementation
│   │   ├── mock_driver.go  # Mock driver for UI testing
│   │   ├── executor.go     # Query execution service
│   │   ├── harvester.go    # Schema harvesting service
│   │   ├── chart_transformer.go  # Chart data transformation
│   │   └── privilege.go    # Privilege checking
│   ├── ai/                 # AI/LLM services
│   ├── kb/                 # Knowledge base services
│   ├── dashboard/          # Dashboard services
│   └── export/             # Export services
├── repository/             # Data persistence
├── auditor/                # SQL security auditing
└── model/                  # Shared DTOs and entities

# Frontend (React + TypeScript)
frontend/src/
├── components/             # Reusable UI components
│   ├── QueryInput.tsx      # UI only — delegates to backend
│   ├── ChartRenderer.tsx   # UI only
│   ├── ResultsTable.tsx    # UI only
│   ├── ExportDialog.tsx    # UI only
│   └── ...
├── pages/                  # Screen-level components
│   ├── ConnectionSettings.tsx
│   ├── DashboardCanvas.tsx
│   └── ...
├── stores/                 # UI state only (Zustand)
│   ├── queryStore.ts       # Query UI state
│   ├── connectionStore.ts  # Connection UI state
│   ├── dashboardStore.ts   # Dashboard UI state
│   └── knowledgeStore.ts   # Knowledge UI state
├── hooks/                  # UI hooks
└── lib/                    # UI utilities

# Tests
tests/
├── contract/               # Contract tests (Wails bindings)
├── integration/            # Integration tests (with real DBs)
│   ├── mysql_test.go
│   ├── postgres_test.go
│   ├── sqlserver_test.go
│   └── sqlite_test.go
├── e2e/                    # End-to-end tests
└── security/               # Security injection tests

# Scripts
scripts/
├── test-db-setup.sh        # Start test database containers
└── test-db-teardown.sh     # Stop test database containers
```

**Structure Decision**: Single project with clear backend/frontend separation. Backend follows `internal/app` (bindings) → `internal/service` (business logic) → `internal/repository` (persistence) architecture. Frontend is pure UI with all data operations delegated through Wails runtime bindings.

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| Frontend refactoring required | Constitution Principle III requires complete separation; current frontend has SQL generation and mock data | Keeping business logic in frontend violates dual-core isolation and makes testing impossible |

## Implementation Strategy

### Phase 1: Database Driver Implementation

1. **Add dependencies** to `go.mod`
2. **Implement MySQL driver** using `go-sql-driver/mysql`
3. **Implement PostgreSQL driver** using `lib/pq`
4. **Implement SQL Server driver** using `microsoft/go-mssqldb`
5. **Implement SQLite driver** using `modernc.org/sqlite`
6. **Update connector.go** to use actual drivers
7. **Add connection pooling** configuration
8. **Implement error handling** with structured errors

### Phase 2: Backend Service Implementation

1. **Implement connection management** in `internal/app/connection.go`
   - Connection CRUD operations
   - Connection testing with real drivers
   - Schema caching
2. **Implement query execution** in `internal/app/query.go`
   - Natural language query routing to AI service
   - SQL execution through executor
   - Result formatting
3. **Implement dashboard operations** in `internal/app/dashboard.go`
4. **Implement export operations** in `internal/app/export.go`
5. **Implement knowledge base** in `internal/app/knowledge.go`

### Phase 3: Frontend Refactoring

1. **Refactor QueryInput.tsx**
   - Remove local SQL generation
   - Call backend `QueryExecute` via Wails runtime
   - Handle loading states and errors
2. **Refactor ConnectionSettings.tsx**
   - Remove local connection storage
   - Call backend `ConnectionCreate`, `ConnectionTest`, `ConnectionList`
   - Handle connection testing feedback
3. **Update all stores**
   - Ensure stores only hold UI state
   - Remove any data transformation logic
4. **Add error handling**
   - Display structured errors from backend
   - Translate error codes to user-friendly messages

### Phase 4: Testing

1. **Unit tests** for each database driver
   - Connection establishment
   - Query execution
   - Error handling
   - Resource cleanup
2. **Integration tests** with Docker containers
   - MySQL integration test
   - PostgreSQL integration test
   - SQL Server integration test
   - SQLite integration test
3. **Contract tests** for Wails bindings
4. **E2E tests** for critical workflows
5. **Security tests** for SQL injection prevention

## Deliverables

1. Working database drivers for all 4 database types
2. Backend services with actual implementations (no stubs)
3. Frontend with all business logic removed
4. Comprehensive test suite with >80% coverage
5. Zero static analysis warnings
6. Documentation updates

## Success Criteria

All success criteria from the feature specification must be met:
- SC-001: 100% integration test pass rate for all drivers
- SC-002: Zero credentials in frontend
- SC-003: 100% backend function test coverage
- SC-004: Driver test coverage complete
- SC-005: Zero business logic in frontend
- SC-006: Graceful error handling
- SC-007: E2E tests pass
- SC-008: 80% minimum coverage
- SC-009: Zero static analysis findings
- SC-010: Input validation on all endpoints
