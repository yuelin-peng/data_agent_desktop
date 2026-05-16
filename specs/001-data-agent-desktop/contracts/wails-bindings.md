# Wails Binding Contract

**Date**: 2026-05-16
**Feature**: DataAgent-Desktop

## Overview

This document defines the contract between the React frontend and Go backend via Wails v3
runtime bindings. All methods are exposed through `internal/app/app.go` and must remain
thin bridges — no business logic is permitted in this layer per the Dual-Core Isolation
principle.

## Error Handling Contract

All binding methods return errors in a structured JSON format:

```json
{
  "code": 400,
  "message": "Business-friendly error description",
  "detail": "Optional technical detail for debugging"
}
```

The frontend MUST intercept all errors and display only `message` to the user.

---

## Binding Methods

### Connection Management

#### `ConnectionList() → []ConnectionProfileDTO`

Returns all saved database connections.

**Frontend usage**: Settings page, connection selector dropdown.

#### `ConnectionCreate(profile ConnectionProfileDTO) → ConnectionProfileDTO`

Creates a new connection profile. Credentials are encrypted and stored in OS keyring.

**Validation**: `db_type` must be one of `mysql`, `postgres`, `sqlserver`, `sqlite`.

#### `ConnectionTest(profile ConnectionProfileDTO) → ConnectionTestResult`

Tests connectivity to a database without saving the profile.

**Returns**: `{ success: bool, message: string, latencyMs: number }`

#### `ConnectionDelete(id string) → error`

Removes a connection profile and its associated keyring entry.

#### `ConnectionGetSchema(id string) → SchemaSummaryDTO`

Retrieves cached schema metadata for the connection.

**Returns**: `{ tables: TableInfo[], lastUpdated: string }`

---

### Query Execution

#### `QueryExecute(request QueryRequestDTO) → QueryResultDTO`

Executes a natural language query end-to-end.

**Request**:
```json
{
  "connectionId": "uuid",
  "naturalLanguage": "Show sales trend by region",
  "visualizationType": "line"
}
```

**Response**:
```json
{
  "sessionId": "uuid",
  "sql": "SELECT ...",
  "status": "success",
  "columns": ["region", "sales"],
  "rows": [["North", 150000], ["South", 120000]],
  "visualizationType": "line",
  "executionTimeMs": 2450
}
```

**Error cases**:
- LLM unavailable → code 503, message "AI service is currently unavailable. Please try again later."
- Safety blocked → code 403, message "This query was blocked for security reasons."
- Connection lost → code 502, message "Database connection was lost. Please check your connection."
- Schema mismatch → code 400, message "We couldn't understand that question for this database. Try rephrasing it."

#### `QueryReExecute(sessionId string) → QueryResultDTO`

Re-executes a previously saved query using its cached SQL.

#### `QueryHistoryList(connectionId string, limit int) → []QuerySessionSummaryDTO`

Returns recent query history for a connection.

---

### Dashboard Management

#### `DashboardList() → []DashboardSummaryDTO`

Returns all saved dashboards.

#### `DashboardCreate(name string, description string) → DashboardDTO`

Creates a new empty dashboard.

#### `DashboardGet(id string) → DashboardDTO`

Retrieves a dashboard with all widgets and layout.

#### `DashboardUpdate(dashboard DashboardDTO) → DashboardDTO`

Updates dashboard name, description, and layout.

**Auto-save trigger**: Frontend calls this automatically on every layout change.

#### `DashboardDelete(id string) → error`

Permanently deletes a dashboard.

#### `DashboardAddWidget(dashboardId string, widget WidgetDTO) → DashboardDTO`

Adds a new widget to a dashboard.

#### `DashboardRemoveWidget(dashboardId string, widgetId string) → DashboardDTO`

Removes a widget from a dashboard.

---

### Knowledge Base

#### `MetricList(connectionId string) → []BusinessMetricDTO`

Returns all custom metrics for a connection.

#### `MetricCreate(metric BusinessMetricDTO) → BusinessMetricDTO`

Creates a new business metric.

#### `MetricDelete(id string) → error`

Deletes a business metric.

#### `AliasList(connectionId string) → []FieldAliasDTO`

Returns all field aliases for a connection.

#### `AliasCreate(alias FieldAliasDTO) → FieldAliasDTO`

Creates a new field alias.

#### `AliasDelete(id string) → error`

Deletes a field alias.

#### `KnowledgeDocumentUpload(filename string, content string) → KnowledgeDocumentDTO`

Uploads a business rule document.

#### `KnowledgeDocumentList() → []KnowledgeDocumentSummaryDTO`

Returns all uploaded documents.

#### `KnowledgeDocumentDelete(id string) → error`

Deletes a document and its chunks.

---

### Export

#### `ExportChartAsImage(sessionId string, format string) → ExportResultDTO`

Exports a query result visualization as an image.

**Parameters**: `format` must be `png` or `svg`.

**Returns**: `{ filePath: string, fileSizeBytes: number }`

#### `ExportDashboardAsPDF(dashboardId string) → ExportResultDTO`

Exports a dashboard as a PDF report.

**Returns**: `{ filePath: string, fileSizeBytes: number }`

---

### System

#### `SystemStatus() → SystemStatusDTO`

Returns current system health and configuration.

**Returns**:
```json
{
  "version": "1.0.0",
  "llmConnected": true,
  "storageUsedBytes": 45234120,
  "storageQuotaBytes": 1073741824,
  "platform": "darwin/arm64"
}
```

#### `SystemGetConfig(key string) → string`

Retrieves an application configuration value.

#### `SystemSetConfig(key string, value string) → error`

Sets an application configuration value.

#### `SystemPurgeCache(connectionId string) → error`

Manually refreshes schema cache for a connection.

---

## Event Bindings (Frontend → Backend → Frontend)

Wails v3 supports event publishing for real-time updates:

- `query:progress` — Emitted during long-running queries with status updates.
- `dashboard:auto-saved` — Emitted after successful dashboard auto-save.
- `storage:quota-warning` — Emitted when local storage exceeds 80% of quota.

## Type Definitions (TypeScript)

```typescript
interface ConnectionProfileDTO {
  id?: string;
  name: string;
  dbType: 'mysql' | 'postgres' | 'sqlserver' | 'sqlite';
  host?: string;
  port?: number;
  databaseName?: string;
  username?: string;
  password?: string; // Only provided during creation/test
}

interface QueryRequestDTO {
  connectionId: string;
  naturalLanguage: string;
  visualizationType?: string;
}

interface QueryResultDTO {
  sessionId: string;
  sql: string;
  status: 'pending' | 'success' | 'error' | 'blocked';
  columns: string[];
  rows: any[][];
  visualizationType?: string;
  executionTimeMs: number;
}

interface DashboardDTO {
  id?: string;
  name: string;
  description?: string;
  layout: LayoutItem[];
  widgets: WidgetDTO[];
}

interface WidgetDTO {
  id?: string;
  querySessionId: string;
  widgetType: string;
  title: string;
  config: Record<string, any>;
  position: { x: number; y: number; w: number; h: number };
}

interface BusinessMetricDTO {
  id?: string;
  name: string;
  description?: string;
  formula: string;
  connectionId?: string;
}

interface FieldAliasDTO {
  id?: string;
  connectionId: string;
  tableName: string;
  columnName: string;
  alias: string;
  description?: string;
}
```
