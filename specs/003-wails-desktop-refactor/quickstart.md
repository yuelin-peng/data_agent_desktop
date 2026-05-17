# Quickstart: DataAgent Desktop

**Feature**: Wails Desktop Application Refactor  
**Date**: 2026-05-17  
**Spec**: [spec.md](spec.md)

## Prerequisites

- **Go**: 1.26 or later
- **Node.js**: 18 or later
- **npm**: 9 or later
- **Wails v3 CLI**: `go install github.com/wailsapp/wails/v3/cmd/wails3@latest`
- **Platform**: macOS Ventura (v13+) or Windows 10/11 (22H2+)

## Installation

1. **Clone the repository**:
   ```bash
   git clone <repository-url>
   cd data-agent-desktop
   ```

2. **Install Go dependencies**:
   ```bash
   go mod download
   ```

3. **Install frontend dependencies**:
   ```bash
   cd frontend
   npm install
   cd ..
   ```

## Development

### Run the application in development mode

```bash
wails3 dev -config ./build/config.yml
```

Or use the helper script:

```bash
./scripts/start.sh dev
```

This command:
- Starts the Wails v3 development server
- Watches Go files for changes and hot-reloads the backend
- Watches frontend files for changes and hot-reloads the UI
- Opens the application in a native desktop window

### Build for production

```bash
wails3 build -config ./build/config.yml
```

Or use the helper script:

```bash
./scripts/start.sh build
```

This generates:
- **macOS**: `bin/DataAgent Desktop.app`
- **Windows**: `bin/DataAgent Desktop.exe`

### Build with specific platform target

```bash
# macOS (universal binary)
wails3 build -platform darwin/universal

# Windows (AMD64)
wails3 build -platform windows/amd64
```

## Testing

### Run all tests

```bash
# Backend tests
go test ./...

# With coverage
go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out

# Full test suite (including integration, contract, security, e2e)
./scripts/test.sh

# Coverage report
./scripts/test.sh coverage
```

### Run specific test categories

```bash
# Unit tests
go test ./internal/...

# Contract tests
go test ./tests/contract/...

# Integration tests
go test ./tests/integration/...

# Security tests
go test ./tests/security/...

# E2E tests
go test ./tests/e2e/...
```

## Project Structure Overview

```
.
├── main.go              # Application entry point (Wails v3 initialization)
├── build/
│   ├── config.yml       # Wails v3 desktop configuration
│   └── Taskfile.yml     # Build tasks
├── internal/
│   ├── app/             # Wails bindings (frontend ↔ backend bridge)
│   ├── service/         # Business logic (AI, DB, KB, Dashboard, Export)
│   ├── repository/      # JSON file-based persistence
│   ├── auditor/         # SQL safety auditing
│   └── model/           # DTOs and entities
├── frontend/
│   ├── src/
│   │   ├── components/  # Reusable UI components
│   │   ├── pages/       # Screen-level components
│   │   └── stores/      # Zustand state management
│   └── package.json
├── scripts/             # Helper scripts (start.sh, test.sh, check-deps.sh)
└── tests/               # Test suites (contract, integration, e2e, security)
```

## Architecture

- **Frontend → App Binding → Service → Repository** unidirectional flow
- `internal/app/` contains ONLY Wails binding methods (no business logic)
- `internal/service/<domain>/` contains pure business logic by domain
- `internal/repository/` handles file-based JSON persistence
- `internal/auditor/` enforces SQL safety (blocks write operations by default)

## Configuration

Application settings are stored locally in:
- **macOS**: `~/.dataagent/`
- **Windows**: `%USERPROFILE%\.dataagent\`
- **Linux**: `~/.dataagent/`

## Troubleshooting

### Application fails to launch

1. Ensure Go 1.26+ is installed: `go version`
2. Ensure Node.js 18+ is installed: `node --version`
3. Ensure Wails v3 CLI is installed: `wails3 version`
4. Delete `frontend/node_modules` and run `npm install` again
5. Clean build cache: `wails3 build -clean`

### Tests fail with database errors

Tests use in-memory SQLite and mock drivers. No external database is required.
If SQLite tests fail, ensure `modernc.org/sqlite` is available:
```bash
go mod download modernc.org/sqlite
```

### Frontend hot-reload not working

1. Check that the Vite dev server started on the expected port
2. Restart `wails3 dev -config ./build/config.yml`
3. Check WebView developer console for JavaScript errors

## Useful Commands

| Command | Description |
|---------|-------------|
| `wails3 dev -config ./build/config.yml` | Run in development mode with hot reload |
| `wails3 build -config ./build/config.yml` | Build production binary |
| `./scripts/start.sh dev` | Run dev mode via helper script |
| `./scripts/start.sh build` | Build via helper script |
| `./scripts/test.sh` | Run full test suite |
| `./scripts/test.sh coverage` | Generate coverage report |
| `go test ./...` | Run all Go tests |
| `go test -race ./...` | Run Go tests with race detector |
| `go test -coverprofile=coverage.out ./...` | Run with coverage |
