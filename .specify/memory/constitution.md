<!--
  Sync Impact Report
  ==================
  Version Change: Initial creation (template) → 1.0.0
  Modified Principles: All new — no prior principles existed
    - Principle 1: Data Sovereignty (new)
    - Principle 2: Business-Centric Design (new)
    - Principle 3: Dual-Core Isolation (new)
    - Principle 4: Integration Testing Standards (new)
    - Principle 5: Security & Defense (new)
    - Principle 6: Technical Evolution (new)
  Added Sections:
    - Core Principles (all 6)
    - Deployment & Distribution Standards
    - Development Workflow & Quality Gates
    - Governance
  Removed Sections: None
  Templates Requiring Updates:
    - .specify/templates/plan-template.md — ✅ Verified; Constitution Check gate is generic
    - .specify/templates/spec-template.md — ✅ Verified; no outdated principle references
    - .specify/templates/tasks-template.md — ✅ Verified; task categorization is generic
    - .specify/templates/commands/*.md — ✅ Verified; directory is empty
  Follow-up TODOs:
    - TODO(RATIFICATION_DATE): Original adoption date unknown; set when project is formally ratified
-->

# DataAgent-Desktop Constitution

## Core Principles

### I. Data Sovereignty

Raw business data MUST never leave the customer's internal network. The following rules are
non-negotiable:

- **Physical Isolation**: Row-level business data is strictly prohibited from leaving the local
  network. Uploading raw data to any cloud service is forbidden.
- **De-identified Transmission**: Only de-identified schema information (table names, semantic
  field labels) may be transmitted to the Cloud LLM for SQL generation.
- **Local Execution**: All physical SQL execution MUST be performed within the local Agent
  process. No remote execution of queries against local databases is permitted.

**Rationale**: Data sovereignty is the foundational trust contract with customers. Any breach of
physical isolation destroys the product's core value proposition.

### II. Business-Centric Design

The system MUST translate technical complexity into intuitive business experiences:

- **Abstractions over Technicals**: The UI MUST hide raw SQL stack traces and database errors.
  All user feedback MUST be translated into business-friendly language.
- **Semantic Bridge**: The system MUST maintain a "Business Knowledge Base" that maps cryptic
  database fields to intuitive business terminology.
- **Zero-Config UX**: The application is designed for non-technical personnel and MUST be
  distributed as a one-click installer (.exe/.dmg) with no manual environment setup required.

**Rationale**: The target user is a business analyst, not a database administrator. Every technical
leak into the UI is a product defect.

### III. Dual-Core Isolation

To ensure long-term maintainability of the Wails project, the codebase MUST enforce strict
separation between binding and logic layers:

- **Logic-Binding Separation**:
  - `internal/app`: Dedicated to Wails Binding methods, serving as the bridge between Frontend
    and Backend.
  - `internal/service`: Pure Go business logic layer (DB operations, AI protocol handling,
    report aggregation).
  - Complex SQL or business logic is strictly prohibited within the Binding layer.
- **Unidirectional Dependency Flow**: Dependencies MUST flow in one direction only:
  Frontend → App Binding → Service → Repository (SQLite/External DB). Circular dependencies
  are strictly prohibited.
- **Error Handling**: The Go backend MUST catch all panics and encapsulate them into a
  structured JSON format: `{code: int, message: string, detail: string}`.
- **State Management Responsibility**:
  - Frontend: Manages UI state (layout positions, component collapses, input field values).
  - Backend: Manages persistent state (encrypted DB connection strings, metric definition
    formulas).

**Rationale**: Wails couples a web frontend to a Go backend. Without architectural isolation,
frontend concerns leak into business logic and testing becomes impossible.

### IV. Integration Testing Standards

Because the Agent depends on physical local environments, the following testing criteria are
mandatory:

- **Containerized Integration**: Tests MUST utilize testcontainers-go to spin up temporary
  MySQL/PostgreSQL instances to verify SQL dialect compatibility.
- **Mock vs. Real Toggle**:
  - AI Interface: Provide a Mock LLM mode to test Agent parsing and execution logic with fixed
    responses, avoiding unnecessary cloud Token costs during development.
  - Database: Provide a Mock DB driver to test UI rendering performance under large data
    result sets.
- **E2E Window Testing**: Test suites MUST cover the full lifecycle:
  "Connect DB → Ask Question → Generate Chart → Drag Layout → Restart App." They MUST also
  verify the correctness of report loading from the local SQLite cache during offline states.
- **Security Injection Testing**: Automated test cases MUST attempt to inject DROP, TRUNCATE,
  and other dangerous commands to ensure the local SQL Auditor intercepts them with 100%
  reliability.

**Rationale**: Local-only execution means CI cannot rely on pre-provisioned databases. Mock
modes and containerized tests are the only way to achieve reproducible, fast feedback loops.

### V. Security & Defense

The system MUST default to the most restrictive security posture:

- **Read-Only Boundary**: By default, only SELECT operations are permitted. Any commands for
  write operations (UPDATE/DELETE/DROP) MUST be blocked by the local SQL Auditor.
- **Audit Logging**: Every AI-generated SQL query MUST pass through a local rule-based scan
  before execution and be recorded in an audit log.
- **Least Privilege**: Users are encouraged to connect using restricted read-only database
  credentials. The application MUST warn when elevated privileges are detected.

**Rationale**: An AI generating SQL is a high-risk surface. Defense in depth (auditor + audit
log + least privilege) is the only acceptable control model.

### VI. Technical Evolution

Technology choices MUST balance immediate capability with future ecosystem compatibility:

- **Go as the Core**: Core logic, database drivers, and security auditing are implemented in
  Golang.
- **Web as the Interface**: The UI is built using Wails + React/Vite for a SaaS-grade user
  experience.
- **Standardized Protocol**: The system MUST adhere to the MCP (Model Context Protocol) to
  ensure future compatibility with the broader AI ecosystem.

**Rationale**: Go provides static binaries suitable for desktop distribution. Wails+Vite gives
web UX without Electron bloat. MCP future-proofs against AI vendor lock-in.

## Deployment & Distribution Standards

- The application MUST ship as native installers (.exe for Windows, .dmg for macOS) with
  embedded runtime dependencies.
- No external runtime (Node, Python, JVM) installation may be required by the end user.
- Auto-update mechanisms MUST support offline-first scenarios and defer updates until the
  next application restart.

## Development Workflow & Quality Gates

- All pull requests MUST pass the Constitution Check defined in the implementation plan
  template before merge.
- New features MUST include corresponding integration tests using testcontainers-go before
  being marked complete.
- Mock LLM and Mock DB modes MUST be maintained alongside production drivers; regressions in
  either mode are release blockers.
- Security injection test suites MUST be executed on every CI run and MUST maintain 100%
  pass rate.
- Code review MUST verify that no business logic has leaked into `internal/app` binding
  methods.

## Governance

This constitution supersedes all other development practices and style guides within the
DataAgent-Desktop project.

### Amendment Procedure

1. Any proposed amendment MUST be documented in a dedicated discussion or RFC.
2. The amendment MUST include a migration plan for existing code that violates the new rule.
3. Amendments affecting Principles I–V require explicit approval. Amendments to Principle VI
   or procedural sections require team consensus.
4. Once approved, the constitution version MUST be bumped and the Sync Impact Report updated.

### Versioning Policy

Versions follow semantic versioning applied to governance:

- **MAJOR**: Backward-incompatible governance changes, principle removals, or redefinitions.
- **MINOR**: New principle/section added, or materially expanded guidance.
- **PATCH**: Clarifications, wording improvements, typo fixes, or non-semantic refinements.

### Compliance Review

- All PRs and code reviews MUST verify compliance with the current constitution version.
- Complexity that violates Dual-Core Isolation or Business-Centric principles MUST be
  justified in the Complexity Tracking table of the implementation plan.
- The constitution MUST be reviewed quarterly for relevance and accuracy.

## Amendment 1: Electron Architecture (v2.0.0)

**Approved**: 2026-05-17  
**Principle Affected**: VI. Technical Evolution  
**Scope**: v2.0.0 feature branch only; v1.x remains Go/Wails

### Change

Replace Principle VI technology mandates for v2.0.0:

- **Node.js as the Core**: Core logic, database drivers, security auditing, and MCP lifecycle management are implemented in TypeScript running in the Electron main process.
- **Electron as the Runtime**: The application ships as an Electron desktop app (main process + Chromium renderer) to enable native OS integration (safeStorage, window chrome) and native MCP SDK support.
- **Web as the Interface**: The UI is built using React 18 + Vite for a SaaS-grade user experience.
- **Standardized Protocol**: The system MUST adhere to the MCP (Model Context Protocol).

### Dual-Core Isolation Mapping (Electron Equivalent)

The architectural separation required by Principle III is preserved in v2.0.0 as follows:

- `src/main/ipc/handlers/`: Thin IPC handler layer (equivalent to `internal/app` bindings).
- `src/main/services/` or `src/main/db/`, `src/main/llm/`, `src/main/mcp/`: Pure business logic layers (equivalent to `internal/service`).
- `src/renderer/`: UI state and presentation (equivalent to frontend).
- **Rule**: No SQL execution, no LLM API calls, and no direct database access in `src/main/ipc/handlers/`. Handlers MUST delegate to service modules.

### Migration Plan

- v1.x Go/Wails codebase remains on `main` branch.
- v2.0.0 Electron codebase lives on feature branch `002-nextgen-text2sql-v2`.
- Post-release, `main` will be rebased to v2.0.0. v1.x archived to `release/v1.x`.

---

**Version**: 1.1.0 | **Ratified**: 2026-05-17 | **Last Amended**: 2026-05-17
