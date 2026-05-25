# Data Model: Optimize UI and Storage

**Feature**: Optimize UI and Storage  
**Date**: 2026-05-24  
**Spec**: [spec.md](spec.md)

## Entity Overview

```
ConnectionProfile 1--* ChatSession
ChatSession 1--* ChatMessage
ChatSession *--1 ModelConfiguration (optional, tracks which model generated messages)
```

## Entity Definitions

### ConnectionProfile

Represents a database connection configuration (metadata only, stored in SQLite).

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| ID | UUID v4 | Yes | Unique identifier |
| Name | string | Yes | Display name (user-editable) |
| DbType | string | Yes | Database type: `mysql`, `postgresql`, `mssql`, `sqlite` |
| Host | string | Conditional | Host address (omit for SQLite) |
| Port | int | Conditional | Port number (omit for SQLite) |
| DatabaseName | string | Conditional | Database name (omit for SQLite) |
| Username | string | Conditional | Username (omit for SQLite) |
| KeyringKey | string | Yes | Reference to OS keyring entry for password |
| SamplingConfig | string | No | JSON-encoded sampling configuration |
| CreatedAt | timestamp | Yes | Creation time |
| UpdatedAt | timestamp | Yes | Last update time |

**Validation Rules**:
- If `DbType` != `sqlite`, `Host`, `Port`, `DatabaseName`, and `Username` are required
- `Name` must be unique across all connections
- `KeyringKey` must follow format: `connection_<uuid>_password`

**Storage**: SQLite table `connection_profiles`

**Credential Storage**: Password stored in OS-native keyring via `KeyringService.GenerateKeyringKey(connectionID)`

### ChatSession

Represents a single conversation thread associated with a database connection.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| ID | UUID v4 | Yes | Unique identifier |
| ConnectionID | UUID v4 | Yes | Reference to ConnectionProfile.ID |
| Name | string | Yes | Display name (auto-generated or user-edited) |
| CreatedAt | timestamp | Yes | Creation time |
| UpdatedAt | timestamp | Yes | Last activity time |
| DeletedAt | timestamp | Yes | Soft deletion timestamp; NULL if not deleted |

**Validation Rules**:
- `ConnectionID` must reference an existing ConnectionProfile
- `Name` auto-generated from first message if not provided
- `DeletedAt` set on soft delete; session hidden from queries but retained in DB

**Storage**: SQLite table `chat_sessions`

**Indexes**:
- `idx_sessions_connection`: `(connection_id)`
- `idx_sessions_deleted`: `(deleted_at)` — for filtering active sessions
- `idx_sessions_created`: `(connection_id, created_at DESC)` — for sorting

### ChatMessage

Represents a single message within a chat session.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| ID | UUID v4 | Yes | Unique identifier |
| SessionID | UUID v4 | Yes | Reference to ChatSession.ID |
| Role | string | Yes | `user`, `assistant`, or `system` |
| Content | string | Yes | Message text content |
| ModelConfigID | string | No | Reference to ModelConfiguration that generated this message (for assistant messages) |
| SQL | string | No | Generated SQL (for assistant messages in text2sql mode) |
| ResultSnapshot | []byte | No | Serialized query result (optional) |
| CreatedAt | timestamp | Yes | Creation time |

**Validation Rules**:
- `SessionID` must reference an existing ChatSession
- `Role` must be one of: `user`, `assistant`, `system`
- Messages are immutable after creation

**Storage**: SQLite table `chat_messages`

**Indexes**:
- `idx_messages_session`: `(session_id, created_at)` — for ordered history retrieval

### AppConfigFile

Represents the JSON configuration file structure for UI, LLM, and system settings.

| Section | Field | Type | Description |
|---------|-------|------|-------------|
| `version` | - | string | Config schema version (e.g., `"1.0"`) |
| `theme` | `colorScheme` | string | `light`, `dark`, or `system` |
| | `fontSize` | int | Base font size in px (default: 14) |
| | `density` | string | `compact`, `comfortable`, or `spacious` |
| | `accentColor` | string | Hex color code (default: `#3b82f6`) |
| `llm` | `defaultModelId` | string | UUID of default model configuration |
| | `temperature` | float | Sampling temperature (default: 0.7) |
| | `maxTokens` | int | Maximum tokens per response (default: 4096) |
| | `models` | array | Array of model configuration objects |
| `system` | `autoSaveInterval` | int | Auto-save interval in seconds (default: 30) |
| | `startupBehavior` | string | `restore_last_session`, `new_session`, or `welcome` |
| | `defaultDataDir` | string | Override for default data directory |
| | `enableTelemetry` | bool | Whether to collect anonymous usage stats (default: false) |

**Validation Rules**:
- `version` must be present and supported
- `theme.colorScheme` must be `light`, `dark`, or `system`
- `llm.temperature` must be between 0.0 and 2.0
- `llm.maxTokens` must be positive
- Unknown fields are preserved but ignored

**Storage**: JSON file in OS config directory

**File Path**:
- macOS: `~/Library/Application Support/DataAgent/config.json`
- Windows: `%APPDATA%\DataAgent\config.json`
- Linux: `~/.config/dataagent/config.json`

## Storage Implementation

### Backend (Go)

**SQLite Repository**:
```go
type SQLiteDB struct {
    db *sql.DB
}

func NewSQLiteDB(dataDir string) (*SQLiteDB, error)
func (s *SQLiteDB) Migrate() error
func (s *SQLiteDB) Close() error
```

**ChatSession Repository**:
```go
type ChatSessionRepository struct {
    db *SQLiteDB
}

func (r *ChatSessionRepository) Create(session *model.ChatSession) error
func (r *ChatSessionRepository) Get(id string) (*model.ChatSession, error)
func (r *ChatSessionRepository) ListByConnection(connectionID string) ([]*model.ChatSession, error)
func (r *ChatSessionRepository) Search(query string) ([]*model.ChatSession, error)
func (r *ChatSessionRepository) SoftDelete(id string) error
func (r *ChatSessionRepository) UpdateName(id, name string) error
```

**ChatMessage Repository**:
```go
type ChatMessageRepository struct {
    db *SQLiteDB
}

func (r *ChatMessageRepository) Create(message *model.ChatMessage) error
func (r *ChatMessageRepository) ListBySession(sessionID string, limit, offset int) ([]*model.ChatMessage, error)
func (r *ChatMessageRepository) CountBySession(sessionID string) (int, error)
```

**Config File Repository**:
```go
type ConfigFileRepository struct {
    configPath string
}

func (r *ConfigFileRepository) Load() (*model.AppConfigFile, error)
func (r *ConfigFileRepository) Save(config *model.AppConfigFile) error
func (r *ConfigFileRepository) Validate(config *model.AppConfigFile) error
```

### Frontend (TypeScript)

**Session Store**:
```typescript
interface SessionGroup {
  connectionId: string
  connectionName: string
  sessions: ChatSession[]
}

interface ChatSession {
  id: string
  connectionId: string
  name: string
  createdAt: string
  updatedAt: string
  messageCount: number
}

interface ChatMessage {
  id: string
  sessionId: string
  role: 'user' | 'assistant' | 'system'
  content: string
  modelConfigId?: string
  sql?: string
  createdAt: string
}
```

**Settings Store**:
```typescript
interface AppConfig {
  version: string
  theme: ThemeConfig
  llm: LLMConfig
  system: SystemConfig
}

interface ThemeConfig {
  colorScheme: 'light' | 'dark' | 'system'
  fontSize: number
  density: 'compact' | 'comfortable' | 'spacious'
  accentColor: string
}

interface LLMConfig {
  defaultModelId: string | null
  temperature: number
  maxTokens: number
  models: ModelConfig[]
}

interface SystemConfig {
  autoSaveInterval: number
  startupBehavior: 'restore_last_session' | 'new_session' | 'welcome'
  defaultDataDir: string | null
  enableTelemetry: boolean
}
```

## Data Flow

### Creating a New Chat Session

1. User selects a database connection and starts typing
2. Frontend sends `CreateSession(connectionId, initialName?)` to backend
3. Backend creates `ChatSession` with `ConnectionID`, auto-generated name if empty
4. Backend inserts into SQLite `chat_sessions` table
5. Backend returns session to frontend
6. Frontend adds session to `sessionStore` and activates it

### Sending a Chat Message

1. User types message and sends
2. Frontend sends `SendMessage(sessionId, content)` to backend
3. Backend inserts user `ChatMessage` into `chat_messages`
4. Backend calls LLM service with conversation history
5. Backend inserts assistant `ChatMessage` with `ModelConfigID`
6. Backend returns both messages to frontend
7. Frontend appends messages to active session in store

### Searching Sessions

1. User types search query in session sidebar
2. Frontend sends `SearchSessions(query)` to backend
3. Backend queries SQLite: `SELECT * FROM chat_sessions WHERE name LIKE ? AND deleted_at IS NULL ORDER BY name ASC`
4. Backend groups results by `ConnectionID`
5. Backend returns grouped sessions to frontend
6. Frontend updates `sessionStore.groups`

### Exporting Data

1. User initiates export from settings or menu
2. Backend queries all non-deleted sessions and messages from SQLite
3. Backend reads config file
4. Backend creates ZIP with:
   - `manifest.json`: version, timestamp, counts
   - `sessions.jsonl`: one session per line
   - `messages.jsonl`: one message per line
   - `connections.json`: connection metadata (no passwords)
   - `config.json`: full config
5. Backend returns ZIP file path to frontend
6. Frontend shows save dialog

### Importing Data

1. User selects ZIP file
2. Backend reads `manifest.json` and validates version
3. Backend detects conflicts (duplicate UUIDs)
4. Backend prompts user: skip, replace, or rename
5. Backend inserts data into SQLite
6. Backend merges config (or replaces based on user choice)
7. Frontend refreshes session list and settings
