# Quickstart: Optimize UI and Storage

**Feature**: Optimize UI and Storage  
**Date**: 2026-05-24  
**Plan**: [plan.md](plan.md)

## Running the Feature Locally

### Prerequisites

- Go 1.26+
- Node.js 18+
- Wails CLI v3 (`go install github.com/wailsapp/wails/v3/cmd/wails@latest`)

### Backend Setup

```bash
# Install new dependencies
go get github.com/zalando/go-keyring

# Run Go tests
go test ./internal/repository/... ./internal/service/chat/...

# Build backend
go build ./...
```

### Frontend Setup

```bash
cd frontend
npm install
npm run dev
```

### Full Application

```bash
# Development mode (hot reload)
wails dev

# Build for production
wails build
```

## Testing

### Unit Tests

```bash
# Backend repository tests
go test ./internal/repository/... -v

# Backend service tests
go test ./internal/service/chat/... -v

# Frontend tests
cd frontend && npm test
```

### Integration Tests

```bash
# Backend integration tests
go test ./tests/integration/... -v

# E2E tests
cd frontend && npx playwright test
```

### Manual Testing Checklist

- [ ] Create a new chat session with auto-generated name
- [ ] Send multiple messages and verify persistence
- [ ] Close and reopen app — verify session history restored
- [ ] Search sessions by name
- [ ] Delete a session (soft delete) and verify it disappears
- [ ] Add a database connection and verify it appears in session groups
- [ ] Rename a connection and verify group name updates
- [ ] Change UI theme via settings page
- [ ] Change LLM config via settings page
- [ ] Edit config.json directly and verify load on restart
- [ ] Export data to ZIP
- [ ] Import data from ZIP with conflicts

## Migration from FileDB

On first run with this feature:

1. The app detects existing FileDB data in `~/.dataagent/`
2. SQLite database is created at `~/.dataagent/dataagent.db`
3. Connection profiles are migrated from JSON files to SQLite
4. AppConfig values are migrated to `config.json`
5. FileDB data is preserved as backup (not deleted)

**To force re-migration** (for testing):
```bash
rm ~/.dataagent/dataagent.db
rm ~/.dataagent/config.json
# Restart app — migration will run again
```

## Configuration File Reference

Location:
- macOS: `~/Library/Application Support/DataAgent/config.json`
- Windows: `%APPDATA%\DataAgent\config.json`
- Linux: `~/.config/dataagent/config.json`

Example:
```json
{
  "version": "1.0",
  "theme": {
    "color_scheme": "dark",
    "font_size": "medium",
    "density": "comfortable",
    "accent_color": "#3b82f6"
  },
  "llm": {
    "default_model": "gpt-4",
    "temperature": 0.7,
    "max_tokens": 2048,
    "provider": "openai"
  },
  "system": {
    "auto_save_interval": 5,
    "startup_behavior": "welcome",
    "default_data_directory": "",
    "telemetry_enabled": false
  }
}
```

## Database Schema

SQLite database location: `~/.dataagent/dataagent.db`

Key tables:
- `connection_profiles` — Database connection metadata
- `chat_sessions` — Chat session headers
- `chat_messages` — Individual messages
- `audit_logs` — Audit log entries
- `schema_migrations` — Schema version tracking

**To inspect manually**:
```bash
sqlite3 ~/.dataagent/dataagent.db
.tables
.schema chat_sessions
.schema chat_messages
```

## Troubleshooting

### SQLite database locked
- Ensure no other process is accessing `~/.dataagent/dataagent.db`
- WAL mode is enabled by default; check for `.db-wal` and `.db-shm` files

### Config file parse error
- App falls back to defaults and logs error
- Check JSON syntax with: `cat ~/.dataagent/config.json | python -m json.tool`
- Checksum mismatch triggers restore from backup

### OS keyring unavailable (Linux)
- Install `gnome-keyring` or `kwallet`
- App falls back to file-based keyring with AES-256-GCM encryption

### Migration failed
- Check application logs for details
- FileDB backup preserved in `~/.dataagent/`
- Corrupt SQLite files are backed up with `.corrupt.<timestamp>` suffix
