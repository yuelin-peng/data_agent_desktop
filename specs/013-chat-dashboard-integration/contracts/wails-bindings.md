# Wails Binding Contracts

**Feature**: 013-chat-dashboard-integration  
**Date**: 2026-05-25  
**Spec**: specs/013-chat-dashboard-integration/spec.md

## Chat Session Bindings (`internal/app/chat.go`)

### RenameSession

```go
// RenameSession updates a session's display name
// FR-001
func (c *ChatBindings) RenameSession(id, name string) error
```

**Request**: `id: string, name: string`  
**Response**: `error` (structured: `{code, message, detail}`)  
**Validation**: Name must be non-empty after trimming whitespace

### DeleteSession

```go
// DeleteSession soft-deletes a session
// FR-002
func (c *ChatBindings) DeleteSession(id string) error
```

**Request**: `id: string`  
**Response**: `error`  
**Side Effects**: Sets `deleted_at` timestamp, audit log entry

### GetSessionDraft

```go
// GetSessionDraft retrieves the draft content for a session
// FR-004
func (c *ChatBindings) GetSessionDraft(sessionID string) (string, error)
```

**Request**: `sessionID: string`  
**Response**: `draft: string, error`  
**Note**: Returns empty string if no draft exists

### SaveSessionDraft

```go
// SaveSessionDraft persists draft content for a session
// FR-004
func (c *ChatBindings) SaveSessionDraft(sessionID, draft string) error
```

**Request**: `sessionID: string, draft: string`  
**Response**: `error`  
**Trigger**: Called on window blur and session switch

### CopyMessage

```go
// CopyMessage is a frontend-only operation using browser Clipboard API
// FR-003 — no backend binding required
```

## Dashboard Bindings (`internal/app/dashboard.go`)

### DashboardList

```go
// DashboardList returns all non-deleted dashboards
// FR-005, FR-008
func (a *App) DashboardList() ([]model.DashboardSummaryDTO, error)
```

**Response**: `[]{id, name, description, updatedAt}`

### DashboardCreate

```go
// DashboardCreate creates a new dashboard
// FR-007
func (a *App) DashboardCreate(name, description, connectionID string) (model.DashboardDTO, error)
```

**Request**: `name: string, description: string, connectionID: string`  
**Response**: `DashboardDTO`  
**Validation**: Name unique per connection (auto-discriminator on conflict)

### DashboardGet

```go
// DashboardGet retrieves a dashboard with widgets and inputs
// FR-005
func (a *App) DashboardGet(id string) (model.DashboardDTO, error)
```

**Response**: `DashboardDTO` with `Layout`, `Widgets`, `Inputs`

### DashboardUpdate

```go
// DashboardUpdate updates dashboard metadata and layout
// FR-008
func (a *App) DashboardUpdate(dashboard model.DashboardDTO) (model.DashboardDTO, error)
```

**Request**: `DashboardDTO`  
**Response**: `DashboardDTO`

### DashboardDelete

```go
// DashboardDelete soft-deletes a dashboard and its charts
// FR-008
func (a *App) DashboardDelete(id string) error
```

**Request**: `id: string`  
**Response**: `error`  
**Side Effects**: Sets `deleted_at` on dashboard and all associated charts

### DashboardPinChart

```go
// DashboardPinChart pins a SQL query from a chat message to a dashboard
// FR-005, FR-009, FR-018
func (a *App) DashboardPinChart(messageID, dashboardID, title, chartType string) (model.WidgetDTO, error)
```

**Request**: `messageID: string, dashboardID: string, title: string, chartType: string`  
**Response**: `WidgetDTO`  
**Side Effects**: Validates SQL execution, triggers LLM input extraction (async)

### DashboardUpdateChartType

```go
// DashboardUpdateChartType changes the chart type of a pinned chart
// FR-006
func (a *App) DashboardUpdateChartType(widgetID, chartType string) (model.WidgetDTO, error)
```

**Request**: `widgetID: string, chartType: string`  
**Response**: `WidgetDTO`

### DashboardRefreshChart

```go
// DashboardRefreshChart re-executes SQL and returns fresh data
// FR-017
func (a *App) DashboardRefreshChart(widgetID string) (model.QueryResultDTO, error)
```

**Request**: `widgetID: string`  
**Response**: `QueryResultDTO` (columns, rows, rowCount, durationMs)

### DashboardSetAutoRefresh

```go
// DashboardSetAutoRefresh toggles auto-refresh for a dashboard
// FR-017
func (a *App) DashboardSetAutoRefresh(dashboardID string, enabled bool, intervalSeconds int) error
```

**Request**: `dashboardID: string, enabled: bool, intervalSeconds: int`  
**Response**: `error`  
**Default**: `enabled=false, intervalSeconds=30`

### DashboardAddInput

```go
// DashboardAddInput adds a filter input to a dashboard
// FR-011, FR-014
func (a *App) DashboardAddInput(dashboardID, fieldName, inputType, label string) (model.DashboardInputDTO, error)
```

**Request**: `dashboardID: string, fieldName: string, inputType: string, label: string`  
**Response**: `DashboardInputDTO`

### DashboardRemoveInput

```go
// DashboardRemoveInput removes a filter input
// FR-014
func (a *App) DashboardRemoveInput(inputID string) error
```

**Request**: `inputID: string`  
**Response**: `error`

### DashboardGetInputValues

```go
// DashboardGetInputValues returns distinct values for a dropdown input
// FR-012
func (a *App) DashboardGetInputValues(inputID string) ([]string, error)
```

**Request**: `inputID: string`  
**Response**: `[]string` (distinct values from database)

## LLM Extraction Bindings

### ExtractInputFields

```go
// ExtractInputFields uses LLM to identify candidate input fields from SQL
// FR-009, FR-010
func (a *App) ExtractInputFields(sqlQuery string) ([]model.ExtractedFieldDTO, error)
```

**Request**: `sqlQuery: string`  
**Response**: `[]ExtractedFieldDTO`  
**Timeout**: 5 seconds (non-blocking for pinning flow)

**ExtractedFieldDTO**:
```json
{
  "field": "string",
  "type": "dropdown|date",
  "reason": "string",
  "confidence": "high|medium|low"
}
```
