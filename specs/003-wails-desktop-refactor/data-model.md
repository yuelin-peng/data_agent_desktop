# Data Model: Wails Desktop Application Refactor

**Feature**: Wails Desktop Application Refactor  
**Date**: 2026-05-17  
**Spec**: [spec.md](spec.md)

## Entity Relationship Diagram

```
+------------------+       +-----------------------+
| ApplicationConfig|       | DatabaseConnection    |
+------------------+       +-----------------------+
| id               |       | id                    |
| theme            |       | name                  |
| windowWidth      |       | driverType            |
| windowHeight     |       | host                  |
| sidebarCollapsed |       | port                  |
| defaultLLM       |       | database              |
| createdAt        |       | username              |
| updatedAt        |       | password (encrypted)  |
+------------------+       | connectionString      |
                           | sslMode               |
                           | isActive              |
                           | createdAt             |
                           +-----------------------+
                                    |
                                    | 1:N
                                    v
+------------------+       +-----------------------+
| GeneratedQuery   |<------| QueryExecution        |
+------------------+       +-----------------------+
| id               |       | id                    |
| connectionId     |------>| queryId               |
| naturalLanguage  |       | status                |
| generatedSQL     |       | resultSet (JSON)      |
| isPinned         |       | rowCount              |
| pinnedToDashboard|       | executionTimeMs       |
| createdAt        |       | executedAt            |
+------------------+       +-----------------------+
        |                           |
        | 1:1                       | 1:N
        v                           v
+------------------+       +-----------------------+
| Dashboard        |<------| Widget                |
+------------------+       +-----------------------+
| id               |       | id                    |
| name             |       | dashboardId           |
| layout (JSON)    |       | queryId               |
| isDefault        |       | title                 |
| createdAt        |       | viewMode              |
| updatedAt        |       | position (x, y, w, h) |
+------------------+       | chartConfig (JSON)    |
                           | createdAt             |
                           | updatedAt             |
                           +-----------------------+

+------------------+       +-----------------------+
| AuditLog         |       | KnowledgeDocument     |
+------------------+       +-----------------------+
| id               |       | id                    |
| eventType        |       | title                 |
| severity         |       | content               |
| sqlQuery         |       | chunks[]              |
| userAction       |       | aliases[]             |
| details (JSON)   |       | tags[]                |
| createdAt        |       | createdAt             |
+------------------+       | updatedAt             |
                           +-----------------------+
```

## Entities

### ApplicationConfiguration

Represents desktop application settings persisted locally.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| id | string | Yes | Unique identifier (singleton, typically "default") |
| theme | string | No | UI theme preference ("light", "dark", "system") |
| windowWidth | int | No | Last known window width in pixels |
| windowHeight | int | No | Last known window height in pixels |
| sidebarCollapsed | bool | No | Whether sidebar is collapsed on startup |
| defaultLLM | string | No | Identifier of default LLM provider |
| createdAt | timestamp | Yes | Creation timestamp |
| updatedAt | timestamp | Yes | Last update timestamp |

**Validation Rules**:
- `windowWidth` and `windowHeight` must be >= 1024x768 (minimum window size).
- `theme` must be one of the allowed enum values.

---

### DatabaseConnectionProfile

Represents a configured database endpoint.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| id | string | Yes | UUID unique identifier |
| name | string | Yes | Human-readable connection name |
| driverType | string | Yes | Database driver ("mysql", "postgres", "sqlserver", "sqlite") |
| host | string | Conditional | Hostname or IP (required for network drivers) |
| port | int | Conditional | Port number (required for network drivers) |
| database | string | Yes | Database name or file path |
| username | string | Conditional | Username (required for authenticated connections) |
| password | string | Conditional | Encrypted password (required for authenticated connections) |
| connectionString | string | No | Optional raw connection string override |
| sslMode | string | No | SSL mode ("disable", "require", "verify-ca", "verify-full") |
| isActive | bool | Yes | Whether this connection is currently active |
| createdAt | timestamp | Yes | Creation timestamp |
| updatedAt | timestamp | Yes | Last update timestamp |

**Validation Rules**:
- `driverType` must be a supported driver.
- `host` + `port` OR `connectionString` must be provided for network drivers.
- `password` must be encrypted at rest using OS-native secure storage.

---

### GeneratedQuery

Represents a natural-language-to-SQL translation.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| id | string | Yes | UUID unique identifier |
| connectionId | string | Yes | Reference to DatabaseConnectionProfile |
| naturalLanguage | string | Yes | Original user question |
| generatedSQL | string | Yes | AI-generated SQL statement |
| isPinned | bool | Yes | Whether query is pinned to a dashboard |
| pinnedToDashboard | string | No | Dashboard ID if pinned |
| createdAt | timestamp | Yes | Creation timestamp |

**Validation Rules**:
- `generatedSQL` must not be empty after generation.
- `connectionId` must reference an existing connection profile.

---

### QueryExecution

Represents a single execution of a generated query.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| id | string | Yes | UUID unique identifier |
| queryId | string | Yes | Reference to GeneratedQuery |
| status | string | Yes | Execution status ("pending", "running", "success", "error") |
| resultSet | JSON | No | Query results as JSON array of objects |
| rowCount | int | No | Number of rows returned |
| executionTimeMs | int | No | Query execution duration in milliseconds |
| errorMessage | string | No | Error message if status is "error" |
| executedAt | timestamp | Yes | Execution timestamp |

**Validation Rules**:
- `status` transitions: pending → running → (success | error).
- `resultSet` is required when `status` is "success".
- `errorMessage` is required when `status` is "error".

---

### Dashboard

Represents a named workspace containing widgets.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| id | string | Yes | UUID unique identifier |
| name | string | Yes | Dashboard display name |
| layout | JSON | Yes | Grid layout configuration (12-column grid positions) |
| isDefault | bool | No | Whether this is the default dashboard on startup |
| createdAt | timestamp | Yes | Creation timestamp |
| updatedAt | timestamp | Yes | Last update timestamp |

**Validation Rules**:
- `name` must be non-empty and unique.
- `layout` must be valid JSON conforming to the 12-column grid schema.

---

### Widget

Represents a visual data component on a dashboard.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| id | string | Yes | UUID unique identifier |
| dashboardId | string | Yes | Reference to Dashboard |
| queryId | string | Yes | Reference to GeneratedQuery |
| title | string | Yes | Widget display title |
| viewMode | string | Yes | Visualization type ("table", "bar", "line", "pie", "kpi") |
| position | JSON | Yes | Grid position {x, y, w, h} |
| chartConfig | JSON | No | Chart-specific configuration (axes, colors, aggregation) |
| createdAt | timestamp | Yes | Creation timestamp |
| updatedAt | timestamp | Yes | Last update timestamp |

**Validation Rules**:
- `viewMode` must be one of the allowed visualization types.
- `position` must fit within the 12-column grid (x + w <= 12).
- `dashboardId` and `queryId` must reference existing entities.

---

### AuditLog

Represents a record of security-relevant events.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| id | string | Yes | UUID unique identifier |
| eventType | string | Yes | Event category ("query_executed", "blocked_command", "login", "config_change") |
| severity | string | Yes | Severity level ("info", "warning", "critical") |
| sqlQuery | string | No | SQL query involved in the event |
| userAction | string | No | Human-readable description of the action |
| details | JSON | No | Additional structured event data |
| createdAt | timestamp | Yes | Event timestamp |

**Validation Rules**:
- `severity` must be one of the allowed levels.
- `eventType` must be a known event category.

---

### KnowledgeDocument

Represents an indexed piece of business knowledge.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| id | string | Yes | UUID unique identifier |
| title | string | Yes | Document title |
| content | string | Yes | Full document content |
| chunks | string[] | No | Text chunks for indexing |
| aliases | string[] | No | Business terminology aliases |
| tags | string[] | No | Classification tags |
| createdAt | timestamp | Yes | Creation timestamp |
| updatedAt | timestamp | Yes | Last update timestamp |

**Validation Rules**:
- `title` and `content` must be non-empty.
- `chunks` are auto-generated from `content` during indexing.

## Relationships

| Source Entity | Relationship | Target Entity | Cardinality | Description |
|---------------|--------------|---------------|-------------|-------------|
| DatabaseConnectionProfile | has many | GeneratedQuery | 1:N | One connection can have many generated queries |
| GeneratedQuery | has many | QueryExecution | 1:N | One query can have many execution records |
| Dashboard | contains | Widget | 1:N | One dashboard contains many widgets |
| Widget | references | GeneratedQuery | N:1 | Many widgets can reference the same query |
| GeneratedQuery | optionally pinned to | Dashboard | N:1 | A query can be pinned to one dashboard |

## State Transitions

### QueryExecution Lifecycle

```
[Created] → pending → running → success
                              → error
```

- **pending**: Execution request received, awaiting resource allocation.
- **running**: Query is actively executing against the database.
- **success**: Query completed successfully; resultSet populated.
- **error**: Query failed; errorMessage populated.

### GeneratedQuery Lifecycle

```
[Created] → generated → (pinned) → [Archived]
```

- **generated**: SQL has been generated by the AI service.
- **pinned**: User has pinned the query to a dashboard (optional transition).
- **archived**: Query removed from active list but retained in history.

## Data Volume Assumptions

- **ApplicationConfiguration**: 1 record (singleton).
- **DatabaseConnectionProfile**: 1-50 records per user.
- **GeneratedQuery**: 100-10,000 records per user (query history).
- **QueryExecution**: 1-10 executions per query (execution history).
- **Dashboard**: 1-20 per user.
- **Widget**: 1-50 per dashboard.
- **AuditLog**: 1,000-100,000 records (rotated/archived periodically).
- **KnowledgeDocument**: 10-1,000 documents per deployment.

All data is stored locally in JSON files or SQLite; no remote database is required for application metadata.
