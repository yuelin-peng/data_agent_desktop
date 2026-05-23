<!--
  Sync Impact Report
  ==================
  Version Change: 2.0.0 → 2.1.0
  Modified Principles: None
  Added Sections:
    - Principle VII: Combinatorial Priority Extension (new)
  Removed Sections: None
  Templates Requiring Updates:
    - .specify/templates/plan-template.md — ✅ Verified; already supports independent story decomposition
    - .specify/templates/spec-template.md — ✅ Verified; already has P1/P2/P3 priority system and independent testable stories
    - .specify/templates/tasks-template.md — ✅ Verified; already organizes tasks by user story for parallel execution
    - .specify/templates/commands/*.md — ✅ Verified; directory does not exist
    - specs/005-text2sql-chat-skill/plan.md — ⚠️ NEEDS UPDATE: Change Electron references to Wails (pre-existing)
    - AGENTS.md — ⚠️ NEEDS UPDATE: Remove Electron references, restore Wails (pre-existing)
  Follow-up TODOs:
    - TODO(MIGRATION): Existing Electron codebase on branch 005-text2sql-chat-skill MUST be migrated to Wails architecture.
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

### VII. Combinatorial Priority Extension

Features, user stories, AND technical implementation design decisions MUST be decomposed into
independently evaluable units that can be assessed in combination:

- **Independent Story Decomposition**: Every feature MUST be broken into user stories that are
  independently implementable, testable, and deployable. No story should depend on another
  story for its core value delivery.
- **Combinatorial Evaluation**: When prioritizing, the team MUST evaluate combinations of
  stories (not just individual priorities) to maximize value delivery. A lower-priority story
  that unlocks multiple higher-priority stories may warrant earlier implementation.
- **Technical Design Combinatorics**: When making technical implementation design decisions,
  the team MUST evaluate combinations of design choices (libraries, patterns, architectures)
  rather than evaluating each in isolation. The selected combination MUST maximize alignment
  with the other constitution principles (Data Sovereignty, Dual-Core Isolation, Security).
- **Parallel Execution Pathways**: The architecture MUST support parallel implementation of
  independent stories. Dependencies between stories MUST be explicit and minimized.
- **MVP Subset Validation**: For any proposed feature set, the team MUST be able to identify
  the minimal viable subset that delivers end-to-end value. This subset becomes the P1
  priority.

**Rationale**: Linear prioritization (P1 → P2 → P3) and isolated technical decisions often miss
synergies between features and design choices. A combinatorial approach ensures we optimize
for value delivery speed and architectural coherence, not just individual feature importance
or single-dimension technical merits.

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
3. Amendments affecting Principles I–V require explicit approval. Amendments to Principle VI–VII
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

---

**Version**: 2.1.0 | **Ratified**: 2026-05-17 | **Last Amended**: 2026-05-23
