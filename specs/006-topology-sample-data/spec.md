# Feature Specification: Topology Sample Data Enhancement

**Feature Branch**: `006-topology-sample-data`  
**Created**: 2026-05-23  
**Status**: Draft  
**Input**: User description: "When building the topology, we should retrieve a small amount of data from each table, especially for all enumeration types."

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Accurate Enum Value Filtering (Priority: P1)

When a user asks a question like "show all published articles", the system should generate SQL with the correct enum value ('published') in the WHERE clause, rather than guessing or hallucinating incorrect values like 'active' or 'live'.

**Why this priority**: Incorrect enum values are the most common cause of zero-result queries. When the LLM guesses wrong, the user gets empty results and loses trust in the system.

**Independent Test**: Connect to a database with an `articles` table having a `status` enum column with values ['draft', 'published', 'archived']. Ask "show published articles" and verify the generated SQL uses `status = 'published'` not a hallucinated value.

**Acceptance Scenarios**:

1. **Given** a database with enum columns, **When** the topology builder runs, **Then** it collects distinct values from all enum-like columns and stores them in the topology graph.
2. **Given** a user asks "find all active users", **When** the LLM generates SQL, **Then** it uses the actual enum value from the database (e.g., `status = 'active'`) rather than a guessed value.

---

### User Story 2 - Data Pattern Awareness (Priority: P2)

The LLM should understand actual data patterns (date formats, naming conventions, ID patterns) to generate more accurate SQL. For example, knowing that `created_at` uses ISO timestamps helps the LLM generate correct date range queries.

**Why this priority**: While not as critical as enum accuracy, understanding data patterns significantly improves query quality for date ranges, string matching, and aggregation queries.

**Independent Test**: Connect to a database with timestamp columns. Ask "find users created last month" and verify the generated SQL uses the correct date format and comparison logic for that database's timestamp storage.

**Acceptance Scenarios**:

1. **Given** a table with timestamp columns, **When** the topology builder samples data, **Then** it captures the actual date/time format used in the database.
2. **Given** a user asks a date-based question, **When** the LLM generates SQL, **Then** the date literals match the database's actual storage format.

---

### User Story 3 - Secure and Performant Sampling (Priority: P3)

The sampling process must not overwhelm the target database or expose sensitive data. It should use efficient queries and respect the existing security model.

**Why this priority**: Sampling must not compromise the production database performance or violate the read-only security boundary established in Principle V of the project constitution.

**Independent Test**: Run topology building against a production-like database with 100+ tables and verify the sampling completes within acceptable time limits and only uses SELECT statements.

**Acceptance Scenarios**:

1. **Given** a large database, **When** topology building samples data, **Then** the total sampling time is under 5 seconds.
2. **Given** the security auditor is active, **When** sampling queries are generated, **Then** they pass the security audit (SELECT-only, no mutations).

---

### Edge Cases

- What happens when a table has no rows? The system should gracefully handle empty tables and still build the topology from schema metadata alone.
- What happens when a column has thousands of distinct values? The system should cap the number of sampled distinct values to avoid excessive memory usage.
- How does the system handle very large tables (millions of rows)? Sampling should use `LIMIT` and `DISTINCT` queries, never full table scans.
- What about sensitive columns (emails, phone numbers)? The system should avoid sampling columns that match known PII patterns, or mask them before inclusion in prompts.
- What happens when even enum values alone exceed the LLM context window? The system should truncate the enum list to the most common values or omit sampling entirely, keeping schema metadata.
- What happens during a network or database timeout while sampling? The system should abort sampling for that table after 30 seconds and continue with schema-only metadata for that table.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: During topology building, the system MUST retrieve a configurable number of sample rows from each discovered table to understand data patterns. The default limit (100 rows) MAY be adjusted per connection by end users via the connection settings UI or by developers via the `SamplingConfig` struct.
- **FR-002**: The system MUST identify enumeration-like columns (columns with ≤ 50 distinct values, or matching naming patterns: status, type, state, role, category, etc.) and collect their distinct values.
- **FR-003**: The collected sample data and enum values MUST be included in the LLM prompt context alongside schema metadata to improve SQL generation accuracy. When the prompt token count exceeds **80% of the configured model's context window** (e.g., 8192 tokens for a 10240-token window), the system MUST apply priority fallback: enum values first, then sample rows, truncating rows until the prompt fits. If enum values alone exceed the limit, the system MUST truncate enum lists to the most frequent values or omit sampling entirely, keeping schema metadata.
- **FR-004**: The system MUST limit sample data retrieval to avoid performance impact: maximum 100 rows per table, maximum 50 distinct enum values per column by default.
- **FR-005**: The system MUST respect the read-only security boundary and use only SELECT queries for sampling.
- **FR-006**: The system MUST handle empty tables gracefully, building topology from schema metadata when no sample data is available, and MUST NOT fail or emit errors visible to the end user.
- **FR-007**: The system MUST support configurable PII filtering per connection with three levels: **strict** (exclude all potentially sensitive columns), **moderate** (mask known PII patterns: email, phone, SSN, credit card), and **off** (no filtering). Default is **moderate**.
- **FR-008**: The system MUST define a sampling timeout (default 30 seconds per table) and fallback to schema-only topology if a table sample cannot be retrieved within the timeout.
- **FR-009**: The system MUST format sample data for LLM prompts using a consistent structure: enum values listed as `Column: [value1, value2, ...]` and sample rows as markdown tables. The format MUST be documented and consistent across all tables.
- **FR-010**: If sampling fails for any table (timeout, access denied, network error), the system MUST continue topology building with partial sample data and MUST NOT fail the entire pipeline.
- **FR-011**: Sampling applies to base tables only. Views, materialized views, and stored procedures MUST be excluded from data sampling (schema metadata still collected).
- **FR-012**: Before sampling a table, the system SHOULD verify the database connection has SELECT privileges on that table. If privileges are insufficient, the system MUST skip sampling for that table and continue with schema-only metadata.

### Key Entities

- **TableSample**: A collection of sample rows from a specific table, including column names and representative values. Cached in the topology graph and reused across queries.
- **EnumValueSet**: The set of distinct values found in an enumeration-like column, stored with the column metadata in the topology graph.
- **SamplingConfig**: Configuration for data sampling behavior (row limits, enum value limits, PII filtering rules).

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: SQL queries referencing enum columns have 95% correct enum values in WHERE clauses (measured against a test suite of 50 natural language queries).
- **SC-002**: Sample data retrieval adds less than 2 seconds to topology building for databases with up to 50 tables.
- **SC-003**: Verify that sampling limits are enforced: no more than 100 rows per table and no more than 50 distinct values per enum column by default.
- **SC-004**: Zero sampling queries fail the security audit (100% SELECT-only compliance).
- **SC-006**: Memory overhead for cached sample data remains under 10 MB per 50 tables (measured via heap profiling).

### Post-Launch Business Metrics

- **SC-005**: User satisfaction with query result accuracy improves by 30% (measured via error rate reduction in generated SQL execution). This is a post-launch outcome metric, not a buildable requirement.
- **SC-007**: Sampling observability metrics are exposed: duration per table, rows sampled, enum columns detected, and timeout/error rates.

## Clarifications

### Session 2026-05-23

- Q: Should data sampling be enabled by default or opt-in per database connection? → A: Enabled by default for all connections. Users can disable it in connection settings.
- Q: Should PII filtering be a hard requirement or best-effort? → A: Configurable per connection — users choose filtering level (strict, moderate, off).
- Q: What numeric threshold defines an "enumeration-like" column? → A: ≤ 50 distinct values (balanced approach).
- Q: Should sampled data be cached or re-fetched every query? → A: Cache in topology graph. Reuse across queries. Refresh when topology rebuilds.
- Q: What happens when sample data + schema exceeds LLM context window? → A: Priority fallback — include enum values first, then sample rows until limit. Drop sample rows if necessary.

## Assumptions

- The target database is accessible with SELECT privileges; sampling will fail gracefully if read access is restricted.
- Enumeration columns are identified by heuristic (low cardinality + naming patterns), not by database-native enum types (which vary by dialect).
- The LLM prompt has sufficient context window to accommodate both schema metadata and sample data.
- PII detection uses pattern matching (regex) on column names and content, not deep content analysis.
- Sampling is enabled by default but can be disabled per connection in settings.
