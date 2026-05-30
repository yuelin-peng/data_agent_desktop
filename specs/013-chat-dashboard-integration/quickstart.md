# Quickstart: Chat Dashboard Integration

**Feature**: 013-chat-dashboard-integration  
**Date**: 2026-05-25  
**Branch**: `013-chat-dashboard-integration`

## Prerequisites

- Go 1.21+
- Node.js 18+ with npm
- Wails CLI (`go install github.com/wailsapp/wails/v2/cmd/wails@latest`)
- SQLite development headers (usually pre-installed on macOS)

## Database Migration

Run the migration script to add new tables and the `draft_content` column:

```bash
# The migration runs automatically on first app startup
# Or manually via:
go run scripts/migrate.go --target 013
```

**Migration includes**:
- `ALTER TABLE chat_sessions ADD COLUMN draft_content TEXT`
- Create `dashboards` table (SQLite)
- Create `pinned_charts` table
- Create `dashboard_inputs` table
- Migrate existing FileDB dashboards to SQLite (if any)

## Development Workflow

### 1. Start the Backend (with Mock LLM)

```bash
# Terminal 1 — Mock LLM mode for testing input extraction
MOCK_LLM=true go run .
```

### 2. Start the Frontend (Hot Reload)

```bash
# Terminal 2
wails dev
```

### 3. Run Tests

```bash
# Backend integration tests (uses testcontainers-go)
go test ./internal/service/... ./internal/app/... -tags=integration

# Frontend unit tests
npm test

# E2E tests
npx playwright test tests/e2e/dashboard.spec.ts
```

## Key Components to Verify

### Session Management

1. Create a chat session
2. Right-click / click rename → change name → verify persistence
3. Click delete → confirm → verify soft-delete (session hidden)
4. Restart app → verify renamed/deleted states preserved

### Draft Independence

1. Type text in Session A (do not send)
2. Switch to Session B → verify Session A draft preserved
3. Close app → reopen → verify both session drafts restored

### Message Copy

1. Hover over any chat message → click copy button
2. Paste into external editor → verify exact match
3. Test with SQL code blocks and markdown

### SQL Pinning

1. Run a SQL query in chat
2. Click "Pin to Dashboard" → create new dashboard "Sales Overview"
3. Select chart type (e.g., Bar) → confirm
4. Navigate to Dashboards → verify chart renders

### Dashboard Inputs

1. Pin a query with date/categorical fields
2. In pin dialog, accept LLM-suggested inputs
3. On dashboard, interact with dropdown/date picker
4. Verify all compatible charts filter accordingly

### Auto-Refresh

1. Open dashboard with pinned chart
2. Toggle auto-refresh ON (default 30s)
3. Modify underlying database data
4. Wait 30s → verify chart updates automatically

## Debugging

### LLM Extraction Timeout

If input extraction fails with timeout:
```bash
# Check LLM connectivity
wailsbindings.App.LLMHealthCheck()

# Use mock mode for development
MOCK_LLM=true wails dev
```

### Dashboard Layout Lost

If layout resets on reload:
- Check `layout_json` in `dashboards` table
- Verify react-grid-layout serialization includes `i`, `x`, `y`, `w`, `h`

### Chart Data Stale

If charts show old data:
- Check `auto_refresh_enabled` and `auto_refresh_interval_seconds`
- Verify SQL re-execution on manual refresh
- Check browser DevTools Network tab for binding calls

## Rollback

To rollback the migration:
```bash
go run scripts/migrate.go --rollback 013
```

**Warning**: Rollback drops `dashboards`, `pinned_charts`, and `dashboard_inputs` tables. FileDB dashboards remain intact as backup.
