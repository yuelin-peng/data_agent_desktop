# Feature Specification: DataAgent-Desktop

**Feature Branch**: `001-data-agent-desktop`  
**Created**: 2026-05-16  
**Status**: Draft  
**Input**: User description: "Specification: DataAgent-Desktop (v1.0)"

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Natural Language Data Query (Priority: P1)

A business user connects to their local or private database, asks a question in plain
English (e.g., "What were total sales last month?"), and receives accurate results in a
structured data table.

**Why this priority**: This is the core value proposition of the product. Without natural
language querying, the application is just another database client and delivers no
differentiated value to non-technical users.

**Independent Test**: Can be fully tested end-to-end by connecting to a test database,
asking a business question in natural language, and verifying that a correct data table
is returned within 30 seconds.

**Acceptance Scenarios**:

1. **Given** the user has provided valid database connection details, **when** they type a
   business question in natural language and submit it, **then** the system returns a
   correct data table within 30 seconds.
2. **Given** the connected database contains tables with comments and column metadata,
   **when** the user asks a question using business terminology that differs from technical
   field names, **then** the system correctly maps the terminology to the appropriate
   database fields and returns valid results.
3. **Given** the system generates a SQL query, **when** the query is executed, **then** only
   read operations are performed and no data modification occurs.

---

### User Story 2 - Visual Analytics (Priority: P2)

A business user receives interactive charts (line, bar, pie, KPI cards) in response to
natural language questions, enabling faster insight extraction than raw tables alone.

**Why this priority**: Visual representations make data insights accessible to
non-technical users who may struggle to interpret raw tabular data. Charts are the
primary mechanism for business decision-making.

**Independent Test**: Can be fully tested by asking "Show sales trend by region for the
last quarter" and verifying that an interactive time-series chart with proper axes,
legend, and data points is rendered correctly.

**Acceptance Scenarios**:

1. **Given** a natural language question that implies a trend, comparison, or composition,
   **when** the system processes it, **then** it returns an appropriate interactive chart
   type with correctly aggregated data.
2. **Given** a chart is displayed on screen, **when** the user hovers over data points or
   uses zoom controls, **then** the chart responds fluidly without freezing or blocking
   the rest of the interface.
3. **Given** the user switches between different visualizations for the same query,
   **when** they select a new chart type, **then** the data is re-rendered in the new
   format without requiring the question to be retyped.

---

### User Story 3 - Dashboard Builder (Priority: P3)

A business user creates persistent dashboards by arranging multiple query results into a
custom drag-and-drop canvas layout that automatically saves and restores across sessions.

**Why this priority**: Users need to monitor recurring metrics without retyping the same
questions every session. Persistent dashboards transform one-off queries into ongoing
business monitoring tools.

**Independent Test**: Can be fully tested by adding multiple charts and tables to a canvas,
arranging them in a custom layout, closing the application, reopening it, and verifying
that the exact same layout and widgets are restored.

**Acceptance Scenarios**:

1. **Given** the user has generated one or more charts or data tables from natural language
   queries, **when** they drag these results onto a canvas and arrange them, **then** the
   layout is automatically saved and persists after application restart.
2. **Given** the user has previously saved dashboards, **when** they open the application
   without an internet connection, **then** all previously saved dashboards and their
   layouts load correctly from local storage.
3. **Given** a dashboard contains multiple widgets, **when** the user rearranges or resizes
   a widget, **then** the new layout is saved automatically within 2 seconds of the change.

---

### User Story 4 - Business Knowledge Base (Priority: P4)

A business user defines custom metrics (e.g., "Gross Profit = Revenue - Cost"), maps
cryptic database field names to friendly aliases, and uploads business rule documentation
to improve the accuracy of natural language queries.

**Why this priority**: Database schemas are often designed by engineers and contain
abbreviated or technical field names. The Knowledge Base bridges the gap between
business language and technical schemas, dramatically improving query accuracy.

**Independent Test**: Can be fully tested by defining a custom metric formula, asking a
natural language question that references the metric by its business name, and verifying
that the system applies the formula correctly in the generated query and results.

**Acceptance Scenarios**:

1. **Given** a user has defined a custom business metric with a formula referencing
   database fields, **when** they ask a question using the metric's business name,
   **then** the system generates SQL that correctly applies the formula and returns
   accurate calculated results.
2. **Given** a database field has a technical name (e.g., `sys_user_01`), **when** the user
   assigns a business alias (e.g., "Employee Name"), **then** subsequent natural language
   questions using the alias resolve to the correct field.
3. **Given** the user has uploaded business rule documentation, **when** they ask questions
   related to those rules, **then** the system incorporates the documented context into
   query generation for more accurate results.

---

### Edge Cases

- What happens when the database connection is lost or becomes unavailable mid-query?
  → The query is cancelled and a plain-English error message is displayed.
- How does the system handle a natural language question that cannot be mapped to any
  known database schema or business metric?
  → The system displays a message suggesting rephrasing the question and offers to view
  the database schema for reference.
- What happens when the generated SQL query is syntactically invalid or returns an error?
  → The error is caught, logged, and a business-friendly message is shown without raw SQL.
- How does the system handle queries that would return extremely large result sets?
  → An automatic LIMIT 10000 is injected; users may request a higher limit with a warning.
- What happens when sensitive or personally identifiable information appears in query results?
  → The system automatically detects and applies mandatory masking to all PII before
  rendering results on screen.
- How does the system behave when the user has no internet connectivity and attempts a
  new natural language query (as opposed to viewing saved reports)?
  → The system displays a plain-English error message explaining that the AI service
  is unavailable and blocks the query until connectivity is restored.
- What happens when a user defines a circular or invalid metric formula?
  → The formula is rejected before saving with a clear explanation of the error.
- How does the system handle a dashboard layout file that has become corrupted or malformed?
  → The system validates layout JSON on load and falls back to an empty dashboard with a
  user-visible warning.
- What happens when the application's local storage reaches its maximum configured quota?
  → The system automatically removes oldest Query Sessions first (FIFO) while preserving
  dashboards and audit logs.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST support connections to MySQL, PostgreSQL, SQL Server, and SQLite
  databases.
- **FR-002**: System MUST encrypt stored database credentials using the operating system's
  native keychain or credential vault.
- **FR-003**: Users MUST be able to ask business questions in natural language and receive
  automatically generated SQL query results. Only de-identified schema metadata and natural
  language question text are transmitted to the Cloud LLM; no raw database rows or business
  data values leave the local network.
- **FR-004**: System MUST enforce a read-only boundary by default and block any write
  operations (UPDATE, DELETE, DROP, TRUNCATE, INSERT).
- **FR-004a**: System MUST detect when connected database credentials have write privileges
  (UPDATE, DELETE, DROP, INSERT permissions) and display a prominent warning to the user
  before allowing query execution.
- **FR-005**: Every generated SQL query MUST pass a local safety audit before execution.
- **FR-006**: System MUST provide interactive visualizations including KPI cards, time
  series charts, composition charts, and comparison charts. Interactivity MUST include hover
  tooltips, zoom controls, legend toggle, and panning where applicable.
- **FR-007**: Users MUST be able to build custom dashboards using a drag-and-drop layout
  system with a 40px snap-to-grid, widgets minimum 2x2 grid cells, and collision resolution
  via push-down behavior.
- **FR-008**: Dashboard layouts MUST auto-save and persist across application sessions.
- **FR-009**: Users MUST be able to define custom business metrics using a formula builder
  that references existing database fields. Formulas MUST support +, -, *, /, parentheses,
  and table.column references.
- **FR-010**: Users MUST be able to map technical database field names to business-friendly
  aliases.
- **FR-011**: Users MUST be able to upload text or markdown files containing business rules
  to enrich query context.
- **FR-012**: System MUST allow users to view previously generated reports and dashboards
  without an internet connection.
- **FR-013**: System MUST harvest database metadata (table names, column names, comments,
  and value patterns) locally to improve natural language understanding.
- **FR-014**: System MUST adapt generated SQL syntax to match the target database dialect.
- **FR-015**: Generated SQL MUST include resource safety limits: an automatic LIMIT 10000
  clause on all SELECT queries and a 30-second query execution timeout.
- **FR-016**: System MUST sample exactly 5 rows per column locally to identify value
  patterns and improve semantic understanding of fields.
- **FR-017**: System MUST maintain a local vector index mapping user keywords to database
  schema elements for contextual retrieval.
- **FR-018**: System MUST automatically detect and apply mandatory masking to personally
  identifiable information (PII) and sensitive data in all query results before display.
- **FR-019**: System MUST maintain an up-to-date local PII pattern library covering: names
  (first, last, full), email addresses, phone numbers, credit card numbers, national ID
  numbers (SSN, passport), and date of birth. Detection MUST use regex patterns and column
  name heuristics without transmitting raw data to external services.
- **FR-020**: System MUST detect cloud LLM service unavailability and display an error
  message written in plain English without technical jargon (e.g., "AI service is currently
  unavailable. Please try again later."); new natural language queries MUST be blocked until
  the service is reachable again.
- **FR-021**: Users MUST be able to export individual charts and widgets as static image
  files (PNG and SVG formats).
- **FR-022**: Users MUST be able to export entire dashboards as PDF reports containing
  all widgets with their current data and layout.
- **FR-023**: System MUST persist every Query Session (natural language question, generated
  SQL, timestamp, and result metadata) to a local query history.
- **FR-024**: Users MUST be able to browse, search, and re-execute past queries from the
  query history without retyping the original question.
- **FR-025**: Users MUST be able to add any historical query result directly to an existing
  dashboard or create a new dashboard from it.
- **FR-026**: System MUST enforce a maximum local storage quota of 1GB and automatically
  perform FIFO cleanup of old Query Sessions when the quota is reached.
- **FR-027**: System MUST preserve audit logs and dashboards during FIFO cleanup; only
  ephemeral Query Session results and cached metadata may be removed.
- **FR-028**: All interactive UI elements MUST support keyboard navigation and visible focus
  indicators; visualizations MUST meet WCAG 2.1 AA color contrast standards.
- **FR-029**: Mock LLM mode and Mock DB driver MUST be maintained as first-class testing
  infrastructure; regressions in either mode MUST block release.
- **FR-030**: System MUST validate metric formulas for circular references, unsupported
  operators, and missing columns before saving; invalid formulas MUST be rejected with a
  clear explanation.
- **FR-031**: System MUST enforce a query execution timeout of 30 seconds and automatically
  inject a LIMIT 10000 clause into all generated SELECT queries unless explicitly overridden.
- **FR-032**: Dashboard layout JSON MUST be validated on load; corrupted layouts MUST fallback
  to an empty dashboard with a user-visible warning.
- **FR-033**: System MUST display a clear zero-state message when a query returns no rows,
  including suggestions for rephrasing the question.
- **FR-034**: System MUST detect when the connected database schema has changed and prompt
  the user to refresh metadata before executing new queries.
- **FR-035**: The application MUST ship as native installers (.exe for Windows, .dmg for macOS)
  with no external runtime dependencies required.
- **FR-036**: System MUST support manual data purge by users, including deletion of query
  history, individual dashboards, and cached metadata.
- **FR-037**: System MUST display a first-time onboarding flow for new users, guiding them
  through connecting their first database and asking their first question.

### Key Entities *(include if feature involves data)*

- **Connection Profile**: Represents a saved database connection including database type,
  host, port, database name, and encrypted access credentials.
- **Query Session**: Represents a single end-to-end flow from natural language question
  through SQL generation, safety audit, execution, and result rendering. Query Sessions
  are persisted locally to form a browsable and re-executable query history.
- **Dashboard**: A named, persistent collection of widgets arranged on a canvas with layout
  state stored locally.
- **Widget**: A single visualization or data table embedded within a dashboard, referencing
  a specific query session and display configuration.
- **Business Metric**: A user-defined calculation formula referencing database fields
  (e.g., "Gross Profit = Revenue - Cost") that can be referenced in natural language
  queries.
- **Field Alias**: A mapping from a technical database field name to a business-friendly
  display name and description.
- **Audit Log**: A tamper-resistant local record of every generated SQL query, its safety
  scan result, execution status, and timestamp.
- **Knowledge Document**: An uploaded text or markdown file containing business rules,
  definitions, or context used to enrich natural language query understanding.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Business users can obtain answers to data questions within 30 seconds of
  submitting a natural language query against databases up to 100K rows.
- **SC-002**: 95% of natural language questions correctly map to syntactically valid and
  semantically accurate SQL queries on the first attempt.
- **SC-003**: Dashboard layouts and widget configurations persist with 100% fidelity across
  application restarts, preserving exact widget positions (x, y), dimensions (w, h),
  visualization type, and query references.
- **SC-004**: 100% of generated SQL queries pass the safety audit; zero unauthorized write
  operations execute against connected databases.
- **SC-005**: Users can install and launch the application without manually installing
  additional runtimes, dependencies, or development tools.
- **SC-006**: The application interface remains responsive during database queries, with
  visual loading indicators and no interface freezing.
- **SC-007**: All database credentials are encrypted at rest; no plaintext passwords or
  connection strings are stored in application-accessible files.
- **SC-008**: Previously saved reports and dashboards are fully accessible and functional
  without an internet connection.
- **SC-009**: 90% of users successfully complete their first natural language query and
  receive meaningful results without requiring technical support.
- **SC-010**: Custom business metrics defined in the Knowledge Base are correctly applied
  in generated SQL with 95% accuracy.
- **SC-011**: 100% of detected PII fields in query results are masked before display;
  no unmasked PII is rendered in any UI component.
- **SC-012**: Local storage growth remains bounded; the system automatically cleans up
  old ephemeral data without manual user intervention or disk-full errors.

## Clarifications

### Session 2026-05-16

- **Q1**: How should the system handle PII and sensitive data in query results? → **A**: Automatic detection and mandatory masking of all detected PII in query results (Option A).
- **Q2**: How should the system behave when the cloud LLM service is unavailable during a new query? → **A**: Display a clear error message and block the query; user must retry when connection is restored (Option A).
- **Q3**: Should users be able to export dashboards or charts for external use? → **A**: Yes - export as static images (PNG/SVG) and PDF reports (Option A).
- **Q4**: Should the system maintain a history of past natural language queries? → **A**: Yes - maintain full query history (question, SQL, timestamp, results) with ability to re-execute or add to dashboard (Option A - recommended).
- **Q5**: Should the system enforce limits or automatic cleanup for locally stored data? → **A**: Automatic FIFO cleanup of old data when storage reaches a fixed limit; user cannot configure (Option A).

## Assumptions

- Users have administrative or read-level access to their local or private databases.
- Users have valid credentials or API access to a cloud-based language model service for
  natural language processing.
- Target databases contain sufficient metadata (table comments, column names, relationships)
  for effective schema harvesting and context enrichment.
- The application is intended for Windows and macOS desktop environments.
- Mobile platforms, web browsers, and tablet support are out of scope for v1.
- Real-time multi-user collaboration or dashboard sharing is out of scope for v1.
- Users connecting to production databases will use read-only or restricted credentials.
- Business rule documentation uploaded by users is accurate and relevant to the connected
  database schema.
