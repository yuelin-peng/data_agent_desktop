# Quickstart: Text2SQL Chat Skill Module

**Date**: 2026-05-19  
**Feature**: Text2SQL Chat Skill Module  
**Branch**: `005-text2sql-chat-skill`

## Prerequisites

- **Node.js**: 20.x or later
- **Go**: 1.21 or later
- **Ollama**: Installed and running locally (`http://localhost:11434`)
- **Database**: MySQL 5.7+, PostgreSQL 12+, SQL Server 2019+, or SQLite 3+

## Installation

### 1. Clone and Checkout Branch

```bash
git checkout 005-text2sql-chat-skill
```

### 2. Install Node.js Dependencies

```bash
npm install
cd frontend && npm install && cd ..
```

### 3. Install Go Dependencies

```bash
cd go-text2sql
go mod download
cd ..
```

### 4. Install Ollama and Pull Model

```bash
# Install Ollama (macOS)
brew install ollama

# Start Ollama service
ollama serve

# Pull recommended model (in another terminal)
ollama pull codellama:7b-code
```

## Build

### Build Go Subprocess

```bash
cd go-text2sql

# Development build
go build -o ../bin/go-text2sql .

# Production build (static, no CGO)
CGO_ENABLED=0 go build -ldflags="-s -w" -o ../bin/go-text2sql .

# Cross-compile for Windows (from macOS/Linux)
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o ../bin/go-text2sql.exe .

cd ..
```

### Build Wails App

```bash
# Development build
npm run build

# Build with frontend
npm run build:renderer
cd frontend && npm run build && cd ..
```

## Configuration

### Go Subprocess Config

Create `go-text2sql/config.yaml`:

```yaml
app:
  name: "dataagent-text2sql"
  version: "1.0.0"
  environment: "development"

llm:
  provider: "ollama"
  endpoint: "http://localhost:11434"
  model: "codellama:7b-code"
  temperature: 0.1
  max_tokens: 2048

discovery:
  max_candidate_tables: 10
  fuzzy_match_threshold: 0.3
  expand_foreign_keys: true

security:
  mode: "read_only"
  allowed_operations:
    - "SELECT"
  forbidden_keywords:
    - "DROP"
    - "DELETE"
    - "INSERT"
    - "UPDATE"
    - "ALTER"
    - "TRUNCATE"
  resource_limits:
    max_rows: 100
    max_memory_mb: 50

execution:
  isolation_level: "full"
  timeout:
    total: "10s"
    query_build: "2s"
    query_execute: "7s"
  retry:
    enabled: true
    max_attempts: 3

audit:
  enabled: true
  level: "detailed"
```

### Wails App Config

The Wails app reads database connection settings from its existing SQLite configuration UI. No additional config needed for Text2SQL skill.

## Run

### Run Go Subprocess Standalone (for testing)

```bash
./bin/go-text2sql -stdio < test_request.json
```

Example test request (`test_request.json`):
```json
{"action":"execute","session_id":"test-1","connection_string":"user:pass@tcp(localhost:3306)/mydb","dialect":"mysql","query":"show top 10 products"}
```

### Run Wails App in Development Mode

```bash
# Terminal 1: Start Ollama
ollama serve

# Terminal 2: Start Wails app
npm run dev
```

### Using the Text2SQL Skill

1. **Open the app** and connect to a database via the connection settings
2. **Open a chat session** or create a new one
3. **Activate Text2SQL skill**:
   - Type `/sql` followed by your natural language query, OR
   - Click the "SQL" button in the chat toolbar
4. **Submit your query** (e.g., "Show me sales by region last quarter")
5. **Watch the pipeline** progress in real-time:
   - Discovery stage: System identifies relevant tables
   - Generation stage: LLM generates SQL
   - Audit stage: Security checks run
   - Execution stage: Query runs against database
6. **View results** in the chat as a formatted table
7. **Load More**: If results exceed 100 rows, click "Load More" for next batch

## Test

### Go Subprocess Tests

```bash
cd go-text2sql

# Run all tests
go test ./...

# Run with coverage
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Run integration tests (requires Docker)
go test -tags=integration ./tests/integration/...
```

### Frontend Tests

```bash
cd frontend
npm test
```

### E2E Tests

```bash
# Start app in test mode
npm run test:e2e

# Or with Playwright
npx playwright test tests/e2e/text2sql.spec.ts
```

### Manual Test Scenarios

1. **Basic Query**: "Show all employees"
2. **Multi-table JOIN**: "Show orders with customer names and product prices"
3. **Aggregation**: "What were total sales by month in 2024?"
4. **Security Test**: "Delete all users" → Should be blocked
5. **Large Result**: "Select all from big_table" → Should LIMIT to 100 with Load More
6. **Offline LLM**: Stop Ollama → Should fail fast with clear error
7. **Concurrent Queries**: Submit 3 queries simultaneously → All should run independently

## Troubleshooting

### Go subprocess won't start

- Check Go version: `go version` (must be 1.21+)
- Check binary exists: `ls bin/go-text2sql`
- Check binary permissions: `chmod +x bin/go-text2sql`

### Ollama connection errors

- Verify Ollama is running: `curl http://localhost:11434/api/tags`
- Check model is pulled: `ollama list`
- Try restarting Ollama: `ollama serve`

### Database connection errors

- Verify DSN format for your database type
- Check database is accessible from localhost
- Verify user has SELECT privileges only

### Stream events not appearing in UI

- Check DevTools console for IPC errors
- Verify `session_id` matches between request and events
- Check Go subprocess stdout in main process logs

## Development Workflow

### Adding a New Database Driver

1. Add driver package to `go-text2sql/drivers/`
2. Implement `RegisterDriver()` function
3. Add dialect-specific metadata queries in `go-text2sql/internal/topology/`
4. Add prompt examples for dialect in `go-text2sql/internal/prompt/`
5. Update `go-text2sql/config/config.go` with new driver config

### Modifying Pipeline Stages

1. Edit the relevant stage in `go-text2sql/core/skill_impl.go`
2. Update event emission in `go-text2sql/core/stream_manager.go`
3. Update frontend event handling in `src/renderer/hooks/useText2SqlStream.ts`
4. Update contract docs in `specs/005-text2sql-chat-skill/contracts/`

### Adding Security Rules

1. Edit `go-text2sql/core/security_audit.go` for new checks
2. Update `go-text2sql/core/permission_controller.go` for keyword lists
3. Add test cases in `go-text2sql/tests/guard_test.go`

## Deployment

### Packaging for Distribution

The Go subprocess binary must be bundled with the Wails app:

```bash
# Build Go binary for target platform
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -o bin/go-text2sql-darwin-arm64 ./go-text2sql

# Package with Wails
npm run build:mac

# The Go binary should be copied to Resources/bin/ in the .app bundle
```

### Platform-Specific Notes

**macOS**:
- Code-sign the Go binary: `codesign --sign "Developer ID" bin/go-text2sql`
- Notarize the Wails app bundle

**Windows**:
- Build Go binary with `GOOS=windows GOARCH=amd64`
- Include `go-text2sql.exe` in installer

**Linux**:
- Build Go binary with `GOOS=linux GOARCH=amd64`
- Include in AppImage or deb package
