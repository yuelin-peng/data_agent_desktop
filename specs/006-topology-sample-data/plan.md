# Implementation Plan: Topology Sample Data Enhancement

**Branch**: `006-topology-sample-data` | **Date**: 2026-05-23 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `/specs/006-topology-sample-data/spec.md`

## Summary

Enhance the Text2SQL topology builder to retrieve sample data from database tables during schema discovery. The system will collect enum values (≤ 50 distinct values) and sample rows (≤ 100 per table) to ground LLM-generated SQL in actual database content, eliminating enum value hallucinations and improving date/format handling. Sampling is enabled by default with configurable PII filtering, timeout handling, and prompt integration.

## Technical Context

**Language/Version**: Go 1.26 (backend), TypeScript 5.3 (frontend)
**Primary Dependencies**: Wails v3, langchaingo Ollama adapter, database/sql drivers (mysql, pq, sqlserver, sqlite)
**Storage**: SQLite (Wails storage), external PostgreSQL/MySQL/SQLite/SQL Server (sampling targets)
**Testing**: Go testing + testcontainers-go for database integration tests
**Target Platform**: Desktop (Windows 10+, macOS Ventura+)
**Project Type**: Desktop application (Wails + Go + React)
**Performance Goals**: < 2 seconds sampling overhead for 50-table databases; < 10 MB memory per 50 tables
**Constraints**: Read-only sampling (SELECT only); no external vector DB; offline LLM via Ollama; max 3 concurrent pipelines
**Scale/Scope**: Single-user desktop; supports up to 1000 tables; sampling limited to base tables (no views/procedures)

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

### Principle I: Data Sovereignty ✅
- Sampling uses SELECT-only queries against local databases
- No raw data leaves the machine; sample data is fed to local Ollama LLM only
- PII filtering (strict/moderate/off) gives users control over data exposure

### Principle II: Business-Centric Design ✅
- Enum accuracy directly improves user query success rate (business value)
- Minimal UI changes in connection settings (sampling toggle, PII level, config controls) — sampling behavior remains transparent during normal use
- Error handling ensures graceful degradation without exposing technical errors

### Principle III: Dual-Core Isolation ✅
- Sampling logic belongs in `internal/service/text2sql/` (business logic layer)
- Wails binding layer (`internal/app/`) only delegates; no sampling logic in bindings
- Topology graph remains in service layer; frontend only consumes results

### Principle IV: Integration Testing Standards ✅
- testcontainers-go validates sampling across PostgreSQL/MySQL/SQLite/SQL Server
- Mock DB driver tests sampling without real databases
- Security injection tests verify SELECT-only compliance

### Principle V: Security & Defense ✅
- Sampling queries pass through existing SQL Auditor (read-only enforcement)
- PII filtering configurable per connection
- Timeout prevents runaway queries

### Principle VI: Technical Evolution ✅
- Builds on existing topology engine; no new dependencies
- Aligns with MCP protocol compatibility (structured schema + sample context)

### Principle VII: Combinatorial Priority Extension ✅
- Feature decomposed into independent stories (enum accuracy, patterns, performance)
- MVP = User Story 1 (enum accuracy) delivers standalone value
- Parallel implementation possible across sampling engine and prompt formatter

## Project Structure

### Documentation (this feature)

```text
specs/006-topology-sample-data/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/           # Phase 1 output
└── tasks.md             # Phase 2 output
```

### Source Code (repository root)

```text
internal/service/text2sql/
├── discovery_engine.go         # Extend BuildTopology with sampling phase
├── sampler.go                  # NEW: Table sampling logic (enum + row sampling)
├── pii_filter.go               # NEW: PII detection and masking
├── prompt_formatter.go         # NEW: Format sample data for LLM prompts
└── sampling_config.go          # NEW: Sampling configuration per connection

internal/service/text2sql/internal/topology/
├── graph.go                    # Extend TableNode with sample fields
└── queries.go                  # Add dialect-specific sampling queries

internal/app/text2sql.go        # Expose sampling config in connection settings

frontend/src/components/
└── connection/                 # Add sampling toggle + PII level dropdown

tests/integration/
└── sampler_integration_test.go # testcontainers-go validation
```

**Structure Decision**: The Text2SQL service layer (`internal/service/text2sql/`) already contains the topology builder. Sampling extends this layer with 4 new files. The topology graph struct gains sample fields. Frontend gets minimal UI for sampling configuration. Integration tests use the existing testcontainers setup.

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| 4 new Go files in service layer | Sampling is a distinct concern from discovery, PII filtering, and prompt formatting | Monolithic discovery_engine.go would violate Single Responsibility and make testing impossible |
| Configurable PII filtering | Different users have different compliance needs (healthcare vs. internal analytics) | Hardcoded strict filtering would block legitimate use cases; hardcoded off would violate security principles |
| Dialect-specific sampling queries | Each database has different syntax for LIMIT, DISTINCT, and metadata queries | Generic queries fail on SQL Server (`TOP` vs `LIMIT`) and SQLite metadata schema |
