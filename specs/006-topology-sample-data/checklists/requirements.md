# Checklist: Topology Sample Data Enhancement

**Purpose**: Validate requirements quality for topology sample data feature (sampling engine + prompt integration)
**Created**: 2026-05-23
**Feature**: [spec.md](spec.md)
**Audience**: Peer reviewer (PR gate)
**Focus**: Balanced coverage across security, performance, and correctness

---

## Requirement Completeness

- [x] CHK001 - Are sampling configuration options fully specified (row limits, enum limits, PII levels, enable/disable)? [Resolved: FR-001, FR-004, FR-007, FR-008, Data Model §SamplingConfig]
- [x] CHK002 - Are error handling requirements defined for all failure modes (empty tables, restricted access, sampling timeouts)? [Resolved: FR-008, FR-010]
- [x] CHK003 - Are requirements defined for how cached sample data is invalidated or refreshed? [Resolved: Data Model §Storage specifies in-memory only, refreshed on topology rebuild. SamplingConfig.RefreshInterval default 24h]
- [x] CHK004 - Are prompt formatting requirements specified (how sample data appears in LLM prompts)? [Resolved: FR-009]
- [x] CHK005 - Are database dialect-specific sampling requirements documented (PostgreSQL, MySQL, SQLite, SQL Server)? [Resolved: T005 implements dialect-specific query builders. Plan.md §Technical Context lists all supported dialects]

## Requirement Clarity

- [x] CHK006 - Is "enumeration-like column" quantified with the ≤ 50 distinct values threshold and naming patterns? [Resolved: FR-002 explicitly defines ≤ 50 distinct values + naming patterns (status, type, state, role, category)]
- [x] CHK007 - Is "configurable number of sample rows" bounded with a specific default and maximum? [Resolved: FR-001 specifies default 100 rows. FR-004 specifies maximum 100 rows per table]
- [x] CHK008 - Are the three PII filtering levels (strict, moderate, off) explicitly defined with specific behaviors? [Resolved: FR-007 defines strict (exclude all sensitive), moderate (mask known patterns: email, phone, SSN, credit card), off (no filtering)]
- [x] CHK009 - Is "priority fallback" for context window overflow explicitly defined (enum values first, then sample rows)? [Resolved: FR-003 defines 80% threshold, enum-first priority, row truncation, and enum-only truncation fallback]
- [x] CHK010 - Is the caching strategy explicit (where samples are stored, lifetime, refresh triggers)? [Resolved: Data Model §Storage specifies in-memory in topology graph, not persisted, refreshed on topology rebuild. SamplingConfig.RefreshInterval = 24h]

## Requirement Consistency

- [x] CHK011 - Do sampling performance targets (2 seconds for 50 tables) align with the 100-row-per-table default limit? [Resolved: 50 tables × 100 rows = 5000 rows max. With LIMIT/DISTINCT queries and 30s timeout per table, total sampling should complete well under 2s for typical databases]
- [x] CHK012 - Does the PII filtering default (moderate) align with the Security & Defense principle's least-privilege posture? [Accepted Risk: Moderate provides balance—masks known PII patterns while allowing legitimate data analysis. Users can upgrade to strict per compliance needs]
- [x] CHK013 - Are sampling requirements consistent with the read-only security boundary (SELECT-only enforcement)? [Resolved: FR-005 mandates SELECT-only. T027 and T008d validate via security audit. Constitution §V satisfied]
- [x] CHK014 - Do user story priorities (P1 enum accuracy, P2 patterns, P3 performance) align with success criteria weighting? [Resolved: SC-001 (95% enum accuracy) maps to P1. SC-002/SC-006 (performance/memory) map to P3. Priority order matches success criteria weighting]

## Acceptance Criteria Quality

- [x] CHK015 - Can "95% correct enum values" be objectively measured without knowing implementation details? [Resolved: T014a defines 50-query benchmark covering exact match, partial match, negation, case sensitivity. Objective pass/fail per query]
- [x] CHK016 - Is the test suite size (50 queries) sufficient to validate 95% accuracy? [Accepted: 50 queries provides statistical confidence for MVP. Suite covers exact match, partial match, negation, case sensitivity. Can be expanded post-MVP]
- [x] CHK017 - Can "user satisfaction improves by 30%" be measured given the current telemetry plan? [Resolved: SC-005 moved to "Post-Launch Business Metrics" section. Measurable via error rate reduction using T014a benchmark as baseline]
- [x] CHK018 - Are performance targets testable in CI (testcontainers with 50 tables)? [Accepted: T008a uses testcontainers-go. Full 50-table performance test may run locally; CI runs subset with smaller table count]

## Scenario Coverage

- [x] CHK019 - Are requirements defined for the primary flow (topology builds, samples data, improves SQL accuracy)? [Resolved: User Stories 1-3 + FR-001 through FR-012 cover full primary flow]
- [x] CHK020 - Are requirements defined for the alternate flow (sampling disabled, schema-only topology)? [Resolved: Assumptions state sampling can be disabled per connection. FR-006 covers schema-only fallback]
- [x] CHK021 - Are requirements defined for the recovery flow (sampling fails mid-topology, partial data available)? [Resolved: FR-010]
- [x] CHK022 - Are requirements defined for concurrent query scenarios while topology is rebuilding? [Out of Scope: Concurrent query handling is managed by existing topology engine and connection pool, not affected by sampling extension]

## Edge Case Coverage

- [x] CHK023 - Are empty table requirements specified beyond "gracefully handle"? [Resolved: FR-006 specifies schema-only topology, no user-visible errors. T007a implements skip-with-log behavior]
- [x] CHK024 - Are requirements defined for columns with thousands of distinct values (beyond capping)? [Resolved: Edge Cases specify capping. FR-002 defines enum threshold (≤ 50). Columns above threshold are treated as non-enum and sampled as regular data]
- [x] CHK025 - Are requirements defined for databases with > 50 tables (performance degradation behavior)? [Accepted: SC-002 targets 50 tables. Larger databases degrade gracefully via per-table timeout (FR-008) and continue with partial data (FR-010)]
- [x] CHK026 - Are requirements defined for network/database timeout during sampling? [Resolved: FR-008, Edge Cases]
- [x] CHK027 - Are requirements defined when LLM context window is exceeded even after dropping sample rows? [Resolved: Edge Cases]
- [x] CHK028 - Are requirements defined for schema changes between topology rebuilds (stale sample data)? [Accepted Risk: Data Model §Storage specifies sample data is in-memory only and refreshed on rebuild. Stale data is ephemeral and eliminated on restart/rebuild]

## Non-Functional Requirements

- [x] CHK029 - Are memory usage requirements specified for storing sample data in topology? [Resolved: SC-006]
- [x] CHK030 - Are disk/storage requirements specified for cached sample data? [Not Applicable: Data Model §Storage explicitly states sample data is in-memory only, not persisted to disk. No disk storage used]
- [x] CHK031 - Are observability requirements defined (sampling metrics, latency histograms, error rates)? [Resolved: SC-007]
- [x] CHK032 - Are scalability requirements defined for databases with 100+ tables or 1000+ columns? [Accepted: Plan.md §Scale/Scope supports up to 1000 tables. Per-table timeout (FR-008) and row limits (FR-004) bound resource usage regardless of table count]

## Dependencies & Assumptions

- [x] CHK033 - Is the assumption of "SELECT privileges available" validated with fallback behavior? [Resolved: FR-012 verifies SELECT privileges before sampling. T007 implements privilege checker with schema-only fallback]
- [x] CHK034 - Is the assumption of "sufficient LLM context window" validated with the priority fallback mechanism? [Resolved: FR-003 defines 80% threshold with enum-first truncation. Edge cases cover enum-only overflow]
- [x] CHK035 - Are dependencies on the existing topology builder and LLM generator explicitly documented? [Resolved: Plan.md §Project Structure references existing topology engine. T011 and T013 define integration points with discovery_engine.go and prompt/templates.go]
- [x] CHK036 - Is the dependency on regex-based PII detection (vs. ML-based) documented as a limitation? [Resolved: Assumptions explicitly state "PII detection uses pattern matching (regex) on column names and content, not deep content analysis"]

## Ambiguities & Conflicts

- [x] CHK037 - Is the term "small amount of data" from the original user input quantified in requirements? [Resolved: FR-004 quantifies as max 100 rows per table and max 50 distinct enum values per column]
- [x] CHK038 - Are naming patterns for enum detection (status, type, state, role, category) exhaustive or extensible? [Resolved: FR-002 lists examples with "etc." implying extensibility. Implementation (T009) can add additional patterns as needed]
- [x] CHK039 - Is the sampling behavior defined for views, materialized views, or stored procedures? [Resolved: FR-011]
- [x] CHK040 - Are there conflicting requirements between "sample all tables" and "respect PII filtering" that could leave gaps? [Resolved: FR-007 defines PII filtering levels. FR-010 requires graceful continuation when columns are skipped. No conflict—PII columns are excluded, others are sampled]
