# Feature Specification: Text2SQL Chat Skill Module

**Feature Branch**: `005-text2sql-chat-skill`  
**Created**: 2026-05-19  
**Status**: Draft  
**Input**: User description: "I need a text2sql feature module embedded in the chat page, with natural language to SQL conversion, vectorless table discovery, local LLM inference, security auditing, and real-time streaming capabilities"

## Clarifications

### Session 2026-05-19

- **Q**: Should users be able to review and optionally edit the generated SQL before it executes? → **A**: Fully automatic — SQL generates, passes audit, and executes immediately with no user preview or approval step. The generated SQL is streamed to the UI for transparency only via the `sql` event.
- **Q**: Should completed queries and their results be persisted locally for history/replay? → **A**: Full persistence — Persist natural language query, generated SQL, and full result sets locally for history and offline replay.
- **Q**: When the local LLM service (Ollama) is offline or unreachable, what should the system do? → **A**: Fail fast — Immediately return an error event to the UI explaining that the local LLM is unreachable, without attempting to auto-start or queue the request.
- **Q**: Can users request additional result rows beyond the initial LIMIT 100? → **A**: Load More pagination — Users can click "Load More" to fetch the next 100 rows; each fetch is independently bounded by LIMIT 100.
- **Q**: Can users submit multiple Text2SQL queries simultaneously, or must they wait for one to complete? → **A**: Multiple concurrent queries — Each query runs in parallel with its own independent pipeline, streams, and result set. New submissions are not blocked by in-flight queries.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Natural Language to SQL Query Execution (Priority: P1)

As a data analyst, I want to type a business question in natural language into the chat window and receive an executable SQL query along with its results, so that I can analyze data without writing SQL manually.

**Why this priority**: This is the core value proposition of the Text2SQL skill. Without the ability to convert natural language to SQL and execute it, the module provides no value to users.

**Independent Test**: Can be fully tested by typing a natural language question (e.g., "Show me sales by region last quarter"), verifying that the system generates a corresponding SQL statement, executes it against the connected database, and returns formatted results in the chat interface.

**Acceptance Scenarios**:

1. **Given** the user has an active database connection and types "What were the top 10 products by revenue in 2024?" in the chat, **When** the system processes the request, **Then** it automatically generates a valid SQL query, passes security audit, executes it without requiring user approval, and returns a formatted table with product names and revenue figures within 10 seconds.
2. **Given** the user submits a complex multi-table question involving relationships, **When** the system processes the request, **Then** it generates a SQL query with appropriate JOIN clauses and returns accurate aggregated results.
3. **Given** the generated SQL contains an error (e.g., wrong column name), **When** execution fails, **Then** the system attempts up to 3 automatic corrections using the error feedback before presenting the final result or a clear error message.

---

### User Story 2 - Intelligent Table Discovery Without External Dependencies (Priority: P2)

As a data analyst working with large databases containing hundreds of tables, I want the system to automatically identify the most relevant tables for my question without requiring external vector databases or search infrastructure, so that the application remains lightweight and works completely offline.

**Why this priority**: Accurate table selection is essential for generating correct SQL. Without it, the LLM would be overwhelmed by irrelevant schema information or miss critical relationships needed for JOINs.

**Independent Test**: Can be fully tested by asking questions against a database with 100+ tables and verifying that the system selects only the relevant tables (and their directly related tables via foreign keys) while excluding unrelated schemas from the query generation context.

**Acceptance Scenarios**:

1. **Given** a database with 200 tables and the user asks "Show orders with customer names", **When** the system processes the request, **Then** it identifies the orders table, the customers table, and any lookup tables connected by foreign keys, while excluding the other 197 tables from the LLM context.
2. **Given** the user asks a question using informal terminology (e.g., "sales" instead of "transactions"), **When** the system processes the request, **Then** it uses fuzzy matching on table names, column names, and comments to map the user's intent to the correct database objects.
3. **Given** a question requires data from three related tables connected through foreign keys, **When** the system discovers tables, **Then** it includes all three tables in the candidate pool so the generated SQL can perform the necessary JOINs.

---

### User Story 3 - Secure and Safe Query Execution (Priority: P3)

As a data analyst working with production or sensitive databases, I want the system to guarantee that only read-only SELECT queries are executed, with automatic safeguards against accidental data modification or memory exhaustion, so that I can explore data with confidence.

**Why this priority**: Security and safety are critical trust factors. Users must feel confident that the system cannot accidentally delete, modify, or corrupt data, and that large result sets won't crash the application.

**Independent Test**: Can be fully tested by attempting to execute various query types (SELECT, INSERT, UPDATE, DELETE, DROP) and verifying that only SELECT statements succeed, and by submitting queries without LIMIT clauses to verify automatic LIMIT injection.

**Acceptance Scenarios**:

1. **Given** the LLM generates a query containing a DELETE statement, **When** the system audits the query, **Then** it blocks execution immediately and displays a security violation message to the user without attempting to run the query against the database.
2. **Given** the LLM generates "SELECT * FROM large_log_table" without a LIMIT clause, **When** the system audits the query, **Then** it automatically appends a LIMIT 100 clause before execution to prevent memory exhaustion, and the user can click "Load More" to fetch additional batches of 100 rows.
3. **Given** a query attempts to access tables or columns the user does not have permission to read, **When** execution fails due to permissions, **Then** the system presents a user-friendly error message without exposing raw database error details or stack traces.

---

### Edge Cases

- What happens when the local LLM service (Ollama) is offline or unreachable? → The system fails fast and returns a clear error event to the UI without attempting to auto-start or queue the request.
- How does the system handle databases with no table comments or foreign key constraints defined?
- What happens when the user's natural language query is ambiguous or unrelated to any database tables?
- How does the system handle extremely large schemas (1000+ tables) within desktop memory constraints?
- What happens when all 3 self-correction attempts fail to produce a valid query?
- How does the system handle concurrent queries from multiple chat sessions? → Each query runs in an independent pipeline with isolated streams, result sets, and session state. The backend must manage concurrent LLM inferences, database connections, and event streams without cross-contamination.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The system MUST accept natural language queries submitted through the chat interface and initiate the Text2SQL pipeline.
- **FR-002**: The system MUST maintain an in-memory representation of database table topologies (table names, columns, comments, and foreign key relationships) for candidate table discovery.
- **FR-003**: The system MUST discover relevant tables for a given natural language query using keyword matching and fuzzy search against table metadata, without requiring external vector databases.
- **FR-004**: The system MUST expand the candidate table set by traversing foreign key relationships to include directly related tables (parents, children, lookups) needed for JOIN operations.
- **FR-005**: The system MUST generate SQL queries using a local large language model, injecting only the schemas of discovered candidate tables into the model context.
- **FR-006**: The system MUST perform static security auditing on all generated SQL before execution, blocking any statements containing mutation keywords (DROP, DELETE, UPDATE, INSERT, ALTER, TRUNCATE).
- **FR-007**: The system MUST automatically inject a LIMIT clause into any query that does not already contain one, to prevent out-of-memory conditions from unbounded result sets.
- **FR-008**: The system MUST execute audited SQL queries against a read-only database connection pool.
- **FR-009**: The system MUST implement an internal self-correction loop that feeds execution errors back to the query generation process, with a maximum of 3 retry attempts.
- **FR-010**: The system MUST stream pipeline progress and results to the frontend in real-time using a structured event protocol.
- **FR-011**: The system MUST suppress raw database error logs from the user interface and translate them into user-friendly messages.
- **FR-012**: The system MUST persist natural language queries, generated SQL, and complete result sets to local storage for history and offline replay.
- **FR-013**: The system MUST support a "Load More" mechanism that allows users to fetch additional result rows in batches of 100, with each batch independently protected by a LIMIT clause.
- **FR-014**: The system MUST support multiple concurrent Text2SQL queries, with each query executing in an independent pipeline without blocking new submissions.
- **FR-015**: The system MUST isolate concurrent query sessions such that streams, result sets, and execution state do not leak or interfere across simultaneous queries.
- **FR-016**: The system MUST detect database schema changes and refresh the in-memory table topology graph on connection initialization or explicit user request.

### Key Entities *(include if feature involves data)*

- **NaturalLanguageQuery**: The user's raw text input submitted through the chat interface, representing a business question or data request.
- **TableTopologyGraph**: An in-memory structure holding database metadata including table names, column definitions, comments, and foreign key relationships for candidate discovery.
- **CandidateTableSet**: The filtered subset of tables selected by the discovery engine as relevant to a specific query, including their full schemas for LLM context injection.
- **GeneratedSQL**: The SQL statement produced by the language model, subject to security audit and limit injection before execution.
- **QueryResult**: The structured output of a successful database execution, containing column headers, data rows, and execution timing metrics.
- **StreamEvent**: A real-time message sent to the frontend containing an event type (status, tables, sql, result, error) and a payload with associated data.
- **QueryHistoryEntry**: A persisted record of a completed Text2SQL session containing the original natural language query, generated SQL, result set, execution metadata, and timestamp for historical reference and offline replay.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Users can submit a natural language question and receive a formatted query result within 10 seconds for databases under 100 tables.
- **SC-002**: 95% of natural language queries that reference existing tables produce an executable SQL statement within 3 self-correction attempts.
- **SC-003**: The system blocks 100% of queries containing non-SELECT mutation keywords before they reach the database execution layer.
- **SC-004**: 100% of executed queries include a LIMIT clause, preventing unbounded result sets that could exhaust application memory.
- **SC-005**: Users receive real-time visual feedback within 500ms of each pipeline stage transition (discovery, generation, audit, execution).
- **SC-006**: The table discovery engine correctly identifies all tables required for a query in 90% of test cases involving multi-table JOINs.
- **SC-007**: The application operates entirely offline after initial database schema loading, with no external API dependencies for core query functionality.
- **SC-008**: Users can submit up to 3 concurrent Text2SQL queries without pipeline interference or stream cross-contamination, and each query maintains independent progress tracking and results.

## Assumptions

- The target database is accessible via a read-only connection string or account with SELECT privileges only.
- The local LLM service (Ollama) is installed and running on the same machine as the desktop application, or the application can start it on demand.
- Typical desktop databases contain fewer than 1000 tables; schemas larger than this may require performance optimization in future iterations.
- Database tables have meaningful names or comments that allow fuzzy matching against natural language terms.
- Users have basic familiarity with their database domain and ask questions that are answerable from the available schema.
- Foreign key constraints are properly defined in the database metadata; missing FKs may result in incomplete JOIN generation.
