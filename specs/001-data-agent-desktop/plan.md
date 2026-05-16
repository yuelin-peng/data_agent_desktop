# Implementation Plan: DataAgent-Desktop

**Branch**: `001-data-agent-desktop` | **Date**: 2026-05-16 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `/specs/001-data-agent-desktop/spec.md`

## Summary

DataAgent-Desktop is a cross-platform desktop application that enables non-technical
business users to query local/private databases using natural language and visualize
results in interactive dashboards. The implementation follows a four-week critical path:
(1) database connectivity and metadata harvesting, (2) AI-powered text-to-SQL pipeline
with safety auditing, (3) data rendering and dashboard layout engine, and (4) business
knowledge base, export functionality, and integration testing.

## Technical Context

**Language/Version**: Go 1.23+, TypeScript/React 19 (Wails v3)  
**Primary Dependencies**: Wails v3, sqlx, modernc.org/sqlite, go-keyring,
  testcontainers-go, Apache ECharts, react-grid-layout, Zustand, Shadcn UI  
**Storage**: SQLite (local config/cache/history), external databases (MySQL 8.0+,
  PostgreSQL 12+, SQL Server, SQLite)  
**Testing**: Go test + testcontainers-go for DB integration, React Testing Library for
  frontend components  
**Target Platform**: Windows 10+, macOS 12+ (amd64, arm64)  
**Project Type**: desktop-app  
**Performance Goals**: Natural language query response < 30 seconds, UI fluid at 60fps,
  idle RAM < 500MB, peak RAM < 1.5GB  
**Constraints**: Final package < 80MB, no CGO for SQLite (cross-compilation),
  offline mode for saved reports, read-only SQL enforcement  
**Scale/Scope**: Single-user desktop application, local database connections,
  single active LLM inference at a time

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Gate | Status | Notes |
|-----------|------|--------|-------|
| I. Data Sovereignty | Raw data never leaves local network | ✅ PASS | Schema-only transmission to LLM; execution local |
| II. Business-Centric Design | Hide technical details, zero-config | ✅ PASS | Wails+React desktop app; one-click installer target |
| III. Dual-Core Isolation | Binding/Logic separation | ✅ PASS | `internal/app` bindings, `internal/service` logic |
| IV. Integration Testing | TestContainers, Mock modes | ✅ PASS | testcontainers-go for MySQL/PostgreSQL; Mock LLM planned |
| V. Security & Defense | Read-only, audit log | ✅ PASS | AST-based auditor; SQLite audit log; keyring encryption |
| VI. Technical Evolution | Go core, Web UI, MCP | ✅ PASS | Go backend, React frontend, MCP protocol for LLM |

**Re-check after Phase 1**: All gates remain passing. No complexity violations identified.

## Project Structure

### Documentation (this feature)

```text
specs/001-data-agent-desktop/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/           # Phase 1 output
└── tasks.md             # Phase 2 output (NOT created by /speckit.plan)
```

### Source Code (repository root)

```text
/
├── frontend/                 # React 19 + Vite + Tailwind + Shadcn UI
│   ├── src/
│   │   ├── components/       # Reusable UI components
│   │   ├── pages/            # Main views (Query, Dashboard, Settings)
│   │   ├── stores/           # Zustand state management
│   │   ├── hooks/            # Custom React hooks
│   │   └── lib/              # Utilities, ECharts config, API clients
│   ├── public/
│   └── tests/
│
├── internal/
│   ├── app/                  # Wails v3 Bindings (Bridge layer ONLY)
│   │   └── app.go            # Exposed methods for frontend
│   ├── service/              # Pure Go business logic
│   │   ├── ai/               # LLM interaction, MCP protocol, prompting
│   │   ├── db/               # SQL execution, connectors, dialect adaptation
│   │   └── kb/               # Knowledge Base, vector search, metric engine
│   ├── repository/           # Local SQLite (config, history, cache)
│   ├── auditor/              # SQL safety, AST parsing, injection detection
│   └── model/                # Shared data structures (DTOs, entities)
│
├── tests/
│   ├── integration/          # testcontainers-go DB tests
│   ├── contract/             # Wails binding contract tests
│   └── security/             # Injection test suite (50+ patterns)
│
├── main.go                   # Entry point
├── build/config.yml          # Wails3 build config
├── Taskfile.yml              # Wails3 task runner
└── go.mod / go.sum
```

**Structure Decision**: Desktop application with Wails v3 (Go backend + React frontend).
The `internal/app` layer contains ONLY Wails binding methods per the Dual-Core Isolation
principle. All business logic lives in `internal/service/`. `internal/repository/` handles
local SQLite persistence. `internal/auditor/` is a standalone security module.

## Complexity Tracking

> No Constitution Check violations identified. Complexity is justified by the project's
> explicit requirements and constrained architecture.

| Component | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| Vector search (kb/) | Required for semantic schema mapping | Keyword matching fails for business synonyms |
| AST-based auditor | Required for 100% injection safety | Regex-only scanning misses obfuscated attacks |
| Mock LLM mode | Required for integration testing | Hitting real LLM in CI is slow and costly |
| Pure Go SQLite | Required for <80MB package + x-compile | CGO SQLite bloats binary and complicates cross-compilation |

## Phase 0: Research & Technology Decisions

See [research.md](research.md) for detailed findings.

Key decisions resolved in Phase 0:
- Wails v3 selected for desktop framework (user requirement)
- modernc.org/sqlite for CGO-free SQLite
- sqlx + database/sql for external DB connectivity
- Custom lightweight vector index over Chroma (package size constraint)
- go-keyring for OS-level credential storage
- pg_query_go (libpg_query bindings) for PostgreSQL AST parsing; custom parsers for MySQL/SQLite
- go-pgparse or equivalent for cross-dialect AST safety scanning

## Phase 1: Design & Contracts

See [data-model.md](data-model.md) and [contracts/](contracts/) for detailed design.

Key design outputs:
- Local SQLite schema for config, query history, dashboards, audit logs
- Wails binding contract defining frontend-backend interface
- Database abstraction layer supporting MySQL, PostgreSQL, SQL Server, SQLite
- MCP protocol adapter for LLM communication
- PII detection pipeline using local pattern matching

## Phase 2: Task Planning

To be completed by `/speckit.tasks` command. The task list will be generated from:
- User stories in spec.md (P1 → P4)
- Entities in data-model.md
- Contracts in contracts/
- Critical path: Week 1 (DB) → Week 2 (AI/SQL) → Week 3 (Dashboard) → Week 4 (BKB/Test)
