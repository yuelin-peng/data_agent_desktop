# Quickstart: DataAgent-Desktop Development

**Date**: 2026-05-16
**Feature**: DataAgent-Desktop

## Prerequisites

- Go 1.23 or later
- Node.js 20 or later
- npm or pnpm
- Docker (for integration tests via testcontainers-go)
- macOS or Windows development machine

## Repository Setup

```bash
# Clone the repository
git clone <repo-url>
cd data_agent_desktop

# Install Go dependencies
go mod download

# Install frontend dependencies
cd frontend
npm install
cd ..
```

## Development Workflow

### Running in Dev Mode

Wails v3 provides a live-reload development environment:

```bash
# From repository root
wails3 dev
```

This will:
1. Start the Vite development server for the React frontend
2. Compile and hot-reload the Go backend
3. Open the desktop application window

### Frontend-Only Development

For rapid UI iteration without the Go backend:

```bash
cd frontend
npm run dev
```

The frontend will run in a browser at `http://localhost:5173`. Mock Wails bindings
are provided in `frontend/src/lib/mock-bindings.ts` for standalone development.

### Building for Production

```bash
# Build for current platform
wails3 build

# Build for all target platforms (requires cross-compilation setup)
wails3 build -platform windows/amd64,darwin/amd64,darwin/arm64
```

Output binaries are placed in `build/bin/`.

## Testing

### Unit Tests (Go)

```bash
go test ./internal/...
```

### Unit Tests (Frontend)

```bash
cd frontend
npm test
```

### Integration Tests

Integration tests require Docker for testcontainers-go:

```bash
# Run all integration tests (spins up MySQL, PostgreSQL, SQL Server containers)
go test ./tests/integration/... -tags=integration

# Run with specific database only
go test ./tests/integration/... -tags=integration -run=MySQL
```

Note: SQL Server testcontainers require Docker Desktop with sufficient memory (4GB+).

### Security Injection Tests

```bash
go test ./tests/security/... -v
```

This suite contains 50+ malicious SQL patterns and MUST maintain 100% pass rate.

### Mock Mode Tests

```bash
# Test with Mock LLM (no cloud API calls)
MOCK_LLM=true go test ./internal/service/ai/...

# Test with Mock DB (no real database needed)
MOCK_DB=true go test ./internal/service/db/...
```

## Project Structure Quick Reference

```
/
├── frontend/              # React + Vite application
│   ├── src/
│   │   ├── components/    # Reusable UI components (Shadcn UI)
│   │   ├── pages/         # Route-level pages
│   │   ├── stores/        # Zustand state management
│   │   └── lib/           # Utilities and API clients
│   └── tests/             # Frontend tests
│
├── internal/
│   ├── app/               # Wails bindings (bridge layer)
│   ├── service/           # Business logic
│   │   ├── ai/            # LLM interaction & MCP protocol
│   │   ├── db/            # Database connectors & SQL execution
│   │   └── kb/            # Knowledge base & vector search
│   ├── repository/        # Local SQLite persistence
│   ├── auditor/           # SQL safety & AST scanning
│   └── model/             # Shared DTOs and entities
│
├── tests/                 # Test suites
│   ├── integration/       # testcontainers-go tests
│   ├── contract/          # Wails binding contracts
│   └── security/          # Injection test suite
│
├── main.go                # Application entry point
├── build/config.yml       # Wails3 build configuration
├── Taskfile.yml           # Wails3 task runner
└── go.mod                 # Go module definition
```

## Adding a New Database Dialect

1. Implement `DialectAdapter` interface in `internal/service/db/dialects/`.
2. Add dialect-specific AST safety rules in `internal/auditor/dialects/`.
3. Add testcontainers configuration in `tests/integration/`.
4. Update `ConnectionProfileDTO.dbType` union type in frontend.

## Troubleshooting

### Wails dev server fails to start

- Ensure Node.js 20+ is installed: `node --version`
- Clear frontend node_modules: `cd frontend && rm -rf node_modules && npm install`

### testcontainers-go tests timeout

- Ensure Docker Desktop is running.
- Increase test timeout: `go test -timeout 10m ./tests/integration/...`
- SQL Server tests require Docker memory limit >= 4GB.

### Cross-compilation fails

- Ensure `modernc.org/sqlite` is used (CGO-free).
- For Windows from macOS: `brew install mingw-w64`
- For macOS from Linux: Requires Xcode toolchain (not supported from Linux).

### SQLite database locked errors in tests

- Each test MUST use a unique database file or in-memory URI:
  `file:test.db?_pragma=journal_mode(WAL)`
- Close all connections in `t.Cleanup()`.
