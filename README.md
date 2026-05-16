# DataAgent Desktop

A **native desktop application** for business analysts to query local databases using natural language and build interactive dashboards.

## Architecture

This is a **desktop application**, not a website. It runs in its own native window using:

- **Backend:** Go 1.26 — business logic, database connectivity, AI orchestration
- **Frontend:** React + TypeScript — UI rendered inside a native WebView
- **Shell:** Wails v3 — bridges Go backend with React frontend in a single executable

```
┌─────────────────────────────────────┐
│  DataAgent Desktop (Native Window)  │
│  ┌─────────────────────────────┐    │
│  │  React UI (WebView)         │    │
│  │  - Query Input              │    │
│  │  - Charts & Dashboards      │    │
│  │  - Settings                 │    │
│  └─────────────────────────────┘    │
│  ┌─────────────────────────────┐    │
│  │  Go Backend                 │    │
│  │  - SQL Generator (AI)       │    │
│  │  - Database Connectors      │    │
│  │  - Security Auditor         │    │
│  │  - File Storage             │    │
│  └─────────────────────────────┘    │
└─────────────────────────────────────┘
```

## Quick Start

### Development

```bash
# Launch in development mode (opens native window with hot reload)
./scripts/start.sh dev

# Or simply:
./scripts/start.sh
```

### Build Standalone Executable

```bash
# Build a single binary with embedded frontend
./scripts/start.sh build

# The output is a native executable:
#   macOS:  bin/DataAgent.app
#   Windows: bin/DataAgent.exe
#   Linux:   bin/DataAgent
```

### Run Built Application

```bash
./scripts/start.sh open
```

## Requirements

- **Go 1.26+**
- **Node.js 16+**
- **Wails v3 CLI** (optional, for native window)
  ```bash
  go install github.com/wailsapp/wails/v3/cmd/wails3@latest
  ```

## Why Desktop?

1. **Data Sovereignty** — Your database credentials and raw data never leave your machine
2. **No Browser Needed** — Runs as a standalone native application
3. **Local Storage** — All data stored locally in `~/.dataagent/`
4. **Native Feel** — Window controls, keyboard shortcuts, OS integration
5. **Single Binary** — One file to distribute, no server setup

## Testing

```bash
# Run all tests
./scripts/test.sh

# Run specific test suites
./scripts/test.sh unit
./scripts/test.sh integration
./scripts/test.sh security
./scripts/test.sh contract
./scripts/test.sh e2e
```

## Project Structure

```
.
├── main.go                    # Desktop app entry point
├── build/config.yml           # Wails3 desktop configuration
├── Taskfile.yml               # Wails3 task runner
├── internal/
│   ├── app/                   # Wails bindings (Go ↔ UI bridge)
│   ├── service/               # Business logic
│   │   ├── ai/                # SQL generation, MCP adapter
│   │   ├── db/                # Connectors, executor, harvester
│   │   ├── kb/                # Knowledge base, PII detection
│   │   ├── dashboard/         # Dashboard service
│   │   └── export/            # PDF/image export
│   ├── repository/            # JSON file-based persistence
│   ├── auditor/               # SQL safety auditing
│   └── model/                 # DTOs and entities
├── frontend/
│   ├── index.html             # Desktop shell
│   ├── src/
│   │   ├── main.tsx           # React entry
│   │   ├── App.tsx            # Desktop layout
│   │   ├── components/        # UI components
│   │   │   └── TitleBar.tsx   # Native window title bar
│   │   ├── pages/             # Screen components
│   │   └── stores/            # Zustand state
│   └── package.json
├── scripts/
│   ├── start.sh               # Desktop launcher
│   └── test.sh                # Test runner
└── tests/                     # Go test suites
```

## License

MIT
