# Database Driver Interface Contract

**Feature**: Database Driver Fixes and Frontend Backend Separation  
**Date**: 2026-05-19  
**Plan**: [plan.md](../plan.md)

## Overview

This document defines the interface contract for all database drivers in the DataAgent Desktop application. All drivers MUST implement the `Connector` interface and adhere to these contracts.

## Connector Interface

```go
package db

import "database/sql"

// Connector defines the interface for database connectors
type Connector interface {
    // Connect establishes a database connection
    // Parameters:
    //   - host: Host address (empty for SQLite)
    //   - port: Port number (0 triggers default)
    //   - database: Database name or file path
    //   - username: Username (empty for SQLite)
    //   - password: Password (empty for SQLite)
    // Returns:
    //   - *sql.DB: Database connection pool
    //   - error: Connection error with structured message
    Connect(host string, port int, database, username, password string) (*sql.DB, error)
    
    // Dialect returns the SQL dialect identifier
    // Returns: "mysql", "postgres", "sqlserver", or "sqlite"
    Dialect() string
}
```

## Driver Implementations

### MySQL Connector

**Dialect**: `mysql`
**Default Port**: 3306
**Driver Import**: `github.com/go-sql-driver/mysql`
**Connection String Format**: `user:password@tcp(host:port)/dbname?parseTime=true&loc=Local`

```go
type MySQLConnector struct{}

func (c *MySQLConnector) Connect(host string, port int, database, username, password string) (*sql.DB, error)
func (c *MySQLConnector) Dialect() string
```

**Connection Pool Settings**:
- MaxOpenConns: 25
- MaxIdleConns: 25
- ConnMaxLifetime: 5 minutes

**Error Handling**:
- Connection refused → "Unable to connect to MySQL server at {host}:{port}"
- Authentication failed → "MySQL authentication failed for user {username}"
- Database not found → "Database '{database}' does not exist"
- Driver not loaded → "MySQL driver initialization failed"

### PostgreSQL Connector

**Dialect**: `postgres`
**Default Port**: 5432
**Driver Import**: `github.com/lib/pq`
**Connection String Format**: `host={host} port={port} dbname={database} user={username} password={password} sslmode=prefer`

```go
type PostgresConnector struct{}

func (c *PostgresConnector) Connect(host string, port int, database, username, password string) (*sql.DB, error)
func (c *PostgresConnector) Dialect() string
```

**Connection Pool Settings**:
- MaxOpenConns: 25
- MaxIdleConns: 25
- ConnMaxLifetime: 5 minutes

**Error Handling**:
- Connection refused → "Unable to connect to PostgreSQL server at {host}:{port}"
- Authentication failed → "PostgreSQL authentication failed for user {username}"
- Database not found → "Database '{database}' does not exist"
- SSL required → "PostgreSQL server requires SSL connection"

### SQL Server Connector

**Dialect**: `sqlserver`
**Default Port**: 1433
**Driver Import**: `github.com/microsoft/go-mssqldb`
**Connection String Format**: `sqlserver://username:password@host:port?database=database`

```go
type SQLServerConnector struct{}

func (c *SQLServerConnector) Connect(host string, port int, database, username, password string) (*sql.DB, error)
func (c *SQLServerConnector) Dialect() string
```

**Connection Pool Settings**:
- MaxOpenConns: 25
- MaxIdleConns: 25
- ConnMaxLifetime: 5 minutes

**Error Handling**:
- Connection refused → "Unable to connect to SQL Server at {host}:{port}"
- Authentication failed → "SQL Server authentication failed for user {username}"
- Database not found → "Database '{database}' does not exist"
- Instance not found → "SQL Server instance not found at {host}"

### SQLite Connector

**Dialect**: `sqlite`
**Default Port**: N/A (file-based)
**Driver Import**: `modernc.org/sqlite`
**Connection String Format**: `file:{database}?_pragma=foreign_keys(1)`

```go
type SQLiteConnector struct{}

func (c *SQLiteConnector) Connect(host string, port int, database, username, password string) (*sql.DB, error)
func (c *SQLiteConnector) Dialect() string
```

**Connection Pool Settings**:
- MaxOpenConns: 1 (SQLite file locking)
- MaxIdleConns: 1
- ConnMaxLifetime: 1 hour

**Error Handling**:
- File not found → "SQLite database file not found: {database}"
- File not readable → "Unable to read SQLite database file: {database}"
- File locked → "SQLite database is locked by another process"

## Connector Factory

```go
// ConnectorFactory creates connectors by database type
func ConnectorFactory(dbType string) (Connector, error)
```

**Supported Types**:
- `mysql` → MySQLConnector
- `postgres` → PostgresConnector
- `sqlserver` → SQLServerConnector
- `sqlite` → SQLiteConnector

**Error Handling**:
- Unknown type → "unsupported database type: {dbType}"

## Connection Testing

```go
// TestConnection tests a database connection and returns latency
func TestConnection(connector Connector, host string, port int, database, username, password string) (time.Duration, error)
```

**Process**:
1. Call connector.Connect()
2. Call db.PingContext() with 10-second timeout
3. Close connection
4. Return latency or error

**Success Criteria**:
- Ping succeeds within timeout
- Connection closes cleanly

## Query Execution

```go
// Executor provides query execution with safety limits
type Executor struct {
    maxRows int // Default: 10000
}

func NewExecutor() *Executor
func (e *Executor) Execute(db *sql.DB, query string) (*QueryResult, error)
func (e *Executor) InjectLimit(query string) string
```

**Execution Contract**:
1. Query MUST pass through SQL Auditor before execution
2. Result set limited to maxRows (default 10000)
3. Query timeout: 30 seconds
4. All errors returned as structured errors

## Schema Harvesting

```go
// Harvester extracts schema information from databases
type Harvester struct{}

func NewHarvester() *Harvester
func (h *Harvester) Harvest(db *sql.DB, dialect string) ([]SchemaInfo, error)
```

**SchemaInfo Structure**:
```go
type SchemaInfo struct {
    TableName    string
    ColumnName   string
    DataType     string
    Comment      string
    SampleValues []string
}
```

**Dialect-Specific Queries**:
- MySQL: `INFORMATION_SCHEMA.COLUMNS`
- PostgreSQL: `information_schema.columns`
- SQL Server: `INFORMATION_SCHEMA.COLUMNS`
- SQLite: `PRAGMA table_info()`

## Error Codes

| Code | Driver | Description |
|------|--------|-------------|
| 1101 | MySQL | Connection refused |
| 1102 | MySQL | Authentication failed |
| 1103 | MySQL | Database not found |
| 1201 | PostgreSQL | Connection refused |
| 1202 | PostgreSQL | Authentication failed |
| 1203 | PostgreSQL | Database not found |
| 1301 | SQL Server | Connection refused |
| 1302 | SQL Server | Authentication failed |
| 1303 | SQL Server | Database not found |
| 1401 | SQLite | File not found |
| 1402 | SQLite | File not readable |
| 1403 | SQLite | Database locked |

## Mock Driver

The MockDriver MUST be maintained alongside production drivers for UI testing.

```go
type MockDriver struct{}

func NewMockDriver() *MockDriver
func (m *MockDriver) GetSchema() []SchemaInfo
func (m *MockDriver) GetData(tableName string) ([]map[string]interface{}, error)
func (m *MockDriver) GenerateLargeDataset(rows int) error
```

**Mock Data**:
- Schema: `orders` table with `id`, `region`, `sales`, `order_date` columns
- Data: 4 sample rows
- Large dataset generation supported for performance testing

## Testing Requirements

### Unit Tests

Each driver MUST have unit tests covering:
1. Connection string construction
2. Default port handling
3. Dialect identification
4. Error message formatting

### Integration Tests

Each driver MUST have integration tests covering:
1. Connection to real database
2. Query execution
3. Error handling (wrong credentials, wrong host)
4. Resource cleanup (connection close)

### Test Environment

Integration tests use Docker containers:
- MySQL: `mysql:8.0`
- PostgreSQL: `postgres:16`
- SQL Server: `mcr.microsoft.com/mssql/server:2022-latest`
- SQLite: Temporary files (no container needed)

## Version Compatibility

**Driver Versions**:
- go-sql-driver/mysql: v1.8.x
- lib/pq: v1.10.x
- microsoft/go-mssqldb: v1.7.x
- modernc.org/sqlite: v1.29.x

**Go Version**: 1.26+

**database/sql**: Standard library (no version constraint)
