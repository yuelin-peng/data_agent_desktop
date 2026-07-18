<!-- SPECKIT START -->
For additional context about technologies to be used, project structure,
shell commands, and other important information, read the current plan:

- Implementation Plan: `specs/016-fix-free-llm-auth/plan.md`
- Feature Specification: `specs/016-fix-free-llm-auth/spec.md`
- Data Model: `specs/016-fix-free-llm-auth/data-model.md`
- Research: `specs/016-fix-free-llm-auth/research.md`
- Quickstart: `specs/016-fix-free-llm-auth/quickstart.md`
- Contracts: `specs/016-fix-free-llm-auth/contracts/`
<!-- SPECKIT END -->

## Patterns & Conventions (Updated 2026-05-24)

### Storage Architecture
- **SQLite** for structured chat data (sessions, messages, connection metadata, audit logs)
- **JSON config file** for UI themes, LLM settings, and system preferences
- **OS-native keyring** for credentials with AES-256-GCM file-based fallback (PBKDF2, 100k iterations)
- **FileDB** is deprecated; new data uses SQLite. Migration happens automatically on first run.

### New Backend Components
- `internal/repository/sqlite.go` — SQLite initialization with WAL mode, corruption detection, performance tuning
- `internal/repository/chat_session.go` — Session CRUD, search, soft delete
- `internal/repository/chat_message.go` — Message CRUD with pagination (lazy loading batches of 50)
- `internal/repository/connection_sqlite.go` — Connection metadata in SQLite (credentials in keyring)
- `internal/repository/config_file.go` — Atomic JSON config with SHA-256 checksum, backup (last 10), owner-only permissions (0600)
- `internal/repository/keyring_os.go` — OS keyring wrapper with secure memory clearing
- `internal/repository/audit_log.go` — Append-only audit logging for sensitive operations
- `internal/service/chat/session.go` — Session naming (keyword extraction, profanity filter, duplicate handling)
- `internal/service/chat/export.go` — ZIP export with manifest, checksum, 500MB limit
- `internal/service/chat/import.go` — ZIP import with validation, sanitization, version checking

### New Frontend Components
- `frontend/src/stores/sessionStore.ts` — Zustand store for session state
- `frontend/src/stores/settingsStore.ts` — Zustand store for config state
- `frontend/src/components/chat/SessionSidebar.tsx` — Hierarchical session list with search
- `frontend/src/components/chat/SessionGroup.tsx` — Connection-grouped session display
- `frontend/src/components/settings/SettingsPanel.tsx` — Tabbed settings with export/import
- `frontend/src/components/ErrorBoundaries.tsx` — React error boundaries for session/settings

### Security Requirements
- SQLite file: owner-only permissions (0600)
- Config file: owner-only permissions (0600), SHA-256 checksum, no secrets
- Credentials: OS keyring > AES-256-GCM file fallback
- Audit logs: append-only, tamper-evident, write-once
- Export: optional password protection, sensitive data warning
- Import: manifest checksum validation, UTF-8 sanitization, field validation

### Error Handling
- All new Wails bindings return structured errors: `{code, message, detail}`
- New error codes in 4500-4599 range for chat/storage operations
- New error codes in 4600-4699 range for LLM auth operations
  - `4601` — Missing LLM API key (pre-flight validation)
  - `4602` — Invalid LLM API key (provider rejected credentials)
  - `4603` — LLM rate limit exceeded (free-tier quota)
  - `4604` — LLM provider error (5xx or unclassified)
- Auth validation: `AuthValidator` in `internal/service/llm/` checks keyring presence + lightweight provider ping
- Error classification: `ErrorClassifier` maps HTTP status codes and provider-specific strings to actionable categories
- Disk-full detection with graceful degradation
- SQLite corruption detection with automatic backup and recovery
