# Quickstart: NextGen Text2SQL Desktop v2.0.0

## Prerequisites

- **Node.js** 20+ (LTS recommended)
- **npm** 10+ or **pnpm** 9+
- **Git**

## Development Setup

```bash
# Clone repository
git clone <repo-url>
cd data_agent_desktop

# Install dependencies (includes Electron, React, Tailwind, etc.)
npm install

# Start in development mode (hot reload for both main and renderer)
npm run dev

# Or use the start script
bash scripts/start.sh dev
```

## Project Scripts

| Command | Description |
|---------|-------------|
| `npm run dev` | Start Electron in dev mode with Vite HMR |
| `npm run build` | Build production bundles for main + renderer |
| `npm run build:main` | Build main process only |
| `npm run build:renderer` | Build renderer process only |
| `npm run preview` | Preview production build locally |
| `npm run test` | Run Vitest unit tests |
| `npm run test:e2e` | Run Playwright E2E tests |
| `npm run lint` | Run ESLint across src/ |
| `npm run typecheck` | Run TypeScript compiler check |

## Architecture Overview

```
Electron Main Process (Node.js)
├── src/main/index.ts          # Entry point, window creation
├── src/main/mcp/              # MCP client & server lifecycle
├── src/main/db/               # SQLite persistence (better-sqlite3)
├── src/main/llm/              # LLM provider orchestration
├── src/main/security/         # SQL auditor, safeStorage
└── src/main/ipc/              # IPC handler registration

ContextBridge (security isolation)
└── src/preload/index.ts       # Exposes typed API to renderer

Electron Renderer Process (React)
├── src/renderer/main.tsx      # React root
├── src/renderer/App.tsx       # Sidebar + canvas layout
├── src/renderer/components/   # UI components (chat, dashboard, share)
├── src/renderer/pages/        # Workspace screens
├── src/renderer/hooks/        # Custom React hooks
├── src/renderer/stores/       # Zustand state management
└── src/renderer/lib/          # Utilities, theme tokens
```

## Key Development Conventions

### Design Tokens
All colors, spacing, and typography must use Tailwind config tokens. **No hard-coded hex values** in component files.

```tsx
// ✅ Correct
<div className="bg-white border border-slate-200 p-4 rounded-lg">

// ❌ Incorrect
<div style={{ backgroundColor: '#FFFFFF', padding: '16px' }}>
```

### IPC Communication
All main↔renderer communication goes through the typed ContextBridge API defined in `src/shared/types.ts` and `src/preload/index.ts`. Never use `require('electron')` directly in renderer code.

```tsx
// ✅ Correct (via preload API)
const result = await window.electron.db.testConnection(connectionId);

// ❌ Incorrect (bypasses context isolation)
const { ipcRenderer } = require('electron');
```

### SQL Security
All SQL execution happens in the main process. The renderer never sees raw credentials. Every generated SQL must pass through the SQL Auditor before execution.

### State Management
- **Renderer UI state**: Zustand stores (chat messages, dashboard layout, theme)
- **Persistent state**: SQLite via main process IPC
- **Never store secrets in Zustand**: API keys and passwords remain encrypted in the main process

## Testing

```bash
# Unit tests (Vitest)
npm run test

# E2E tests (Playwright)
npm run test:e2e

# Security injection tests
npm run test:security
```

### Mock Modes
- **Mock LLM**: Set `MOCK_LLM=true` env var for deterministic LLM responses during development
- **Mock DB**: Use `npm run dev:mock-db` to run with a local SQLite test database

## Building for Production

```bash
# Build and package for current platform
npm run build
npm run dist

# Output:
#   dist/DataAgent-1.0.0.dmg      (macOS)
#   dist/DataAgent-1.0.0.exe      (Windows)
#   dist/DataAgent-1.0.0.AppImage (Linux)
```

## Troubleshooting

### MCP Server not connecting
- Check that the command path is absolute or in `$PATH`
- Verify environment variables are correctly set in the MCP config
- Check the main process console logs for stderr output from the MCP server

### Database connection fails
- Ensure the database is reachable from the host machine
- Verify credentials are saved (safeStorage may require OS keychain unlock on first run)
- Check the SQL Auditor isn't blocking the connection test query

### Renderer process OOM
- Large query results (>10k rows) should use the virtualized DataGrid
- Dashboards with many widgets (>20) may need pagination or lazy loading
- Check `window.performance.memory` in DevTools during stress testing

## Migration from v1.0

On first launch, v2.0 automatically detects v1.0 data in `~/.dataagent/` and migrates it to SQLite. The original data is backed up to `~/.dataagent/.backup-v1/`.

To force re-migration (for testing):
```bash
rm -rf ~/.dataagent/v2  # Delete v2 database
# Restart app — migration will run again
```
