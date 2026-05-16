# Data Model: DataAgent-Desktop

**Date**: 2026-05-16
**Feature**: DataAgent-Desktop

## Entity Relationship Overview

```
ConnectionProfile ||--o{ QuerySession : "executes"
QuerySession ||--o| DashboardWidget : "referenced_by"
Dashboard ||--o{ DashboardWidget : "contains"
BusinessMetric ||--o{ MetricFormulaLine : "composed_of"
FieldAlias ||--o{ QuerySession : "enhances"
KnowledgeDocument ||--o{ DocumentChunk : "segmented_into"
AuditLog ||--o{ QuerySession : "audits"
```

## Local SQLite Schema

### Table: `connection_profiles`

Stores encrypted database connection configurations.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | TEXT | PRIMARY KEY | UUID v4 |
| name | TEXT | NOT NULL | User-friendly name (e.g., "Production MySQL") |
| db_type | TEXT | NOT NULL | mysql, postgres, sqlserver, sqlite |
| host | TEXT | | Server hostname or file path for SQLite |
| port | INTEGER | | Port number (null for SQLite) |
| database_name | TEXT | | Database/catalog name |
| username | TEXT | | Username (null if using integrated auth) |
| keyring_key | TEXT | NOT NULL | Reference to OS keyring entry for password |
| created_at | DATETIME | NOT NULL DEFAULT CURRENT_TIMESTAMP | |
| updated_at | DATETIME | NOT NULL DEFAULT CURRENT_TIMESTAMP | |

### Table: `query_sessions`

Persists natural language query history with results metadata.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | TEXT | PRIMARY KEY | UUID v4 |
| connection_id | TEXT | NOT NULL, FK → connection_profiles.id | |
| natural_language | TEXT | NOT NULL | Original user question |
| generated_sql | TEXT | NOT NULL | Final SQL after audit |
| dialect | TEXT | NOT NULL | Target SQL dialect |
| status | TEXT | NOT NULL | pending, success, error, blocked |
| execution_time_ms | INTEGER | | Query execution duration |
| row_count | INTEGER | | Number of rows returned |
| visualization_type | TEXT | | table, line, bar, pie, kpi, area |
| result_snapshot | BLOB | | Compressed JSON of result set (for re-execution) |
| created_at | DATETIME | NOT NULL DEFAULT CURRENT_TIMESTAMP | |

**Index**: `idx_query_sessions_connection_created` on `(connection_id, created_at DESC)`

### Table: `dashboards`

Named persistent dashboard containers.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | TEXT | PRIMARY KEY | UUID v4 |
| name | TEXT | NOT NULL | Dashboard title |
| description | TEXT | | Optional description |
| layout_json | TEXT | NOT NULL | react-grid-layout serialized layout |
| created_at | DATETIME | NOT NULL DEFAULT CURRENT_TIMESTAMP | |
| updated_at | DATETIME | NOT NULL DEFAULT CURRENT_TIMESTAMP | |

### Table: `dashboard_widgets`

Individual widgets within a dashboard.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | TEXT | PRIMARY KEY | UUID v4 |
| dashboard_id | TEXT | NOT NULL, FK → dashboards.id | |
| query_session_id | TEXT | FK → query_sessions.id | Reference to source query |
| widget_type | TEXT | NOT NULL | table, line, bar, pie, kpi, area, donut |
| title | TEXT | NOT NULL | Display title |
| config_json | TEXT | NOT NULL | Widget-specific configuration (axes, colors, etc.) |
| position_json | TEXT | NOT NULL | Grid position and dimensions |
| created_at | DATETIME | NOT NULL DEFAULT CURRENT_TIMESTAMP | |
| updated_at | DATETIME | NOT NULL DEFAULT CURRENT_TIMESTAMP | |

### Table: `business_metrics`

User-defined calculated metrics.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | TEXT | PRIMARY KEY | UUID v4 |
| name | TEXT | NOT NULL | Business name (e.g., "Gross Profit") |
| description | TEXT | | Human-readable description |
| formula | TEXT | NOT NULL | Formula expression (e.g., "Revenue - Cost") |
| connection_id | TEXT | FK → connection_profiles.id | Scope to connection (optional) |
| created_at | DATETIME | NOT NULL DEFAULT CURRENT_TIMESTAMP | |

### Table: `field_aliases`

Mappings from technical field names to business-friendly aliases.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | TEXT | PRIMARY KEY | UUID v4 |
| connection_id | TEXT | NOT NULL, FK → connection_profiles.id | |
| table_name | TEXT | NOT NULL | Source table |
| column_name | TEXT | NOT NULL | Source column |
| alias | TEXT | NOT NULL | Business-friendly name |
| description | TEXT | | Optional context |
| created_at | DATETIME | NOT NULL DEFAULT CURRENT_TIMESTAMP | |

**Unique**: `(connection_id, table_name, column_name)`

### Table: `knowledge_documents`

Uploaded business rule documentation.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | TEXT | PRIMARY KEY | UUID v4 |
| filename | TEXT | NOT NULL | Original filename |
| content | TEXT | NOT NULL | Full text content |
| chunk_count | INTEGER | NOT NULL | Number of semantic chunks |
| created_at | DATETIME | NOT NULL DEFAULT CURRENT_TIMESTAMP | |

### Table: `document_chunks`

Segmented chunks of knowledge documents for RAG retrieval.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | TEXT | PRIMARY KEY | UUID v4 |
| document_id | TEXT | NOT NULL, FK → knowledge_documents.id | |
| chunk_text | TEXT | NOT NULL | Text segment |
| embedding_blob | BLOB | | Optional pre-computed embedding vector |
| keywords | TEXT | | Extracted keywords for inverted index |

### Table: `audit_logs`

Tamper-resistant log of all SQL generation and execution.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | TEXT | PRIMARY KEY | UUID v4 |
| query_session_id | TEXT | FK → query_sessions.id | |
| event_type | TEXT | NOT NULL | sql_generated, safety_passed, safety_blocked, executed, error |
| details_json | TEXT | NOT NULL | Event-specific details |
| created_at | DATETIME | NOT NULL DEFAULT CURRENT_TIMESTAMP | |

**Index**: `idx_audit_logs_created` on `(created_at DESC)`

### Table: `app_config`

Application-level configuration and state.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| key | TEXT | PRIMARY KEY | Configuration key |
| value | TEXT | NOT NULL | JSON-encoded value |
| updated_at | DATETIME | NOT NULL DEFAULT CURRENT_TIMESTAMP | |

### Table: `schema_cache`

Cached database metadata for contextual retrieval.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | TEXT | PRIMARY KEY | UUID v4 |
| connection_id | TEXT | NOT NULL, FK → connection_profiles.id | |
| table_name | TEXT | NOT NULL | |
| column_name | TEXT | NOT NULL | |
| data_type | TEXT | NOT NULL | |
| comment | TEXT | | Column comment |
| sample_values | TEXT | | JSON array of sampled values |
| keywords | TEXT | | Extracted keywords for search |
| updated_at | DATETIME | NOT NULL DEFAULT CURRENT_TIMESTAMP | |

**Unique**: `(connection_id, table_name, column_name)`

## In-Memory / Runtime Structures

### QueryContext

Passed from `app` → `service` → `ai` during natural language processing.

```go
type QueryContext struct {
    ConnectionID      string
    NaturalLanguage   string
    SchemaContext     []SchemaCacheEntry
    BusinessMetrics   []BusinessMetric
    FieldAliases      []FieldAlias
    KnowledgeChunks   []DocumentChunk
    Dialect           string
}
```

### SQLAuditResult

Returned by the auditor module after safety scanning.

```go
type SQLAuditResult struct {
    Passed          bool
    BlockedReason   string
    RiskLevel       string  // low, medium, high
    DetectedIssues  []string
}
```

### QueryResult

Generic result container for database queries.

```go
type QueryResult struct {
    Columns     []string
    Rows        [][]interface{}
    RowCount    int
    DurationMs  int
}
```

## Data Lifecycle Notes

- **Connection Profiles**: Immutable after creation; updated via delete+recreate to ensure
  audit trail consistency.
- **Query Sessions**: Append-only. FIFO cleanup removes oldest entries when storage quota
  reached, but audit logs referencing them are preserved.
- **Dashboards**: Mutable. Layout auto-saves on every change. Corrupted layout JSON must
  be handled gracefully (fallback to empty dashboard with error toast).
- **Audit Logs**: Append-only, never deleted. Protected from FIFO cleanup.
- **Schema Cache**: Refreshed on demand or on connection profile update. Stale cache is
  acceptable for query generation but should be refreshed before critical operations.
