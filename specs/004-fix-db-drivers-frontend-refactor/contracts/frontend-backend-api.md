# Frontend-Backend API Contract

**Feature**: Database Driver Fixes and Frontend Backend Separation  
**Date**: 2026-05-19  
**Plan**: [plan.md](../plan.md)

## Overview

This document defines the contract between the React frontend and the Go backend via Wails v3 runtime bindings. All frontend-backend communication MUST go through these defined interfaces.

## Connection Management API

### ConnectionList

Returns all saved database connection profiles.

**Frontend → Backend**:
```typescript
// No parameters
```

**Backend → Frontend**:
```typescript
interface ConnectionProfileDTO {
  id: string;
  name: string;
  dbType: 'mysql' | 'postgres' | 'sqlserver' | 'sqlite';
  host?: string;
  port?: number;
  databaseName: string;
  username?: string;
}

// Returns: ConnectionProfileDTO[]
```

**Errors**:
- `1001`: Failed to load connections from repository

### ConnectionCreate

Creates a new connection profile.

**Frontend → Backend**:
```typescript
interface ConnectionCreateRequest {
  name: string;
  dbType: 'mysql' | 'postgres' | 'sqlserver' | 'sqlite';
  host?: string;
  port?: number;
  databaseName: string;
  username?: string;
  password?: string;
}
```

**Backend → Frontend**:
```typescript
// Returns: ConnectionProfileDTO (created profile with generated ID)
```

**Validation**:
- Name must not be empty (max 100 chars)
- DbType must be one of supported types
- Host required for mysql, postgres, sqlserver
- DatabaseName required for all types
- Port must be 1-65535 if provided

**Errors**:
- `1002`: Invalid connection parameters
- `1003`: Failed to encrypt credentials
- `1004`: Failed to save connection

### ConnectionTest

Tests a database connection without saving.

**Frontend → Backend**:
```typescript
interface ConnectionTestRequest {
  dbType: 'mysql' | 'postgres' | 'sqlserver' | 'sqlite';
  host?: string;
  port?: number;
  databaseName: string;
  username?: string;
  password?: string;
}
```

**Backend → Frontend**:
```typescript
interface ConnectionTestResult {
  success: boolean;
  message: string;
  latencyMs: number;
}
```

**Errors**:
- `1005`: Connection failed (includes detail from driver)

### ConnectionDelete

Removes a saved connection profile.

**Frontend → Backend**:
```typescript
// Parameter: id: string
```

**Backend → Frontend**:
```typescript
// Returns: void (no response on success)
```

**Errors**:
- `1006`: Connection not found
- `1007`: Failed to delete connection

### ConnectionGetSchema

Retrieves cached schema for a connection.

**Frontend → Backend**:
```typescript
// Parameter: id: string
```

**Backend → Frontend**:
```typescript
interface SchemaInfo {
  tableName: string;
  columnName: string;
  dataType: string;
  comment?: string;
}

// Returns: SchemaInfo[]
```

**Errors**:
- `1008`: Schema not available for connection

## Query Execution API

### QueryExecute

Executes a natural language query.

**Frontend → Backend**:
```typescript
interface QueryRequestDTO {
  connectionId: string;
  naturalLanguage: string;
  visualizationType?: 'table' | 'bar' | 'line' | 'pie' | 'kpi';
}
```

**Backend → Frontend**:
```typescript
interface QueryResultDTO {
  sessionId: string;
  sql: string;
  status: 'success' | 'failed' | 'blocked';
  columns: string[];
  rows: any[][];
  visualizationType?: string;
  executionTimeMs: number;
}
```

**Process**:
1. Validate connection is active
2. Generate SQL via AI service
3. Audit SQL via SQL Auditor
4. Execute SQL via database driver
5. Format and return results

**Errors**:
- `2001`: Connection not active
- `2002`: Query generation failed
- `2003`: Query blocked by auditor (includes reason)
- `2004`: Query execution failed
- `2005`: Result size exceeds limit

### QueryReExecute

Re-executes a previously saved query.

**Frontend → Backend**:
```typescript
// Parameter: sessionId: string
```

**Backend → Frontend**:
```typescript
// Returns: QueryResultDTO
```

**Errors**:
- `2006`: Session not found

### QueryHistoryList

Returns query history for a connection.

**Frontend → Backend**:
```typescript
interface QueryHistoryRequest {
  connectionId: string;
  limit?: number; // default 50, max 100
}
```

**Backend → Frontend**:
```typescript
interface QuerySessionSummaryDTO {
  sessionId: string;
  naturalLanguage: string;
  status: string;
  executedAt: string; // ISO 8601
  executionTimeMs: number;
}

// Returns: QuerySessionSummaryDTO[]
```

**Errors**:
- `2007`: Invalid limit parameter

## Dashboard API

### DashboardList

Returns all saved dashboards.

**Frontend → Backend**:
```typescript
// No parameters
```

**Backend → Frontend**:
```typescript
interface DashboardDTO {
  id: string;
  name: string;
  description?: string;
  widgetCount: number;
  updatedAt: string;
}

// Returns: DashboardDTO[]
```

### DashboardGet

Returns a dashboard with full widget details.

**Frontend → Backend**:
```typescript
// Parameter: id: string
```

**Backend → Frontend**:
```typescript
interface WidgetDTO {
  id: string;
  type: string;
  title: string;
  querySessionId?: string;
  position: { x: number; y: number; w: number; h: number };
  config: Record<string, any>;
}

interface DashboardDetailDTO {
  id: string;
  name: string;
  description?: string;
  layout: any[];
  widgets: WidgetDTO[];
  updatedAt: string;
}

// Returns: DashboardDetailDTO
```

### DashboardSave

Creates or updates a dashboard.

**Frontend → Backend**:
```typescript
interface DashboardSaveRequest {
  id?: string; // omit for create
  name: string;
  description?: string;
  layout: any[];
  widgets: WidgetDTO[];
}
```

**Backend → Frontend**:
```typescript
// Returns: DashboardDTO (saved dashboard)
```

**Errors**:
- `3001`: Invalid dashboard data
- `3002`: Dashboard name already exists

## Export API

### ExportExecute

Exports query results to a file.

**Frontend → Backend**:
```typescript
interface ExportRequest {
  sessionId: string;
  format: 'png' | 'svg' | 'pdf' | 'csv' | 'xlsx';
  options?: Record<string, any>;
}
```

**Backend → Frontend**:
```typescript
interface ExportResult {
  filePath: string;
  format: string;
  sizeBytes: number;
}
```

**Errors**:
- `4001`: Session not found
- `4002`: Export format not supported
- `4003`: Export generation failed

## Error Handling Contract

All errors returned from backend follow this structure:

```typescript
interface ErrorDTO {
  code: number;
  message: string;
  detail?: string;
  timestamp: string; // ISO 8601
  severity: 'info' | 'warning' | 'error' | 'fatal';
}
```

**Error Code Ranges**:
- `1000-1999`: Connection management errors
- `2000-2999`: Query execution errors
- `3000-3999`: Dashboard errors
- `4000-4999`: Export errors
- `5000-5999`: System errors

**Frontend Error Handling**:
1. Display `message` to user (business-friendly)
2. Log `detail` to console for debugging
3. Use `code` for analytics and error tracking
4. Use `severity` to determine UI treatment (color, icon, auto-dismiss)

## Event Contract

### Backend → Frontend Events

```typescript
// Query execution progress
interface QueryProgressEvent {
  sessionId: string;
  stage: 'generating' | 'auditing' | 'executing' | 'formatting';
  progress: number; // 0-100
  message: string;
}

// Connection status change
interface ConnectionStatusEvent {
  connectionId: string;
  status: 'connected' | 'disconnected' | 'error';
  message?: string;
}
```

## Security Contract

1. **No credentials in responses**: Passwords never returned in any API response
2. **Input validation**: All inputs validated on backend before processing
3. **SQL injection prevention**: All queries pass through SQL Auditor
4. **Read-only default**: Connections default to read-only; write requires explicit configuration

## Versioning

**API Version**: 1.0.0  
**Compatibility**: All changes must maintain backward compatibility or bump major version
