# Research: Optimize UI and Storage

**Feature**: Optimize UI and Storage  
**Date**: 2026-05-24  
**Spec**: [spec.md](spec.md)

## Decision: SQLite for Chat Sessions and Messages

**Decision**: Use SQLite (via `modernc.org/sqlite`) for storing chat sessions, messages, and connection metadata.

**Rationale**:
- Already a project dependency (v1.44.3)
- ACID guarantees essential for message persistence and session integrity
- SQL queries enable efficient search, filtering, and sorting (required by spec: query by name, sort alphabetically, sort by creation time)
- Single file database aligns with desktop app distribution
- Better performance than FileDB for relational data at scale (1,000+ sessions, 10,000+ messages)
- Supports indexing for sub-second query performance targets

**Alternatives considered**:
- Keep FileDB (JSON files): Rejected because querying 50+ sessions with sorting would require loading all files into memory; no ACID guarantees
- BoltDB/bbolt: Rejected because key-value store lacks SQL query capabilities needed for search and sorting
- PostgreSQL (embedded): Rejected as overkill; SQLite is standard for desktop apps

**Schema migration approach**:
- Use simple versioned migration files (e.g., `001_initial_schema.sql`)
- Track schema version in a `schema_migrations` table
- On startup, check version and apply pending migrations

## Decision: OS-Native Keyring with File-Based Fallback

**Decision**: Use `zalando/go-keyring` for OS-native credential storage, with the existing file-based AES keyring as fallback.

**Rationale**:
- Cross-platform support (macOS Keychain, Windows Credential Manager, Linux Secret Service/Keyring)
- Simple API: `Set(service, user, password)` and `Get(service, user)`
- Aligns with user's explicit security preference (clarification Q2: OS-native)
- Existing `KeyringService` can be wrapped or adapted as fallback for headless/Linux environments

**Alternatives considered**:
- `99designs/keyring`: Rejected because it has more complex backend configuration; zalando/go-keyring is simpler
- Replace existing keyring entirely: Rejected to avoid breaking existing user data; gradual migration path preferred
- Keep only file-based: Rejected per user security requirement

**Migration path**:
- On first run with new version, check if credentials exist in file-based keyring
- If OS keyring available: migrate credentials silently, then remove from file-based storage
- If OS keyring unavailable: warn user, continue using file-based with AES encryption

## Decision: JSON Config File for UI/LLM/System Settings

**Decision**: Use a single JSON configuration file (`config.json`) for UI themes, LLM configurations, and system settings.

**Rationale**:
- Human-readable and editable by power users
- Easy to version control (for users who want to sync via Git/Dropbox)
- Simple to implement read/write with validation
- Supports the requirement that users can edit directly via JSON

**File location**: Platform-appropriate config directory via `os.UserConfigDir()`:
- macOS: `~/Library/Application Support/DataAgent/config.json`
- Windows: `%APPDATA%/DataAgent/config.json`
- Linux: `~/.config/dataagent/config.json`

**Schema versioning**:
```json
{
  "version": "1.0",
  "theme": { ... },
  "llm": { ... },
  "system": { ... }
}
```

**Alternatives considered**:
- TOML: Rejected because JSON is more familiar to web developers and the frontend stack
- YAML: Rejected because whitespace sensitivity causes parse errors; JSON is more robust
- Keep in FileDB: Rejected because spec explicitly requires config file
- Multiple config files: Rejected because a single file is simpler for users to manage

## Decision: ZIP Archive for Export/Import

**Decision**: Use ZIP archives containing JSON files for data export and import.

**Rationale**:
- ZIP is universally supported and compresses text data well
- Multiple files inside allow clean separation of concerns
- Manifest file enables version checking and validation
- Users can inspect contents with standard tools

**Archive structure**:
```
dataagent-export-YYYYMMDD-HHMMSS.zip
├── manifest.json       # Version, timestamp, counts
├── sessions.jsonl      # One JSON object per line (streaming-friendly)
├── messages.jsonl      # One JSON object per line
├── connections.json    # Array of connection metadata
└── config.json         # User settings
```

**Alternatives considered**:
- Single JSON file: Rejected because 10,000 messages would create a huge single file
- SQLite file copy: Rejected because raw SQLite is not portable across app versions
- Protobuf: Rejected because human readability is valuable for debugging

## Decision: Session Auto-Naming Strategy

**Decision**: Use a lightweight keyword extraction for session naming, with optional LLM-based summary for better names.

**Rationale**:
- LLM-based naming costs tokens and adds latency
- Keyword extraction is instant and works offline
- Can be enhanced later with LLM summary without breaking changes

**Implementation approach**:
1. Extract nouns and proper nouns from first user message
2. Take first 3-5 meaningful words
3. If extraction yields nothing, use first 30 characters of message
4. Append timestamp discriminator if name collision detected
5. (Future) Optional LLM summary for premium naming

**Alternatives considered**:
- Always use LLM: Rejected due to cost and latency; spec says naming is async and non-blocking
- Fixed placeholder only: Rejected because searchability requires meaningful names
- User must name manually: Rejected because it adds friction to every new session

## Decision: Frontend State Management

**Decision**: Use Zustand for new stores (`sessionStore`, `settingsStore`), following existing frontend patterns.

**Rationale**:
- Zustand is already used in the project (`frontend/src/stores/`)
- Simple API, no boilerplate
- Works well with React and Wails bindings

**Store design**:
```typescript
// sessionStore.ts
interface SessionState {
  groups: SessionGroup[]          // Hierarchical: connection → sessions
  activeSessionId: string | null
  searchQuery: string
  isLoading: boolean
}

// settingsStore.ts
interface SettingsState {
  config: AppConfig
  isLoading: boolean
  hasUnsavedChanges: boolean
}
```

## Key Dependencies Verified

| Dependency | Version | Purpose | Status |
|------------|---------|---------|--------|
| github.com/wailsapp/wails/v3 | v3.0.0-alpha.92 | Desktop framework | Already in project |
| modernc.org/sqlite | v1.44.3 | SQLite database | Already in project |
| github.com/google/uuid | v1.6.0 | UUID generation | Already in project |
| github.com/zalando/go-keyring | (to add) | OS-native keyring | To be added |
| github.com/fsnotify/fsnotify | (to add) | Config file watching | To be added (optional) |

**New Go dependencies required**: `zalando/go-keyring` (and possibly `fsnotify` for config watching).

## Performance Considerations

- **SQLite connection**: Use a single shared connection with `sql.DB` pool; enable WAL mode for better concurrency
- **Session search**: Create index on `chat_sessions.name` and `chat_sessions.deleted_at` for fast filtering
- **Message history**: Index on `chat_messages.session_id` and `chat_messages.created_at`; paginate large histories (100 messages per page)
- **Config file**: Cache in memory; reload only on explicit refresh or app restart
- **Export streaming**: Use JSONL format (one object per line) to stream large datasets without loading everything into memory

## Security Considerations

- SQLite database file permissions: 0600 (user read/write only)
- OS keyring access requires user authentication on macOS/Windows
- Config file excludes sensitive data (no API keys, no passwords)
- Export ZIP should be saved to user-chosen location with warning about sensitive data
- Import validation: schema version check, UUID uniqueness check, size limits

## Migration Considerations

**FileDB → SQLite migration**:
- On app startup, detect if SQLite database exists
- If not, create schema and migrate FileDB data:
  - Read all `~/.dataagent/connections/*.json` → insert into `connection_profiles`
  - Read all `~/.dataagent/models/*.json` → write to `config.json` (LLM section)
  - Read all `~/.dataagent/config/*.json` → write to `config.json` (system section)
- Leave FileDB data in place as backup (don't delete until confirmed stable)

**Keyring migration**:
- On first credential access, try OS keyring
- If empty in OS keyring but exists in FileDB keyring: migrate and delete from FileDB
- If OS keyring unavailable: log warning, continue with FileDB
