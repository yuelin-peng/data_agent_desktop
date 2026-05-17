# Implementation Plan: Wails Desktop Application Refactor

**Branch**: `003-wails-desktop-refactor` | **Date**: 2026-05-17 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `/specs/003-wails-desktop-refactor/spec.md`

**Note**: This template is filled in by the `/speckit.plan` command. See `.specify/templates/plan-template.md` for the execution workflow.

## Summary

Refactor the existing DataAgent Desktop application to adhere to a strict Wails v3 desktop architecture with Go 1.26 backend and React + TypeScript frontend. The refactor preserves all existing functionality and tests while reorganizing the codebase into a well-defined project structure. All dead code and unused dependencies are removed. Comprehensive test coverage is added to reach a minimum of 80% overall coverage, with every function tested for normal, edge, and abnormal cases.

## Technical Context

**Language/Version**: Go 1.26 + TypeScript/React 18  
**Primary Dependencies**: Wails v3, React 18, Vite, Zustand, shadcn/ui, database drivers (mysql, postgres, sqlserver, sqlite), testcontainers-go, testify  
**Storage**: JSON file-based persistence, SQLite for local cache and audit logs  
**Testing**: Go test + testify, Vitest, Playwright  
**Target Platform**: Windows 10/11 (22H2+), macOS Ventura (v13+)  
**Project Type**: desktop-app  
**Performance Goals**: App launch <3s, test suite <5min, dashboard interactions 60fps  
**Constraints**: No performance regression limit; preserve all existing tests; 80% code coverage minimum; backward data compatibility not required  
**Scale/Scope**: Single-user desktop application; local-only execution

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Evaluation |
|-----------|--------|------------|
| I. Data Sovereignty | ✅ PASS | All SQL execution is local. Only de-identified schema metadata is transmitted to LLM APIs. No raw business data leaves the local network. |
| II. Business-Centric Design | ✅ PASS | The UI abstracts technical complexity (SQL generation, database errors) into business-friendly experiences. The application ships as a one-click installer with no manual setup. |
| III. Dual-Core Isolation | ✅ PASS | `internal/app` contains Wails bindings only. `internal/service` contains pure business logic. `internal/repository` handles persistence. Dependencies flow: Frontend → App Binding → Service → Repository. No business logic leaks into bindings. |
| IV. Integration Testing Standards | ✅ PASS | The spec mandates comprehensive tests including containerized DB tests (testcontainers-go), Mock LLM mode, Mock DB driver, E2E lifecycle tests, and security injection tests. All existing tests are preserved. |
| V. Security & Defense | ✅ PASS | Read-only boundary enforced by `internal/auditor`. Every AI-generated SQL passes through a local rule-based scan. Audit logging is implemented. Users are warned when elevated privileges are detected. |
| VI. Technical Evolution | ✅ PASS (Original) | This feature branch uses Go/Wails v3 per the original Principle VI. Amendment 1 (Electron/Node.js) applies only to branch `002-nextgen-text2sql-v2`. The refactor retains the Go core and Wails shell. |

**Gate Result (Pre-Design)**: ✅ ALL CHECKS PASS. Proceed to Phase 0.

**Gate Result (Post-Design)**: ✅ ALL CHECKS PASS. No violations introduced during design. Architecture decisions preserve all constitution principles.

## Project Structure

### Documentation (this feature)

```text
specs/003-wails-desktop-refactor/
├── plan.md              # This file (/speckit.plan command output)
├── research.md          # Phase 0 output (/speckit.plan command)
├── data-model.md        # Phase 1 output (/speckit.plan command)
├── quickstart.md        # Phase 1 output (/speckit.plan command)
├── contracts/           # Phase 1 output (/speckit.plan command)
└── tasks.md             # Phase 2 output (/speckit.tasks command - NOT created by /speckit.plan)
```

### Source Code (repository root)

```text
.
├── main.go                    # Desktop app entry point (Wails v3 initialization)
├── build/
│   └── config.yml             # Wails3 desktop configuration
├── Taskfile.yml               # Wails3 task runner (build, dev, test)
├── go.mod                     # Go module definition
├── go.sum                     # Go dependency checksums
├── internal/
│   ├── app/                   # Wails bindings (Go ↔ UI bridge)
│   │   ├── app.go             # App struct and initialization
│   │   ├── connection.go      # DB connection bindings
│   │   ├── dashboard.go       # Dashboard CRUD bindings
│   │   ├── events.go          # Event emitter bindings
│   │   ├── export.go          # Export bindings
│   │   ├── knowledge.go       # Knowledge base bindings
│   │   ├── query.go           # Query execution bindings
│   │   └── system.go          # System/info bindings
│   ├── service/               # Business logic
│   │   ├── ai/                # SQL generation, MCP adapter
│   │   │   ├── generator.go
│   │   │   ├── mcp.go
│   │   │   ├── prompt.go
│   │   │   ├── mock_llm.go
│   │   │   └── ai_test.go
│   │   ├── db/                # Connectors, executor, harvester
│   │   │   ├── connector.go
│   │   │   ├── executor.go
│   │   │   ├── harvester.go
│   │   │   ├── privilege.go
│   │   │   ├── chart_transformer.go
│   │   │   ├── mysql.go
│   │   │   ├── postgres.go
│   │   │   ├── sqlserver.go
│   │   │   ├── sqlite.go
│   │   │   ├── mock_driver.go
│   │   │   ├── db_test.go
│   │   │   └── chart_transformer_test.go
│   │   ├── kb/                # Knowledge base, PII detection
│   │   │   ├── alias.go
│   │   │   ├── chunker.go
│   │   │   ├── formula.go
│   │   │   ├── index.go
│   │   │   ├── pii.go
│   │   │   ├── pii_patterns.go
│   │   │   └── kb_test.go
│   │   ├── dashboard/         # Dashboard service
│   │   │   └── service.go
│   │   └── export/            # PDF/image export
│   │       ├── image.go
│   │       └── pdf.go
│   ├── repository/            # JSON file-based persistence
│   │   ├── db.go              # Repository initialization
│   │   ├── connection.go      # Connection profile storage
│   │   ├── query.go           # Query history storage
│   │   ├── dashboard.go       # Dashboard storage
│   │   ├── widget.go          # Widget storage
│   │   ├── config.go          # App config storage
│   │   ├── audit.go           # Audit log storage
│   │   ├── alias.go           # Alias storage
│   │   ├── document.go        # Knowledge document storage
│   │   ├── chunk.go           # Document chunk storage
│   │   ├── metric.go          # Metric definition storage
│   │   ├── keyring.go         # Secure credential storage
│   │   ├── schema.go          # Schema metadata storage
│   │   ├── cleanup.go         # Cleanup utilities
│   │   └── repository_test.go
│   ├── auditor/               # SQL safety auditing
│   │   ├── auditor.go
│   │   └── auditor_test.go
│   └── model/                 # DTOs and entities
│       ├── dto.go
│       ├── entity.go
│       └── error.go
├── frontend/
│   ├── index.html             # Desktop shell
│   ├── package.json           # Frontend dependencies
│   ├── vite.config.ts         # Vite build configuration
│   ├── tsconfig.json          # TypeScript configuration
│   ├── tailwind.config.js     # Tailwind CSS configuration
│   ├── src/
│   │   ├── main.tsx           # React entry point
│   │   ├── App.tsx            # Desktop layout and routing
│   │   ├── index.css          # Global styles
│   │   ├── components/        # Reusable UI components
│   │   │   ├── TitleBar.tsx   # Native window title bar
│   │   │   └── [other shared components]
│   │   ├── pages/             # Screen-level components
│   │   │   ├── ChatPage.tsx
│   │   │   ├── DashboardPage.tsx
│   │   │   └── SettingsPage.tsx
│   │   ├── stores/            # Zustand state management
│   │   │   ├── appStore.ts
│   │   │   ├── queryStore.ts
│   │   │   └── dashboardStore.ts
│   │   ├── hooks/             # Custom React hooks
│   │   └── lib/               # Utility functions
│   └── tests/                 # Frontend test suites
├── scripts/
│   ├── start.sh               # Desktop launcher
│   └── test.sh                # Test runner
└── tests/                     # Go test suites
    ├── contract/              # Contract tests (Go + TS)
    ├── integration/           # Integration tests
    ├── e2e/                   # End-to-end tests
    └── security/              # Security injection tests
```

**Structure Decision**: The project follows a single desktop application structure with clear backend/frontend separation. The backend uses Go with Wails v3 bindings, organized into domain services. The frontend uses React + TypeScript with Zustand for state management. All tests are colocated under `tests/` at the repository root. This structure aligns with the spec requirements and the existing Constitution Principle III (Dual-Core Isolation).

## Complexity Tracking

> No constitution violations detected. Complexity tracking not required.
