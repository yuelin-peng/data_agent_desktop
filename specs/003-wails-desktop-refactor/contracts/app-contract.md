# Contract: Application Bindings (Wails Bridge)

**Feature**: Wails Desktop Application Refactor  
**Date**: 2026-05-17  
**Spec**: [spec.md](spec.md)

## Overview

This document defines the contract between the React frontend and the Go backend via Wails v3 bindings. All methods are exposed through the `App` struct in `internal/app/app.go` and are callable from the frontend using `window.go.main.App.MethodName(...)`.

## Error Handling Contract

All binding methods MUST return errors in the following structured JSON format:

```json
{
  "code": 400,
  "message": "Human-readable error message",
  "detail": "Optional technical details for debugging"
}
```

The frontend MUST handle this format consistently and translate technical messages into business-friendly language per Constitution Principle II.

---

## System Bindings

**File**: `internal/app/system.go`

### `GetVersion() → string`

Returns the current application version.

**Response**: Semantic version string (e.g., `"1.2.3"`).

### `GetPlatformInfo() → PlatformInfo`

Returns platform-specific information.

**Response**:
```json
{
  "os": "darwin",
  "arch": "arm64",
  "version": "14.0"
}
```

### `OpenExternalURL(url string) → error`

Opens a URL in the system's default browser.

**Parameters**:
- `url` (string): The URL to open.

---

## Connection Bindings

**File**: `internal/app/connection.go`

### `ListConnections() → []ConnectionProfile`

Returns all configured database connections.

**Response**: Array of `ConnectionProfile` objects.

### `GetConnection(id string) → ConnectionProfile`

Returns a single connection profile by ID.

**Parameters**:
- `id` (string): Connection UUID.

### `SaveConnection(profile ConnectionProfile) → ConnectionProfile`

Creates or updates a database connection profile.

**Parameters**:
- `profile` (ConnectionProfile): Connection configuration.

**Validation**:
- `name` must be non-empty.
- `driverType` must be supported.
- Credentials must be encrypted before storage.

### `DeleteConnection(id string) → error`

Removes a connection profile.

**Parameters**:
- `id` (string): Connection UUID.

### `TestConnection(id string) → ConnectionTestResult`

Tests connectivity to a database.

**Parameters**:
- `id` (string): Connection UUID.

**Response**:
```json
{
  "success": true,
  "latencyMs": 45,
  "error": ""
}
```

---

## Query Bindings

**File**: `internal/app/query.go`

### `GenerateSQL(connectionId string, question string) → GeneratedQuery`

Generates SQL from natural language using the configured LLM.

**Parameters**:
- `connectionId` (string): Target database connection UUID.
- `question` (string): Natural language question.

**Response**: `GeneratedQuery` object with generated SQL.

**Error Cases**:
- LLM provider unreachable.
- Connection not found.
- Generation timeout.

### `ExecuteSQL(queryId string) → QueryExecution`

Executes a generated SQL query against the target database.

**Parameters**:
- `queryId` (string): Generated query UUID.

**Response**: `QueryExecution` object with results.

**Security**: All SQL MUST pass through `internal/auditor` before execution.

### `GetQueryHistory(connectionId string) → []GeneratedQuery`

Returns query history for a connection.

**Parameters**:
- `connectionId` (string): Connection UUID (optional; empty returns all).

---

## Dashboard Bindings

**File**: `internal/app/dashboard.go`

### `ListDashboards() → []Dashboard`

Returns all dashboards.

### `GetDashboard(id string) → Dashboard`

Returns a dashboard with all its widgets.

### `CreateDashboard(name string) → Dashboard`

Creates a new empty dashboard.

### `UpdateDashboard(dashboard Dashboard) → Dashboard`

Updates dashboard metadata and layout.

### `DeleteDashboard(id string) → error`

Deletes a dashboard and all associated widgets.

### `AddWidget(dashboardId string, widget Widget) → Widget`

Adds a widget to a dashboard.

### `UpdateWidget(widget Widget) → Widget`

Updates widget properties and position.

### `DeleteWidget(dashboardId string, widgetId string) → error`

Removes a widget from a dashboard.

---

## Export Bindings

**File**: `internal/app/export.go`

### `ExportWidgetAsImage(widgetId string, format string, options ExportOptions) → string`

Exports a widget as an image file.

**Parameters**:
- `widgetId` (string): Widget UUID.
- `format` (string): Image format ("png", "jpeg").
- `options` (ExportOptions): Styling and capture options.

**Response**: File path to the exported image.

### `ExportDashboardAsImage(dashboardId string, format string, options ExportOptions) → string`

Exports an entire dashboard as an image.

### `ExportDashboardAsJSON(dashboardId string) → string`

Exports a dashboard configuration as JSON.

**Response**: File path to the exported JSON file.

---

## Knowledge Base Bindings

**File**: `internal/app/knowledge.go`

### `ListDocuments() → []KnowledgeDocument`

Returns all indexed knowledge documents.

### `GetDocument(id string) → KnowledgeDocument`

Returns a single document.

### `SaveDocument(doc KnowledgeDocument) → KnowledgeDocument`

Creates or updates a knowledge document.

### `DeleteDocument(id string) → error`

Removes a document from the index.

### `SearchDocuments(query string) → []KnowledgeDocument`

Searches knowledge documents by content or aliases.

---

## Event Bindings

**File**: `internal/app/events.go`

### `On(event string, callback function) → function`

Subscribes to backend events.

**Events**:
- `query:generated` — Emitted when SQL generation completes.
- `query:executed` — Emitted when query execution completes.
- `connection:changed` — Emitted when connection list changes.
- `dashboard:updated` — Emitted when dashboard layout changes.

### `Emit(event string, data any) → error`

Emits an event from the frontend to the backend.

---

## Type Definitions

### ConnectionProfile

```go
type ConnectionProfile struct {
  ID               string `json:"id"`
  Name             string `json:"name"`
  DriverType       string `json:"driverType"`
  Host             string `json:"host"`
  Port             int    `json:"port"`
  Database         string `json:"database"`
  Username         string `json:"username"`
  Password         string `json:"password"`
  ConnectionString string `json:"connectionString"`
  SSLMode          string `json:"sslMode"`
  IsActive         bool   `json:"isActive"`
  CreatedAt        string `json:"createdAt"`
  UpdatedAt        string `json:"updatedAt"`
}
```

### GeneratedQuery

```go
type GeneratedQuery struct {
  ID                string `json:"id"`
  ConnectionID      string `json:"connectionId"`
  NaturalLanguage   string `json:"naturalLanguage"`
  GeneratedSQL      string `json:"generatedSQL"`
  IsPinned          bool   `json:"isPinned"`
  PinnedToDashboard string `json:"pinnedToDashboard"`
  CreatedAt         string `json:"createdAt"`
}
```

### QueryExecution

```go
type QueryExecution struct {
  ID              string          `json:"id"`
  QueryID         string          `json:"queryId"`
  Status          string          `json:"status"`
  ResultSet       []map[string]any `json:"resultSet"`
  RowCount        int             `json:"rowCount"`
  ExecutionTimeMs int             `json:"executionTimeMs"`
  ErrorMessage    string          `json:"errorMessage"`
  ExecutedAt      string          `json:"executedAt"`
}
```

### Dashboard

```go
type Dashboard struct {
  ID        string    `json:"id"`
  Name      string    `json:"name"`
  Layout    Layout    `json:"layout"`
  IsDefault bool      `json:"isDefault"`
  CreatedAt string    `json:"createdAt"`
  UpdatedAt string    `json:"updatedAt"`
}
```

### Widget

```go
type Widget struct {
  ID          string      `json:"id"`
  DashboardID string      `json:"dashboardId"`
  QueryID     string      `json:"queryId"`
  Title       string      `json:"title"`
  ViewMode    string      `json:"viewMode"`
  Position    Position    `json:"position"`
  ChartConfig ChartConfig `json:"chartConfig"`
  CreatedAt   string      `json:"createdAt"`
  UpdatedAt   string      `json:"updatedAt"`
}
```

### Position

```go
type Position struct {
  X int `json:"x"`
  Y int `json:"y"`
  W int `json:"w"`
  H int `json:"h"`
}
```
