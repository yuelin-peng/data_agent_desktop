# Implementation Plan: LLM-Powered Table Relevance Filtering

**Branch**: `008-llm-table-relevance` | **Date**: 2026-05-23 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `/specs/008-llm-table-relevance/spec.md`

## Summary

Add an LLM-powered relevance assessment step to the Text2SQL discovery pipeline. Before SQL generation, the system presents the user's natural language question and available table schemas to the local LLM (Ollama). The LLM returns a list of relevant table names, which replaces or augments the existing keyword-based discovery. The feature includes exact-match caching, graceful fallback to all tables on failure, configurable timeouts, and observability logging. For databases with fewer than 5 tables, the optimization is bypassed entirely.

## Technical Context

**Language/Version**: Go 1.26 (backend), TypeScript 5.3 (frontend)  
**Primary Dependencies**: Wails v3, langchaingo Ollama adapter, database/sql drivers (mysql, pq, sqlserver, sqlite)  
**Storage**: SQLite (Wails storage), in-memory cache for relevance assessments  
**Testing**: Go testing + testcontainers-go for database integration tests; MockLLM for deterministic relevance testing  
**Target Platform**: Desktop (Windows 10+, macOS Ventura+)  
**Project Type**: Desktop application (Wails + Go + React)  
**Performance Goals**: < 2 seconds added latency per query for databases with up to 50 tables; cache hit adds < 10ms  
**Constraints**: Local LLM only (Ollama); read-only schema sharing; max 10s relevance assessment timeout; max 100 tables per assessment batch  
**Scale/Scope**: Single-user desktop; per-query relevance assessment; caching keyed by exact question string  

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

### Principle I: Data Sovereignty ✅
- Only schema metadata (table names, column names, types) is sent to the local Ollama LLM — no row data
- The LLM runs locally; no schema information leaves the machine
- Relevance assessment is read-only and does not execute any SQL against the target database

### Principle II: Business-Centric Design ✅
- Accurate table selection directly improves SQL correctness (business value)
- Users see which tables were selected, building trust
- Fallback to all tables ensures queries never fail due to the optimization

### Principle III: Dual-Core Isolation ✅
- Relevance assessment logic belongs in `internal/service/text2sql/` (business logic layer)
- Wails binding layer (`internal/app/`) only delegates; no assessment logic in bindings
- The `RelevanceAssessor` is a pure Go component with no frontend dependencies

### Principle IV: Integration Testing Standards ✅
- MockLLM mode tests relevance assessment with fixed responses
- testcontainers-go validates end-to-end discovery with real schemas
- Security injection tests verify no unauthorized SQL execution during assessment

### Principle V: Security & Defense ✅
- Relevance assessment does not execute SQL against the target database
- Schema metadata sent to LLM is non-sensitive structural information only
- Fallback mechanism ensures the system degrades safely on LLM failure

### Principle VI: Technical Evolution ✅
- Builds on existing `LLMGeneratorInterface` and `DiscoveryEngine`
- Uses existing langchaingo/Ollama infrastructure
- Aligns with MCP protocol (structured context passing)

### Principle VII: Combinatorial Priority Extension ✅
- Feature decomposed into independent stories (accurate selection, graceful degradation, transparency)
- MVP = User Story 1 (accurate selection) delivers standalone value
- Parallel implementation possible across prompt engineering, cache layer, and UI transparency

## Project Structure

### Documentation (this feature)

```text
specs/008-llm-table-relevance/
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
├── relevance_assessor.go       # NEW: LLM-powered table relevance assessment
├── relevance_cache.go          # NEW: Exact-match cache for relevance results
├── relevance_prompt.go         # NEW: Prompt builder for relevance assessment
├── discovery_engine.go         # EXTEND: Integrate RelevanceAssessor into Discover()
├── config.go                   # EXTEND: Add RelevanceConfig to DiscoveryConfig
└── pipeline.go                 # EXTEND: Emit selected tables to frontend

internal/service/text2sql/internal/prompt/
└── templates.go                # EXTEND: Add relevance assessment prompt template

internal/app/text2sql.go        # EXTEND: Expose relevance config in connection settings

frontend/src/components/
└── query/                      # EXTEND: Show selected tables in query response
```

**Structure Decision**: The Text2SQL service layer gains 3 new files for relevance assessment (`relevance_assessor.go`, `relevance_cache.go`, `relevance_prompt.go`). `DiscoveryEngine` is extended to optionally use the `RelevanceAssessor` instead of keyword-based scoring. The existing `LLMGenerator` is reused. Frontend gets minimal UI changes to display selected tables. The cache is in-memory only (no disk persistence).

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| 3 new Go files for relevance | Relevance assessment, caching, and prompt building are distinct concerns | Monolithic discovery_engine.go would violate SRP and make testing impossible |
| Dual discovery modes (keyword + LLM) | LLM mode is an optimization; keyword mode must remain as fallback | Replacing keyword discovery entirely would make the system dependent on LLM availability |
| In-memory cache only | Simplicity and freshness; no migration complexity | Persistent cache would require SQLite schema changes and cache invalidation logic |
