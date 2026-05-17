# Research: Wails Desktop Application Refactor

**Feature**: Wails Desktop Application Refactor  
**Date**: 2026-05-17  
**Spec**: [spec.md](spec.md)

## Decisions

### Decision 1: Retain Wails v3 (Not Electron)

**Decision**: Continue using Wails v3 with Go 1.26 backend for this refactor.

**Rationale**:
- The existing codebase is already built on Wails v3 (`main.go` uses `wailsapp/wails/v3`).
- This feature is a structural refactor, not a runtime migration.
- The Constitution Amendment 1 (Electron/Node.js) applies exclusively to branch `002-nextgen-text2sql-v2`.
- Switching to Electron would contradict the spec requirement to "preserve existing functionality" and would invalidate the existing test suite.

**Alternatives considered**:
- Electron/Node.js (Amendment 1): Rejected because it is scoped to the v2.0 feature branch only and would require a complete rewrite rather than a refactor.
- Tauri/Rust: Rejected because the existing codebase and developer expertise are in Go.

### Decision 2: Preserve Existing Test Frameworks

**Decision**: Retain Go test + testify, Vitest, and Playwright as the testing stack.

**Rationale**:
- The spec explicitly requires all existing tests to remain intact and pass without modification.
- Changing test frameworks would force rewriting tests, violating FR-002.
- The existing frameworks already support the required test types: unit, integration, contract, E2E, and security.

**Alternatives considered**:
- Ginkgo/Gomega for Go BDD: Rejected because it would require rewriting existing tests.
- Jest instead of Vitest: Rejected because the frontend already uses Vite; Vitest is the native choice.

### Decision 3: Continue JSON File-Based Persistence

**Decision**: Retain JSON file-based storage for configuration, user data, and application state.

**Rationale**:
- The spec requires "file-based storage for configuration, user data, and application state" (FR-013).
- The existing `internal/repository` layer already implements JSON persistence.
- Backward data compatibility is explicitly not required (clarification Q4), so no migration to a different format is needed.

**Alternatives considered**:
- SQLite for all persistence: Rejected because the spec specifies file-based storage and SQLite is already used only for local cache/audit logs.
- Embedded database (BoltDB/bbolt): Rejected because JSON files are simpler for the current use case and require no schema migration.

### Decision 4: No External Build Tool Changes

**Decision**: Retain Taskfile.yml as the task runner and continue using standard Go and npm tooling.

**Rationale**:
- The spec mentions Taskfile.yml as part of the target project structure.
- Changing build tools is unnecessary for a structural refactor and introduces risk.
- The existing build pipeline (Go modules + Vite) is sufficient.

### Decision 5: Zustand for Frontend State Management

**Decision**: Continue using Zustand for React state management.

**Rationale**:
- The existing frontend already uses Zustand (evident from `frontend/src/stores/`).
- The spec requires a "predictable store pattern" (FR-015); Zustand provides this with minimal boilerplate.
- No state management framework change is needed for a structural refactor.

## Open Questions (Resolved)

None. All ambiguities were resolved during the `/speckit.clarify` phase:
- Dead code scope: unreferenced functions and unused dependencies only.
- Coverage target: 80% minimum.
- Performance: no regression limit.
- Data compatibility: not required.
- Feature preservation: all current features retained.
