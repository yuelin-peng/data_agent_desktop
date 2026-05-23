# Research: Topology Sample Data Enhancement

**Feature**: Topology Sample Data Enhancement  
**Date**: 2026-05-23  
**Status**: Complete

---

## Decision 1: Enum Detection Strategy

**Question**: How to efficiently identify enum-like columns without expensive full table scans?

**Decision**: Use a two-pass heuristic:
1. **Naming pattern pass**: Check column name against known enum patterns (status, type, state, role, category, priority, level, mode, flag, kind, genre, tier, grade, stage, phase)
2. **Cardinality pass**: For columns matching naming patterns, run `SELECT COUNT(DISTINCT column) FROM table LIMIT 51`. If result ≤ 50, classify as enum.

**Rationale**: Naming patterns catch obvious enums without any data access. Cardinality verification prevents false positives (e.g., a `status` column with free-text values). The `LIMIT 51` ensures the query stops early if cardinality exceeds threshold.

**Alternatives considered**:
- Full table scan with `COUNT(DISTINCT)` — too slow on large tables
- Database-native enum types — not portable across dialects (PostgreSQL has `ENUM`, MySQL has `ENUM`, SQLite/SQL Server don't)
- Sampling-based estimation — adds complexity without significant benefit for this use case

---

## Decision 2: Cross-Dialect Sampling Queries

**Question**: How to write efficient sampling queries that work across PostgreSQL, MySQL, SQLite, and SQL Server?

**Decision**: Use dialect-specific query templates:

| Dialect | Enum Sampling | Row Sampling |
|---------|--------------|--------------|
| PostgreSQL | `SELECT DISTINCT column FROM table LIMIT 50` | `SELECT * FROM table LIMIT 100` |
| MySQL | `SELECT DISTINCT column FROM table LIMIT 50` | `SELECT * FROM table LIMIT 100` |
| SQLite | `SELECT DISTINCT column FROM table LIMIT 50` | `SELECT * FROM table LIMIT 100` |
| SQL Server | `SELECT DISTINCT TOP 50 column FROM table` | `SELECT TOP 100 * FROM table` |

**Rationale**: `LIMIT`/`TOP`/`FETCH FIRST` are the only portable pagination mechanisms. All four dialects support `DISTINCT` with early termination when combined with row limits. The queries are simple enough to not require query builders.

**Alternatives considered**:
- Common Table Expressions (CTE) with `ROW_NUMBER()` — overkill for simple sampling, dialect-specific syntax varies
- `TABLESAMPLE` (SQL Server/PostgreSQL) — not available in MySQL/SQLite, non-deterministic
- Offset-based sampling — slower and unnecessary for random samples

---

## Decision 3: Prompt Format for Sample Data

**Question**: How should sample data be formatted in LLM prompts for maximum comprehension?

**Decision**: Use a structured XML-like format within the prompt:

```
Table: users
Enum values:
  - status: [active, inactive, pending, suspended]
  - role: [admin, editor, viewer]
Sample rows:
  | id | name | email | status | role | created_at |
  | 1 | Alice | alice@example.com | active | admin | 2024-01-15 |
  | 2 | Bob | bob@example.com | inactive | viewer | 2023-11-20 |
```

**Rationale**: 
- Enum values as bullet lists are compact and scannable
- Markdown tables for sample rows align with common LLM training data formats
- XML-like tags (`Table:`, `Enum values:`, `Sample rows:`) provide clear structure without XML verbosity
- Consistent format across all tables reduces LLM parsing errors

**Alternatives considered**:
- JSON format — too verbose, consumes more tokens
- Plain text paragraphs — hard for LLM to parse structure
- SQL INSERT statements — could confuse the LLM into generating INSERT instead of SELECT
- No formatting (raw values) — loses table structure context

---

## Decision 4: PII Detection Approach

**Question**: How to detect PII without deep content analysis or ML models?

**Decision**: Use a two-layer regex approach:

**Layer 1: Column name patterns** (fast, no data access)
- Email: `*email*`, `*e_mail*`, `*mail*`
- Phone: `*phone*`, `*tel*`, `*mobile*`, `*cell*`
- SSN: `*ssn*`, `*social*`, `*national_id*`
- Credit card: `*credit*`, `*card*`, `*cc_num*`, `*pan*`
- Address: `*address*`, `*street*`, `*zip*`, `*postal*`
- Name: `*first_name*`, `*last_name*`, `*full_name*`, `*person_name*`

**Layer 2: Content validation** (only if column name is ambiguous)
- Email regex: `[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`
- Phone regex: `\+?[\d\s\-\(\)]{7,20}`
- SSN regex: `\d{3}-?\d{2}-?\d{4}`
- Credit card regex: `\d{4}[\s\-]?\d{4}[\s\-]?\d{4}[\s\-]?\d{4}`

**Rationale**: Column name matching catches 95%+ of PII without reading row data. Content validation handles edge cases where column names are ambiguous (e.g., `contact` might be email or phone). This approach is fast, deterministic, and requires no ML dependencies.

**Alternatives considered**:
- ML-based PII detection (Presidio, etc.) — adds heavy Python/ML dependencies, violates offline constraint
- Full row content scanning for every column — too slow, unnecessary when column names are descriptive
- No PII detection — violates security principles

---

## Decision 5: Context Window Management

**Question**: How to handle LLM context window limits when adding sample data to prompts?

**Decision**: Use a token-aware priority system:
1. **Phase 1**: Count schema metadata tokens (always included)
2. **Phase 2**: Add enum values (prioritized, compact format)
3. **Phase 3**: Add sample rows until remaining context < 20% buffer
4. **Phase 4**: If still exceeding limit, truncate sample rows per table (keep first N rows)
5. **Phase 5**: If still exceeding limit, drop sample rows entirely, keep enums
6. **Phase 6**: If still exceeding limit, truncate enum lists to most common values

**Token estimation**: Use character count / 4 as a rough token estimate (conservative for English text). For Codellama, average ~4 chars/token.

**Rationale**: Enum values provide the highest value per token (prevent hallucinations). Sample rows provide secondary value (pattern awareness). The tiered fallback ensures the most valuable data is always included.

**Alternatives considered**:
- Exact token counting via tiktoken — adds dependency, Go port exists but increases complexity
- Character counting — sufficient for this use case given the loose token budget
- No context management — would cause prompt truncation errors

---

## Decision 6: Caching and Invalidation

**Question**: When should sampled data be refreshed?

**Decision**: Tie sample refresh to topology rebuild triggers:
- **Manual refresh**: User clicks "Refresh Schema" in connection settings
- **Auto-refresh**: On connection initialization (first topology build)
- **Periodic**: Every 24 hours for active connections (configurable)
- **Never**: For connections with sampling disabled

**Rationale**: Sampling is relatively expensive (database queries), so it shouldn't happen on every query. The 24-hour window balances freshness with performance. Users can force refresh when they know schema/data has changed.

**Alternatives considered**:
- Refresh on every query — too slow, defeats caching purpose
- Detect schema changes automatically — complex, dialect-specific, unreliable
- Never refresh after first build — sample data becomes stale

---

## Decision 7: Timeout and Error Handling

**Question**: How to handle slow or failing sampling queries?

**Decision**: Per-table timeout with graceful degradation:
- **Timeout**: 30 seconds per table (configurable per connection)
- **On timeout**: Log warning, mark table as "schema-only", continue with next table
- **On access denied**: Log error, skip table, continue
- **On network error**: Retry once with 5-second delay, then skip
- **Result**: Topology always builds successfully, even with partial sample data

**Rationale**: Sampling should never block the core Text2SQL pipeline. A single slow table shouldn't prevent the user from querying other tables.

**Alternatives considered**:
- Global timeout for all tables — too coarse, might fail entire topology
- No timeout — risk of hanging on large tables or network issues
- Fail entire pipeline on sampling error — poor UX, violates graceful degradation principle

---

## Decision 8: Views and Stored Procedures

**Question**: Should sampling include views, materialized views, or stored procedures?

**Decision**: Exclude all three from data sampling. Only sample base tables.
- **Views**: May contain joins/aggregations that distort enum cardinality
- **Materialized views**: Duplicates data from base tables, wastes sampling budget
- **Stored procedures**: Not tables, no data to sample

**Schema metadata still collected** for all three (names, column types), just no row/enum sampling.

**Rationale**: Views can have different cardinality than base tables (e.g., a view with `DISTINCT` might show fewer values). Sampling views would provide misleading enum values. Materialized views waste resources sampling data already present in base tables.

**Alternatives considered**:
- Include views with sampling — risk of incorrect enum values
- Include materialized views — redundant data
- Treat views as tables — violates SQL semantics
