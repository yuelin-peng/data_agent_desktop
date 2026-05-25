# Wails Bindings Contract: Optimize UI and Storage

**Feature**: Optimize UI and Storage  
**Date**: 2026-05-24  
**Plan**: [plan.md](plan.md)

## Overview

This document defines the Wails binding methods exposed by the Go backend to the React frontend for the Optimize UI and Storage feature.

All methods follow the existing error format:
```json
{
  "code": 0,
  "message": "Success",
  "detail": ""
}
```

## Chat Session Bindings

### `ChatSessionBindings`

**Location**: `internal/app/chat.go`

#### `ListSessionGroups() ([]SessionGroupDTO, error)`

Returns all chat sessions grouped by database connection, sorted by connection name.

**Response**:
```typescript
interface SessionGroupDTO {
  connectionId: string
  connectionName: string
  sessions: ChatSessionDTO[]
}

interface ChatSessionDTO {
  id: string
  connectionId: string
  name: string
  createdAt: string  // ISO 8601
  updatedAt: string  // ISO 8601
  messageCount: number
}
```

#### `SearchSessions(query string) ([]ChatSessionDTO, error)`

Searches sessions by name. Returns flat list sorted alphabetically by name.

**Parameters**:
- `query`: Search string (case-insensitive substring match)

#### `CreateSession(connectionId string, name string) (*ChatSessionDTO, error)`

Creates a new chat session.

**Parameters**:
- `connectionId`: UUID of the database connection
- `name`: Optional initial name (empty string triggers auto-naming)

#### `GetSession(id string) (*ChatSessionDTO, error)`

Returns a single session by ID.

#### `UpdateSessionName(id string, name string) (*ChatSessionDTO, error)`

Updates the display name of a session.

#### `DeleteSession(id string) error`

Soft-deletes a session (hides from UI but retains data).

#### `GetSessionMessages(sessionId string, limit int, offset int) ([]ChatMessageDTO, error)`

Returns paginated messages for a session.

**Parameters**:
- `sessionId`: Session UUID
- `limit`: Maximum messages to return (default: 100)
- `offset`: Offset for pagination (default: 0)

**Response**:
```typescript
interface ChatMessageDTO {
  id: string
  sessionId: string
  role: 'user' | 'assistant' | 'system'
  content: string
  modelConfigId?: string
  sql?: string
  createdAt: string  // ISO 8601
}
```

#### `SendMessage(sessionId string, content string) (*ChatMessageDTO, error)`

Sends a user message and returns the assistant's response.

**Parameters**:
- `sessionId`: Session UUID
- `content`: User message text

**Returns**: The assistant's response message

## Settings Bindings

### `SettingsBindings`

**Location**: `internal/app/settings.go`

#### `GetConfig() (*AppConfigDTO, error)`

Returns the full application configuration.

**Response**:
```typescript
interface AppConfigDTO {
  version: string
  theme: ThemeConfigDTO
  llm: LLMConfigDTO
  system: SystemConfigDTO
}

interface ThemeConfigDTO {
  colorScheme: 'light' | 'dark' | 'system'
  fontSize: number
  density: 'compact' | 'comfortable' | 'spacious'
  accentColor: string
}

interface LLMConfigDTO {
  defaultModelId: string | null
  temperature: number
  maxTokens: number
  models: ModelConfigDTO[]
}

interface SystemConfigDTO {
  autoSaveInterval: number
  startupBehavior: 'restore_last_session' | 'new_session' | 'welcome'
  defaultDataDir: string | null
  enableTelemetry: boolean
}
```

#### `UpdateConfig(config AppConfigDTO) error`

Updates the configuration file. Changes take effect immediately for settings that support hot-reload.

**Validation**:
- `version` must be supported
- `theme.colorScheme` must be valid enum value
- `llm.temperature` must be 0.0–2.0
- `llm.maxTokens` must be > 0

#### `ValidateConfig(config AppConfigDTO) (*ValidationResultDTO, error)`

Validates a configuration without saving it.

**Response**:
```typescript
interface ValidationResultDTO {
  valid: boolean
  errors: ValidationErrorDTO[]
}

interface ValidationErrorDTO {
  field: string
  message: string
}
```

## Export/Import Bindings

### `ExportImportBindings`

**Location**: `internal/app/export.go` (updated)

#### `ExportData() (*ExportResultDTO, error)`

Exports all data to a ZIP file.

**Response**:
```typescript
interface ExportResultDTO {
  filePath: string
  fileSizeBytes: number
  sessionCount: number
  messageCount: number
}
```

#### `ImportData(filePath string, conflictResolution string) (*ImportResultDTO, error)`

Imports data from a ZIP file.

**Parameters**:
- `filePath`: Absolute path to ZIP file
- `conflictResolution`: Strategy for conflicts: `skip`, `replace`, or `rename`

**Response**:
```typescript
interface ImportResultDTO {
  success: boolean
  sessionsImported: number
  messagesImported: number
  conflictsDetected: number
  conflictsResolved: number
  errors: string[]
}
```

## Connection Bindings (Updated)

### `ConnectionBindings`

**Location**: `internal/app/connection.go` (updated)

#### `ListConnections() ([]ConnectionProfileDTO, error)`

Returns all database connections (metadata only, no passwords).

**Updated behavior**: Reads from SQLite instead of FileDB.

#### `AddConnection(profile ConnectionProfileDTO) (*ConnectionProfileDTO, error)`

Adds a new database connection.

**Updated behavior**: 
- Stores metadata in SQLite
- Stores password in OS-native keyring
- Returns profile with generated ID

#### `UpdateConnection(id string, profile ConnectionProfileDTO) (*ConnectionProfileDTO, error)`

Updates an existing connection.

#### `DeleteConnection(id string) error`

Deletes a connection and all associated sessions (with confirmation).

**Updated behavior**: 
- Deletes metadata from SQLite
- Deletes password from keyring
- Fails if associated sessions exist and are not soft-deleted

#### `TestConnection(id string) (*ConnectionTestResult, error)`

Tests a connection by ID.

**Behavior unchanged**.

## Events

### `SessionUpdated`

Emitted when a session is created, updated, or deleted.

```typescript
interface SessionUpdatedEvent {
  sessionId: string
  action: 'created' | 'updated' | 'deleted'
}
```

### `ConfigChanged`

Emitted when configuration is updated via settings page.

```typescript
interface ConfigChangedEvent {
  section: 'theme' | 'llm' | 'system'
}
```

## Error Codes

| Code | Meaning | Context |
|------|---------|---------|
| 1000 | Session not found | `GetSession`, `GetSessionMessages` |
| 1001 | Invalid session name | `CreateSession`, `UpdateSessionName` |
| 1002 | Connection not found | `CreateSession` |
| 1003 | Session has messages | `DeleteSession` when trying to hard delete |
| 2000 | Config file not found | `GetConfig` (creates defaults) |
| 2001 | Invalid config format | `UpdateConfig`, `ValidateConfig` |
| 2002 | Config validation failed | `UpdateConfig` |
| 3000 | Export failed | `ExportData` |
| 3001 | Import failed | `ImportData` |
| 3002 | Import version mismatch | `ImportData` |
| 3003 | Import conflict detected | `ImportData` |
| 4000 | Keyring unavailable | Credential operations |
| 4001 | Credential not found | Connection test with missing password |
