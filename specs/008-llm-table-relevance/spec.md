# Feature Specification: LLM-Powered Table Relevance Filtering

**Feature Branch**: `008-llm-table-relevance`  
**Created**: 2026-05-23  
**Status**: Draft  
**Input**: User description: "Optimize the discovery process: use an LLM to determine whether a table is related to a given question."

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Accurate Table Selection (Priority: P1)

When a user asks a natural language question against a database with many tables, the system uses an LLM to identify only the tables relevant to that question. Irrelevant tables are excluded from the SQL generation context, reducing noise and preventing the LLM from hallucinating columns from wrong tables.

**Why this priority**: In databases with many tables, including all schemas in the SQL generation prompt dilutes the context and leads to incorrect table references. Accurate table selection is the foundation of correct SQL generation.

**Independent Test**: Connect to a database with 20+ tables. Ask "show me all orders from last month" and verify the generated SQL only references tables related to orders, customers, and dates — not unrelated tables like inventory or audit logs.

**Acceptance Scenarios**:

1. **Given** a database with multiple tables, **When** the user asks "find all published articles by author John", **Then** the system includes tables related to articles and authors in the SQL generation context and excludes unrelated tables.
2. **Given** a user question referencing multiple related tables, **When** the LLM assesses relevance, **Then** all necessary tables (including join tables) are included and no required table is excluded.

---

### User Story 2 - Graceful Degradation on Failure (Priority: P2)

If the LLM relevance assessment fails, times out, or returns an invalid response, the system falls back to including all discovered tables. The query generation process continues without failure, preserving the existing behavior as a safety net.

**Why this priority**: The LLM-powered filtering is an optimization, not a requirement. The system must never fail a user query because of an auxiliary optimization step.

**Independent Test**: Disconnect the LLM service or simulate a timeout. Ask any question and verify the system still generates SQL by including all tables, albeit with potentially reduced accuracy.

**Acceptance Scenarios**:

1. **Given** the LLM relevance assessment times out, **When** the user submits a question, **Then** the system falls back to including all tables and generates SQL without errors.
2. **Given** the LLM returns hallucinated table names, **When** the system processes the response, **Then** invalid table names are ignored and the system falls back to including all tables if no valid tables remain.

---

### User Story 3 - Transparency and Observability (Priority: P3)

Users and developers can see which tables were selected as relevant and which were filtered out. This transparency helps debug incorrect SQL generation and builds trust in the optimization.

**Why this priority**: When SQL is incorrect, users need to understand whether the problem was table selection or query generation. Observability also helps tune the relevance assessment over time.

**Independent Test**: Ask a question and inspect the system logs or debug output. Verify that the set of selected tables and the set of filtered tables are both recorded.

**Acceptance Scenarios**:

1. **Given** a user asks a question, **When** the system performs relevance assessment, **Then** the selected tables and filtered tables are logged with timestamps and the original question for developer observability.
2. **Given** a user receives a query response, **When** the system used relevance filtering, **Then** the user can see which tables were selected as relevant to answer their question.
3. **Given** a generated SQL query is incorrect, **When** a developer reviews the logs, **Then** they can determine whether a relevant table was incorrectly excluded during the filtering step.

---

### Edge Cases

- What happens when the LLM returns table names that do not exist in the database? The system validates all returned table names against the discovered schema and ignores any hallucinated names.
- What happens when the LLM indicates no tables are relevant? The system falls back to including all discovered tables to avoid returning empty or incorrect results.
- What happens when the database contains hundreds of tables? The system batches table schemas into groups that fit within the LLM context window and performs relevance assessment incrementally.
- What happens when the user question is extremely vague (e.g., "show me some data")? The system bypasses relevance filtering entirely and includes all discovered tables, as filtering an ambiguous intent risks false negatives.
- What happens when the LLM service is unavailable or returns an error? The system falls back to including all tables, logs the failure, and continues with query generation.
- What happens when two tables have similar schemas and the LLM is unsure which is relevant? The system errs on the side of inclusion — both tables are included to avoid false negatives.
- What happens when the user question requires a table that the LLM incorrectly excludes? The fallback mechanism and observability logging allow developers to identify and correct the pattern.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The system MUST assess table relevance by presenting the user's natural language question and available table schemas to an LLM.
- **FR-002**: The system MUST include only tables that the LLM identifies as relevant in the subsequent SQL generation context.
- **FR-003**: The system MUST validate all table names returned by the LLM against the set of actually discovered tables and discard any hallucinated or non-existent table names.
- **FR-004**: The system MUST fallback to including all discovered tables if the LLM relevance assessment fails, times out, returns no valid table names, or produces an unparseable response. The system SHOULD retry the LLM call up to 2 times with exponential backoff (1s, then 2s) before falling back, to handle transient LLM service interruptions.
- **FR-005**: The system MUST enforce a configurable timeout for the relevance assessment step (default 10 seconds).
- **FR-006**: The system MUST log the set of tables selected as relevant, the set filtered out, and any errors encountered during assessment for observability. Logs MUST include: assessment duration in milliseconds, cache hit/miss indicator, number of candidate tables, and number of selected tables. Log retention MUST follow the application's standard audit log policy (minimum 30 days).
- **FR-007**: The system MUST handle databases with up to 100 tables by batching table schemas into context-window-sized groups when necessary.
- **FR-008**: When the user question is ambiguous or could relate to multiple tables, the system MUST err on the side of including more tables rather than risking false negatives. Examples of ambiguous questions include: "show me some data", "what do we have?", "tell me everything". For such questions, the system MUST bypass relevance filtering and include all tables.
- **FR-009**: The system MUST bypass relevance filtering entirely for databases with fewer than 5 tables, as the optimization provides negligible benefit.
- **FR-010**: The system MUST cache relevance assessment results for exact question strings and reuse cached results instead of calling the LLM again. The cache MUST invalidate when the database topology changes. The cache SHOULD limit the maximum number of stored entries to prevent unbounded memory growth (default limit: 1000 entries, LRU eviction when exceeded).

### Key Entities

- **RelevanceAssessment**: The result of evaluating which tables are pertinent to a specific user question. Contains the selected tables, filtered tables, and any errors or warnings.
- **TableSchemaSummary**: A lightweight representation of a table's structure (name, column names, and types) used as input to the relevance assessment without exposing actual row data.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: SQL queries contain 25% fewer references to irrelevant tables when compared against a benchmark of 50 natural language questions across databases with 20+ tables. Measurement: execute the same 50 questions with relevance filtering enabled vs. disabled, count table references in generated SQL that are not needed to answer the question, and compute the percentage reduction.
- **SC-002**: Token usage in the SQL generation prompt decreases by 30% on average for databases with more than 20 tables.
- **SC-003**: Less than 1% of queries fail due to a relevant table being incorrectly excluded (false negative rate).
- **SC-004**: The relevance assessment step adds no more than 2 seconds to total query generation time for databases with up to 50 tables. Cache hits MUST add less than 10 milliseconds to query generation time.
- **SC-005**: User satisfaction with query accuracy improves by 20%, measured via reduction in execution errors of generated SQL.

### Post-Launch Business Metrics

- **SC-006**: Query generation latency decreases by 15% on average for large schemas due to reduced prompt size. This is a post-launch outcome metric, not a buildable requirement.

## Assumptions

- The system has access to table schemas (table names, column names, and data types) at the time of query generation.
- The LLM used for relevance assessment is comparably capable to the one used for SQL generation. Minimum requirements: supports JSON output formatting, context window of at least 2048 tokens, and can process structured prompts with 50+ table schemas.
- Table schemas can be summarized concisely enough to fit within the LLM's context window when batched appropriately.
- Users prefer slightly slower query generation in exchange for more accurate table selection and reduced hallucinations.
- The relevance assessment is performed per query, not during topology building, because relevance depends on the specific user question.
- The cache layer MUST be safe for concurrent access from multiple simultaneous queries (thread-safe via read-write locks).
- The topology sampling feature (spec 006) and relevance filtering feature operate independently: sampling enriches schema metadata at build time, while relevance filtering selects tables at query time. Both features may be active simultaneously without conflict.
- There are no data residency or sensitivity restrictions preventing schema metadata from being sent to external LLM APIs.

## Clarifications

### Session 2026-05-23

- **Q**: Are there any restrictions on how schema metadata should be handled when sent to LLM APIs?  
  **A**: No restrictions — schemas can be sent to any LLM API as-is (Option A).
- **Q**: Should the system cache relevance assessments to avoid redundant LLM calls?  
  **A**: Exact-match caching — cache relevance results keyed by the exact question string; cache invalidates when topology changes (Option B).
- **Q**: Should the system surface table selection information to the end user in the UI?  
  **A**: Show selected tables — end users see which tables were included in the query context (Option B).
