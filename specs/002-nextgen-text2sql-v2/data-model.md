# Data Model: NextGen Text2SQL Desktop v2.0.0

## Entity Relationship Diagram

```
[AppConfig] 1───* [LlmProvider]
[AppConfig] 1───* [McpServer]
[AppConfig] 1───* [DbConnection]

[ChatSession] 1───* [ChatMessage]
[ChatMessage] 1───1 [SqlCard] (optional)
[SqlCard] 1───1 [QueryResult] (optional)

[Dashboard] 1───* [Widget]
[Widget] 1───1 [SqlCard] (source query, optional)

[DbConnection] 1───* [SchemaCache]
[DbConnection] 1───* [FieldAlias]
[DbConnection] 1───* [BusinessMetric]
```

## Entities

### AppConfig

Single-row configuration table (key-value store for application settings).

| Field | Type | Description |
|-------|------|-------------|
| key | TEXT PRIMARY KEY | Config key (e.g., `theme`, `default_llm_provider`) |
| value | TEXT | JSON-serialized config value |
| updated_at | INTEGER (timestamp) | Last modification time |

### LlmProvider

Stores configured LLM provider credentials (API keys encrypted via safeStorage).

| Field | Type | Description |
|-------|------|-------------|
| id | TEXT PRIMARY KEY | UUIDv4 |
| name | TEXT | Display name (e.g., "OpenAI GPT-4") |
| provider_type | TEXT | `openai`, `anthropic`, `ollama`, `deepseek`, `custom` |
| api_key_encrypted | BLOB | AES-256 encrypted API key (via safeStorage) |
| base_url | TEXT | Custom base URL for self-hosted providers |
| model_name | TEXT | Model identifier (e.g., `gpt-4`, `claude-3-opus`) |
| temperature | REAL | Sampling temperature (0.0–2.0) |
| is_default | INTEGER (boolean) | Whether this is the active default provider |
| created_at | INTEGER (timestamp) | Creation time |

### McpServer

MCP server configuration and runtime status.

| Field | Type | Description |
|-------|------|-------------|
| id | TEXT PRIMARY KEY | UUIDv4 |
| name | TEXT | Display name |
| transport_type | TEXT | `stdio` or `sse` |
| command | TEXT | For stdio: executable path or command |
| args | TEXT | JSON array of command arguments |
| env | TEXT | JSON object of environment variables |
| sse_url | TEXT | For SSE: server endpoint URL |
| status | TEXT | `connected`, `disconnected`, `error` |
| last_error | TEXT | Most recent error message (if status=error) |
| created_at | INTEGER (timestamp) | Creation time |

### DbConnection

Database connection profiles (credentials encrypted).

| Field | Type | Description |
|-------|------|-------------|
| id | TEXT PRIMARY KEY | UUIDv4 |
| name | TEXT | Display name |
| db_type | TEXT | `mysql`, `postgres`, `sqlserver`, `sqlite` |
| host | TEXT | Server hostname |
| port | INTEGER | Server port |
| database_name | TEXT | Database/catalog name |
| username | TEXT | Connection username |
| password_encrypted | BLOB | AES-256 encrypted password (via safeStorage) |
| created_at | INTEGER (timestamp) | Creation time |
| updated_at | INTEGER (timestamp) | Last modification time |

### SchemaCache

Cached database schema metadata for LLM context injection.

| Field | Type | Description |
|-------|------|-------------|
| id | TEXT PRIMARY KEY | UUIDv4 |
| connection_id | TEXT FK | References DbConnection.id |
| table_name | TEXT | Table name |
| column_name | TEXT | Column name |
| data_type | TEXT | SQL data type |
| comment | TEXT | Column comment/description |
| sample_values | TEXT | JSON array of sample values |
| keywords | TEXT | Searchable keywords (table + column + comment) |
| updated_at | INTEGER (timestamp) | Cache refresh time |

### FieldAlias

Business-friendly aliases for cryptic database column names.

| Field | Type | Description |
|-------|------|-------------|
| id | TEXT PRIMARY KEY | UUIDv4 |
| connection_id | TEXT FK | References DbConnection.id |
| table_name | TEXT | Source table |
| column_name | TEXT | Source column |
| alias | TEXT | Business-friendly display name |
| description | TEXT | Optional description |
| created_at | INTEGER (timestamp) | Creation time |

### BusinessMetric

User-defined business metrics with formulas.

| Field | Type | Description |
|-------|------|-------------|
| id | TEXT PRIMARY KEY | UUIDv4 |
| connection_id | TEXT FK | References DbConnection.id (nullable for global metrics) |
| name | TEXT | Metric display name |
| description | TEXT | Optional description |
| formula | TEXT | Formula expression (e.g., `revenue / orders`) |
| created_at | INTEGER (timestamp) | Creation time |

### ChatSession

A conversational thread.

| Field | Type | Description |
|-------|------|-------------|
| id | TEXT PRIMARY KEY | UUIDv4 |
| title | TEXT | Auto-generated or user-edited session title |
| connection_id | TEXT FK | References DbConnection.id (context DB) |
| llm_provider_id | TEXT FK | References LlmProvider.id |
| created_at | INTEGER (timestamp) | Creation time |
| updated_at | INTEGER (timestamp) | Last message time |

### ChatMessage

Individual message within a chat session.

| Field | Type | Description |
|-------|------|-------------|
| id | TEXT PRIMARY KEY | UUIDv4 |
| session_id | TEXT FK | References ChatSession.id |
| role | TEXT | `user`, `assistant`, `system` |
| content | TEXT | Message text (Markdown for assistant) |
| sql_card_id | TEXT FK | References SqlCard.id (nullable) |
| created_at | INTEGER (timestamp) | Creation time |

### SqlCard

Structured SQL component within a chat message.

| Field | Type | Description |
|-------|------|-------------|
| id | TEXT PRIMARY KEY | UUIDv4 |
| sql | TEXT | Generated SQL statement |
| title | TEXT | Auto-generated title (e.g., "Q1 Revenue by Category") |
| explanation | TEXT | LLM's explanation of the query |
| execution_status | TEXT | `pending`, `success`, `error`, `blocked` |
| execution_time_ms | INTEGER | Query execution duration |
| row_count | INTEGER | Number of rows returned |
| pinned_to_dashboard_id | TEXT FK | References Dashboard.id (nullable) |
| created_at | INTEGER (timestamp) | Creation time |

### QueryResult

Cached result of a SQL execution (for DataGrid replay without re-querying).

| Field | Type | Description |
|-------|------|-------------|
| id | TEXT PRIMARY KEY | UUIDv4 |
| sql_card_id | TEXT FK | References SqlCard.id |
| columns | TEXT | JSON array of column names |
| rows | TEXT | JSON array of row arrays (truncated to 100 rows for cache) |
| created_at | INTEGER (timestamp) | Cache time |

### Dashboard

A named workspace containing widgets.

| Field | Type | Description |
|-------|------|-------------|
| id | TEXT PRIMARY KEY | UUIDv4 |
| name | TEXT | Dashboard display name |
| description | TEXT | Optional description |
| layout_json | TEXT | JSON array of react-grid-layout items (`{i, x, y, w, h}`) |
| created_at | INTEGER (timestamp) | Creation time |
| updated_at | INTEGER (timestamp) | Last modification time |

### Widget

A pinned query result residing on a dashboard.

| Field | Type | Description |
|-------|------|-------------|
| id | TEXT PRIMARY KEY | UUIDv4 |
| dashboard_id | TEXT FK | References Dashboard.id |
| sql_card_id | TEXT FK | References SqlCard.id (source query) |
| title | TEXT | Widget display title |
| view_mode | TEXT | `table`, `bar`, `line`, `pie`, `kpi` |
| position_json | TEXT | `{x, y, w, h}` within the 12-column grid |
| config_json | TEXT | Chart-specific config (axes, colors, aggregations) |
| created_at | INTEGER (timestamp) | Creation time |
| updated_at | INTEGER (timestamp) | Last modification time |

### AuditLog

Security audit trail for all SQL execution.

| Field | Type | Description |
|-------|------|-------------|
| id | TEXT PRIMARY KEY | UUIDv4 |
| sql_card_id | TEXT FK | References SqlCard.id |
| event_type | TEXT | `sql_generated`, `safety_passed`, `safety_blocked`, `executed`, `error` |
| details_json | TEXT | JSON object with event details |
| created_at | INTEGER (timestamp) | Event time |

## Validation Rules

- `LlmProvider.temperature` must be between 0.0 and 2.0 inclusive.
- `McpServer.transport_type` must be either `stdio` or `sse`.
- `SqlCard.sql` must pass the SQL Auditor regex deny-list before execution.
- `Dashboard.layout_json` must be valid react-grid-layout item arrays with no overlapping positions.
- `Widget.view_mode` must be one of: `table`, `bar`, `line`, `pie`, `kpi`.
- `DbConnection.db_type` must be one of: `mysql`, `postgres`, `sqlserver`, `sqlite`.

## State Transitions

### SqlCard Lifecycle

```
[created] ──► [pending] ──► [success]
                  │
                  ├──► [blocked] ──► (auditor rejection)
                  │
                  └──► [error] ──► (execution failure)
```

### McpServer Lifecycle

```
[configured] ──► [disconnected] ──► [connected]
                      │
                      └──► [error] ──► (auto-retry: 1s, 2s, 4s) ──► [disconnected]
```

## Migration from v1.0 (FileDB → SQLite)

On first launch of v2.0:
1. Check for v1.0 data directory (`~/.dataagent/`).
2. If found, read all JSON collections (connections, queries, dashboards, aliases, metrics, documents).
3. Insert into corresponding SQLite tables.
4. Rename v1.0 directory to `~/.dataagent/.backup-v1/` as non-destructive archive.
5. Write `migration_version` flag to AppConfig.
