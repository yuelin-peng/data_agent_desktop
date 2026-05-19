# Data Model: Database Driver Fixes and Frontend Backend Separation

**Feature**: Database Driver Fixes and Frontend Backend Separation  
**Date**: 2026-05-19  
**Plan**: [plan.md](plan.md)

## Entity Overview

```
┌─────────────────────────┐     ┌─────────────────────────┐
│  ConnectionProfile      │────▶│  DatabaseConnection     │
└─────────────────────────┘     └─────────────────────────┘
           │                              │
           │                              │
           ▼                              ▼
┌─────────────────────────┐     ┌─────────────────────────┐
│  QuerySession           │◀────│  QueryResult            │
└─────────────────────────┘     └─────────────────────────┘
           │
           │
           ▼
┌─────────────────────────┐
│  AuditLog               │
└─────────────────────────┘
```

## Entities

### ConnectionProfile

Represents a saved database connection configuration.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| ID | string | Yes | Unique identifier (UUID) |
| Name | string | Yes | User-defined display name |
| DbType | string | Yes | Database type: mysql, postgres, sqlserver, sqlite |
| Host | string | Conditional | Host address (not needed for SQLite) |
| Port | int | Conditional | Port number (defaults per driver) |
| DatabaseName | string | Yes | Database name or file path |
| Username | string | Conditional | Username (not needed for SQLite) |
| Password | string | Conditional | Encrypted password (not needed for SQLite) |
| CreatedAt | timestamp | Yes | Creation timestamp |
| UpdatedAt | timestamp | Yes | Last update timestamp |

**Validation Rules**:
- DbType must be one of: mysql, postgres, sqlserver, sqlite
- Host required for all except sqlite
- Port defaults: mysql=3306, postgres=5432, sqlserver=1433, sqlite=0
- DatabaseName required for all types
- SQLite uses DatabaseName as file path

**State Transitions**:
```
Created → Tested → Active → Inactive → Deleted
```

### DatabaseConnection

Represents an active database connection (runtime object, not persisted).

| Field | Type | Description |
|-------|------|-------------|
| ProfileID | string | Reference to ConnectionProfile |
| DB | *sql.DB | database/sql connection pool |
| Dialect | string | SQL dialect identifier |
| ConnectedAt | timestamp | Connection establishment time |
| LastUsedAt | timestamp | Last query execution time |

**Lifecycle**:
- Created by Connector.Connect()
- Managed by connection pool
- Closed when application exits or connection is removed

### QuerySession

Represents a single natural language query execution session.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| SessionID | string | Yes | Unique session identifier |
| ConnectionID | string | Yes | Reference to ConnectionProfile |
| NaturalLanguage | string | Yes | Original user query |
| GeneratedSQL | string | Yes | AI-generated SQL (after audit) |
| Status | string | Yes | pending, executing, completed, failed, blocked |
| StartedAt | timestamp | Yes | Query start time |
| CompletedAt | timestamp | No | Query completion time |
| ExecutionTimeMs | int | No | Actual execution duration |
| RowCount | int | No | Number of rows returned |

**State Transitions**:
```
pending → executing → completed
                    → failed
                    → blocked (by auditor)
```

### QueryResult

Represents the result of a query execution.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| SessionID | string | Yes | Reference to QuerySession |
| Columns | []string | Yes | Column names |
| Rows | [][]interface{} | Yes | Result data (row-major) |
| VisualizationType | string | No | Requested chart type |
| Metadata | ResultMetadata | No | Additional execution metadata |

### ResultMetadata

| Field | Type | Description |
|-------|------|-------------|
| TotalRows | int | Total rows before limit |
| LimitApplied | int | Row limit applied (default 10000) |
| Warnings | []string | Non-fatal warnings |

### AuditLog

Represents a security audit record for query execution.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| ID | string | Yes | Unique audit record ID |
| SessionID | string | Yes | Reference to QuerySession |
| Query | string | Yes | SQL query that was audited |
| Allowed | bool | Yes | Whether query passed audit |
| Reason | string | Conditional | Block reason if not allowed |
| RiskLevel | string | Yes | low, medium, high, critical |
| CheckedAt | timestamp | Yes | Audit timestamp |

### ErrorRecord

Represents a structured error occurrence.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| Code | int | Yes | Machine-readable error code |
| Message | string | Yes | User-friendly error message |
| Detail | string | No | Technical detail for debugging |
| Timestamp | timestamp | Yes | Error occurrence time |
| Severity | string | Yes | info, warning, error, fatal |

## Validation Rules

### ConnectionProfile Validation

1. **DbType must be valid**: One of mysql, postgres, sqlserver, sqlite
2. **Host required for network databases**: mysql, postgres, sqlserver require host
3. **Port must be valid**: 1-65535 for network databases, 0 triggers default
4. **DatabaseName must not be empty**: Required for all types
5. **SQLite path must be valid**: DatabaseName must be valid file path for sqlite
6. **Credentials must not be empty**: Username/password required for network databases

### Query Validation

1. **Natural language must not be empty**: Minimum 1 character
2. **Connection must be active**: ConnectionID must reference active connection
3. **SQL must pass audit**: All queries pass through SQL Auditor before execution
4. **Result size limit**: Maximum 10,000 rows returned (configurable)

## Relationships

- **ConnectionProfile 1:N QuerySession** — One connection can have many query sessions
- **QuerySession 1:1 QueryResult** — Each session produces exactly one result
- **QuerySession 1:N AuditLog** — Each session may generate multiple audit records (if retried)
- **ConnectionProfile 1:1 DatabaseConnection** — One active connection per profile at runtime

## Data Flow

### Connection Flow

```
User Input (Frontend)
    ↓
Wails Binding (internal/app/connection.go)
    ↓
Connection Service (internal/service/db/connector.go)
    ↓
Driver Implementation (mysql.go/postgres.go/sqlserver.go/sqlite.go)
    ↓
Actual Database
```

### Query Flow

```
User Query (Frontend)
    ↓
Wails Binding (internal/app/query.go)
    ↓
Query Service
    ↓
AI Service (generate SQL)
    ↓
SQL Auditor (validate)
    ↓
Executor (execute via driver)
    ↓
Result Formatter
    ↓
Frontend Display
```

## Constraints

1. **No frontend data transformation**: All data processing happens in backend
2. **No credential exposure**: Passwords encrypted at rest, never transmitted to frontend
3. **Read-only default**: All connections default to read-only; write requires explicit privilege
4. **Connection pool limits**: Max 25 open connections per database type
5. **Query timeout**: 30 seconds default query timeout
6. **Result size limit**: 10,000 rows maximum per query

## Type Definitions (Go)

```go
// ConnectionProfileDTO - Data transfer object for connection profiles
type ConnectionProfileDTO struct {
    ID           string `json:"id"`
    Name         string `json:"name"`
    DbType       string `json:"dbType"`
    Host         string `json:"host,omitempty"`
    Port         int    `json:"port,omitempty"`
    DatabaseName string `json:"databaseName"`
    Username     string `json:"username,omitempty"`
    // Password excluded from DTO - handled separately
}

// ConnectionTestResult - Result of connection test
type ConnectionTestResult struct {
    Success   bool   `json:"success"`
    Message   string `json:"message"`
    LatencyMs int64  `json:"latencyMs"`
}

// QueryRequestDTO - Natural language query request
type QueryRequestDTO struct {
    ConnectionID      string `json:"connectionId"`
    NaturalLanguage   string `json:"naturalLanguage"`
    VisualizationType string `json:"visualizationType,omitempty"`
}

// QueryResultDTO - Query execution result
type QueryResultDTO struct {
    SessionID         string          `json:"sessionId"`
    SQL               string          `json:"sql"`
    Status            string          `json:"status"`
    Columns           []string        `json:"columns"`
    Rows              [][]interface{} `json:"rows"`
    VisualizationType string          `json:"visualizationType,omitempty"`
    ExecutionTimeMs   int64           `json:"executionTimeMs"`
}

// ErrorDTO - Structured error response
type ErrorDTO struct {
    Code      int       `json:"code"`
    Message   string    `json:"message"`
    Detail    string    `json:"detail,omitempty"`
    Timestamp time.Time `json:"timestamp"`
    Severity  string    `json:"severity"`
}
```
