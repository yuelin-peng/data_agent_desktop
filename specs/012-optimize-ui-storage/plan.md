# Implementation Plan: Optimize UI and Storage

**Branch**: `012-optimize-ui-storage` | **Date**: 2026-05-24 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `/specs/012-optimize-ui-storage/spec.md`

## Summary

Reorganize DataAgent Desktop's storage architecture to support persistent chat sessions with full message history, hierarchical organization by database connection, and user-customizable settings. Introduce SQLite for structured chat data (sessions, messages, connection metadata) alongside a JSON configuration file for UI themes, LLM settings, and system preferences. Add data export/import for backup and migration.

**Technical approach**: Create a new SQLite database schema for chat sessions and messages using the existing `modernc.org/sqlite` dependency. Migrate database connection metadata from FileDB to SQLite while keeping credentials in OS-native keyring (replacing file-based AES encryption). Introduce a JSON config file for LLM, UI theme, and system settings, migrating existing FileDB-based config. Frontend adds session management UI, settings pages, and search functionality.

## Technical Context

**Language/Version**: Go 1.26, TypeScript/React 18 (Vite)  
**Primary Dependencies**: Wails v3 (alpha.92), modernc.org/sqlite (v1.44.3), google/uuid (v1.6.0), zalando/go-keyring (to be added)  
**Storage**: SQLite (chat sessions, messages, connection metadata), JSON config file (UI themes, LLM configs, system settings), OS-native keyring (credentials)  
**Testing**: go test, vitest, playwright (E2E), testcontainers-go  
**Target Platform**: Desktop (Windows .exe, macOS .dmg, Linux) via Wails  
**Project Type**: Desktop application (Wails + React)  
**Performance Goals**: Session resume <5s; Search <3s for 50+ sessions; Sub-second queries at 1,000 sessions / 10,000 messages  
**Constraints**: Offline-first; all data stays local; OS-native credential storage; no cloud sync for v1  
**Scale/Scope**: Single-user desktop app; 1,000+ sessions per connection; 10,000+ total messages  

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Notes |
|-----------|--------|-------|
| I. Data Sovereignty | PASS | All chat data, connection metadata, and credentials remain local. No raw data leaves the device. |
| II. Business-Centric Design | PASS | Session auto-naming, searchable history, and theme settings are user-centric. Error messages follow existing structured format. |
| III. Dual-Core Isolation | PASS | SQLite operations and config management live in `internal/repository/` and `internal/service/`. Wails bindings in `internal/app/` are thin wrappers. |
| IV. Integration Testing | PASS | testcontainers-go for external DB connections; mock modes for LLM and local DB; SQLite can be tested with in-memory databases. |
| V. Security & Defense | PASS | Credentials in OS-native keyring; read-only SQL auditor already exists; audit logging extended to session operations. |
| VI. Technical Evolution | PASS | Uses existing Go stack + SQLite (already in go.mod). JSON config is standard and future-proof. |
| VII. Combinatorial Priority | PASS | P1 (chat persistence) is independently valuable. P2 (connection management) and P3 (settings) build on it but don't block core functionality. |

## Project Structure

### Documentation (this feature)

```text
specs/012-optimize-ui-storage/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/           # Phase 1 output
│   └── wails-bindings.md
└── tasks.md             # Phase 2 output (/speckit.tasks)
```

### Source Code (repository root)

```text
internal/
├── repository/
│   ├── sqlite.go           # SQLite DB initialization and migration
│   ├── chat_session.go     # Chat session repository
│   ├── chat_message.go     # Chat message repository
│   ├── connection_sqlite.go # Connection metadata repository (SQLite)
│   ├── config_file.go      # JSON config file reader/writer
│   ├── keyring_os.go       # OS-native keyring wrapper
│   └── keyring.go          # Existing file-based keyring (fallback/deprecated)
├── service/
│   └── chat/
│       ├── session.go      # Session management logic
│       ├── export.go       # Export/import logic
│       └── naming.go       # Session auto-naming service
├── model/
│   └── entity.go           # Updated: ChatSession, ChatMessage, ConfigFile structures
└── app/
    ├── chat.go             # Wails bindings for chat/session management
    ├── connection.go       # Updated: use SQLite + OS keyring
    ├── settings.go         # Wails bindings for settings/config
    └── export.go           # Updated: full data export/import bindings

frontend/src/
├── components/chat/
│   ├── SessionSidebar.tsx      # Session list with search
│   ├── SessionGroup.tsx        # Database connection group
│   └── SettingsPanel.tsx       # Theme/LLM/System settings
├── components/settings/
│   ├── ThemeSettings.tsx       # UI theme configuration
│   ├── LLMSettings.tsx         # LLM configuration editor
│   └── SystemSettings.tsx      # System config editor
├── stores/
│   ├── sessionStore.ts         # Session state management
│   └── settingsStore.ts        # Settings state management
└── contexts/
    └── ThemeContext.tsx        # Updated: read from config file
```

**Structure Decision**: Single project with existing Wails architecture. New `internal/repository/` modules for SQLite follow the existing repository pattern. New `internal/service/chat/` follows the established `internal/service/` pattern. Frontend stores follow the existing Zustand pattern.

## Complexity Tracking

> No constitution violations required.

## Phase 0: Research Summary

Research completed and documented in [research.md](research.md). Key decisions:

1. **SQLite vs FileDB for Chat Data**: SQLite chosen for relational queries, indexing, and ACID guarantees needed for chat sessions and messages
2. **OS-Native Keyring**: `zalando/go-keyring` selected for cross-platform OS keychain access; existing file-based keyring kept as fallback for compatibility
3. **Config File Format**: JSON with schema versioning; watched via fsnotify for changes (though manual edits require restart per spec)
4. **Migration Strategy**: FileDB connection profiles migrated to SQLite on first run; JSON config created from existing AppConfig if present
5. **Export/Import Format**: ZIP containing `manifest.json` (version, timestamp), `sessions.jsonl`, `connections.json`, and `config.json`

All research questions resolved. No blocking clarifications remain.

## Phase 1: Design

### Data Model

See [data-model.md](data-model.md) for full entity definitions.

Key entities:
- **ChatSession**: Conversation thread with UUID, name, connection ID, soft-delete timestamp
- **ChatMessage**: Individual message with UUID, session ID, role, content, model ID, timestamp
- **ConnectionProfile**: Migrated to SQLite with metadata only (credentials in keyring)
- **AppConfigFile**: JSON config for UI themes, LLM settings, system preferences

### Contracts

See [contracts/wails-bindings.md](contracts/wails-bindings.md) for full API specification.

Key bindings:
- `ListSessions` / `GetSession` / `CreateSession` / `DeleteSession` / `SearchSessions`
- `ListMessages` / `SendMessage`
- `ExportData` / `ImportData`
- `GetConfig` / `UpdateConfig` / `ValidateConfig`
- `ListConnections` / `AddConnection` / `UpdateConnection` / `DeleteConnection` (updated)

### Implementation Strategy

#### Story 1: Persistent Chat Sessions with History (P1)

1. Create SQLite schema: `chat_sessions`, `chat_messages` tables with UUID primary keys
2. Implement `ChatSessionRepository` and `ChatMessageRepository` with query methods
3. Add `internal/service/chat/session.go` for business logic (naming, grouping)
4. Create `SessionSidebar` component with hierarchical display and search
5. Integrate session persistence into existing chat flow
6. Add auto-naming service (extract keywords from first message or use LLM summary)

#### Story 2: Database Connection Management (P2)

1. Create SQLite `connection_profiles` table (metadata only: host, port, dbname, username)
2. Integrate `zalando/go-keyring` for OS-native credential storage
3. Migrate existing FileDB connection profiles to SQLite on first run
4. Update `ConnectionRepository` to use SQLite instead of FileDB
5. Update `internal/app/connection.go` bindings for CRUD operations
6. Update frontend `connectionStore` to reflect new backend

#### Story 3: Customizable UI and System Settings (P3)

1. Define JSON config schema with versioning (`config.v1.json`)
2. Implement `ConfigFileRepository` for atomic read/write with validation
3. Create settings page components: `ThemeSettings`, `LLMSettings`, `SystemSettings`
4. Migrate existing FileDB `AppConfig` to JSON config file
5. Update `ThemeContext` to read from config file
6. Add settings Wails bindings (`GetConfig`, `UpdateConfig`)

#### Cross-Cutting: Data Export/Import

1. Define ZIP export format with manifest and version
2. Implement export: serialize SQLite data + JSON config into ZIP
3. Implement import: validate version, detect conflicts, merge or replace
4. Add progress indicators for large datasets
5. Handle interruption gracefully (cleanup partial files)

#### Cross-Cutting: Error Handling

All errors follow existing structured format: `{code, message, detail}`

Error scenarios handled:
- SQLite corruption (recreate with notification)
- Config file parse error (fallback to defaults + notification)
- OS keyring unavailable (fallback to file-based keyring with warning)
- Import version mismatch (abort with clear message)
- Export disk full (cleanup + error)
- Session name generation failure (fallback to first words)

## Phase 2: Task Breakdown (High Level)

### Backend Tasks

1. **Add `zalando/go-keyring` dependency**
2. **Create `internal/repository/sqlite.go`** - DB initialization, connection pooling, migration framework
3. **Create SQLite schema** - `chat_sessions`, `chat_messages`, `connection_profiles` tables
4. **Implement `ChatSessionRepository`** - CRUD + search + soft delete
5. **Implement `ChatMessageRepository`** - CRUD + list by session
6. **Implement `ConnectionSQLiteRepository`** - SQLite-based connection storage
7. **Implement `ConfigFileRepository`** - JSON config read/write with validation
8. **Implement `KeyringOS`** - OS-native keyring wrapper with fallback
9. **Create `internal/service/chat/`** - Session naming, grouping logic
10. **Implement export/import service** - ZIP serialization/deserialization
11. **Add Wails bindings** - `internal/app/chat.go`, `internal/app/settings.go`
12. **Update existing bindings** - `internal/app/connection.go` for SQLite migration
13. **Write migration logic** - FileDB → SQLite on first run

### Frontend Tasks

14. **Create `sessionStore.ts`** - Zustand store for sessions
15. **Create `settingsStore.ts`** - Zustand store for config
16. **Create `SessionSidebar` component** - Hierarchical list with search
17. **Create `SessionGroup` component** - Connection-grouped sessions
18. **Create `SettingsPanel` component** - Tabbed settings page
19. **Create `ThemeSettings` component** - Color scheme, font, density
20. **Create `LLMSettings` component** - Model config editor
21. **Create `SystemSettings` component** - Auto-save, startup, defaults
22. **Update `ChatPage`** - Integrate session sidebar and persistence
23. **Update `ThemeContext`** - Read from config file
24. **Add export/import UI** - Buttons, progress, confirmation dialogs

### Integration Tasks

25. **Wire up backend → frontend** - Ensure Wails bindings generate correctly
26. **Test end-to-end flows** - Create session → send message → close → reopen → verify
27. **Test migration** - Verify FileDB data migrates correctly to SQLite
28. **Add mock modes** - Mock keyring for CI; in-memory SQLite for tests
29. **Write integration tests** - testcontainers for connection testing; in-memory SQLite for chat tests
30. **Test export/import** - Round-trip verification with conflict scenarios

## Risk Assessment

| Risk | Impact | Mitigation |
|------|--------|------------|
| FileDB → SQLite migration failure | High | Backup FileDB before migration; rollback path; extensive testing |
| OS keyring unavailable (Linux/headless) | Medium | Fallback to existing file-based keyring; detect and warn user |
| Wails v3 alpha instability | Medium | Wails v3 already in use; bindings API is stable |
| Config file corruption | Medium | JSON schema validation; fallback to defaults; backup previous config |
| Export file format compatibility | Low | Version manifest in ZIP; clear error on mismatch |
| SQLite performance at scale | Low | Proper indexing; tested to 10,000 messages; pagination for large histories |

## Success Criteria Verification

| Criterion | How Verified |
|-----------|-------------|
| SC-001: Resume in 5s | E2E test: open app → select session → verify messages load |
| SC-002: Search in 3s | Unit test: insert 50+ sessions → search → measure query time |
| SC-003: Config without restart (95%) | Unit test: settings page update → verify immediate UI change |
| SC-004: Zero data loss | Integration test: simulate crash → verify SQLite WAL recovery |
| SC-005: Connection config in 2min | E2E test: add connection → save → verify in list |
| SC-006: Corruption recovery | Unit test: corrupt SQLite file → verify graceful recovery |
| SC-007: Sub-second at scale | Benchmark: 1,000 sessions → search and history queries |

## Next Steps

1. Run `/speckit.tasks` to generate detailed task breakdown
2. Implement P1 (chat persistence) first
3. Implement P2 (connection management + migration) second
4. Implement P3 (settings UI) third
5. Run full integration test suite
