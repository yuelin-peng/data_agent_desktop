# Quickstart: Database Driver Fixes and Frontend Backend Separation

**Feature**: Database Driver Fixes and Frontend Backend Separation  
**Date**: 2026-05-19  
**Plan**: [plan.md](plan.md)

## Prerequisites

- Go 1.26 or later
- Node.js 18+ and npm
- Docker Desktop (for integration tests)
- Git

## Environment Setup

### 1. Clone and Checkout

```bash
git clone <repository-url>
cd data_agent_desktop
git checkout 004-fix-db-drivers-frontend-refactor
```

### 2. Install Go Dependencies

```bash
go mod download
go mod tidy
```

### 3. Install Frontend Dependencies

```bash
cd frontend
npm install
cd ..
```

### 4. Verify Installation

```bash
go build -o bin/dataagent .
```

Expected: Build succeeds with no errors.

## Running the Application

### Development Mode

```bash
# Terminal 1: Start Wails dev server
wails dev

# Terminal 2: Start frontend dev server (if needed separately)
cd frontend
npm run dev
```

### Production Build

```bash
# Build for current platform
wails build

# Build for specific platform
wails build -platform windows/amd64
wails build -platform darwin/universal
```

## Testing

### Unit Tests

```bash
# Run all unit tests
go test ./...

# Run with verbose output
go test -v ./...

# Run specific package tests
go test ./internal/service/db/...
go test ./internal/app/...
```

### Integration Tests

Integration tests require Docker containers. Use the provided scripts:

```bash
# Start test databases
./scripts/test-db-setup.sh

# Run integration tests
go test -tags=integration ./tests/integration/...

# Stop test databases
./scripts/test-db-teardown.sh
```

### Security Tests

```bash
go test ./tests/security/...
```

### E2E Tests

```bash
# Build first
wails build

# Run E2E tests
cd tests/e2e
npx playwright test
```

### All Tests

```bash
# Run everything (unit + integration + security)
./scripts/run-all-tests.sh
```

## Database Configuration

### Test Database Setup

The `scripts/test-db-setup.sh` script starts the following containers:

| Database | Container | Port | Credentials |
|----------|-----------|------|-------------|
| MySQL | mysql:8.0 | 3306 | root/password |
| PostgreSQL | postgres:16 | 5432 | postgres/password |
| SQL Server | mssql/server:2022 | 1433 | sa/YourStrong@Passw0rd |

SQLite tests use temporary files and do not require Docker.

### Manual Database Testing

```bash
# Test MySQL connection
go run ./cmd/test-connection --type=mysql --host=localhost --port=3306 --database=test --user=root --password=password

# Test PostgreSQL connection
go run ./cmd/test-connection --type=postgres --host=localhost --port=5432 --database=test --user=postgres --password=password

# Test SQL Server connection
go run ./cmd/test-connection --type=sqlserver --host=localhost --port=1433 --database=master --user=sa --password=YourStrong@Passw0rd

# Test SQLite connection
go run ./cmd/test-connection --type=sqlite --database=/path/to/test.db
```

## Frontend Development

### Project Structure

```
frontend/src/
├── components/     # Reusable UI components
├── pages/          # Screen-level components
├── stores/         # Zustand state management (UI state only)
├── hooks/          # React hooks
└── lib/            # Utilities
```

### State Management Rules

- **Stores hold UI state only**: loading flags, active tabs, form inputs
- **No business logic in stores**: All data operations go through Wails bindings
- **No data transformation**: Backend returns formatted data ready for display

### Calling Backend APIs

```typescript
import { QueryExecute, ConnectionList } from '../../bindings/github.com/dataagent/desktop/internal/app';

// Execute a query
const result = await QueryExecute({
  connectionId: 'conn-123',
  naturalLanguage: 'Show me sales by region',
  visualizationType: 'bar'
});

// List connections
const connections = await ConnectionList();
```

### Error Handling

```typescript
try {
  const result = await QueryExecute(request);
} catch (error) {
  // error is structured: { code, message, detail, timestamp, severity }
  showNotification(error.message, error.severity);
  console.error('Detail:', error.detail);
}
```

## Backend Development

### Project Structure

```
internal/
├── app/           # Wails binding layer (thin, no business logic)
├── service/       # Business logic layer
│   ├── db/        # Database drivers and services
│   ├── ai/        # AI/LLM services
│   ├── kb/        # Knowledge base services
│   ├── dashboard/ # Dashboard services
│   └── export/    # Export services
├── repository/    # Data persistence
├── auditor/       # SQL security auditing
└── model/         # Shared DTOs and entities
```

### Adding a New Binding

1. Add method to `internal/app/*.go`
2. Keep method thin - delegate to service layer
3. Return structured errors using `model.ErrorDTO`
4. Run `wails generate bindings` to update TypeScript bindings

### Adding a Database Driver

1. Implement `Connector` interface in `internal/service/db/`
2. Add to `ConnectorFactory`
3. Add connection string builder
4. Add error message formatting
5. Add unit tests
6. Add integration tests with Docker container

## Debugging

### Backend Logs

```bash
# Run with debug logging
LOG_LEVEL=debug go run .

# Structured logging output
{"level":"info","time":"2026-05-19T10:00:00Z","message":"Query executed","session_id":"abc123","duration_ms":250}
```

### Frontend Logs

Open browser DevTools (Ctrl+Shift+I or Cmd+Option+I) to see:
- Console logs
- Network requests (Wails runtime calls)
- React component tree

### Database Connection Issues

1. Verify Docker container is running: `docker ps`
2. Check connection parameters (host, port, credentials)
3. Test with database CLI tool first
4. Enable debug logging for connection details

## Common Tasks

### Reset Test Databases

```bash
./scripts/test-db-teardown.sh
./scripts/test-db-setup.sh
```

### Update Bindings After API Changes

```bash
wails generate bindings
```

### Run Static Analysis

```bash
go vet ./...
go fmt ./...
```

### Check Test Coverage

```bash
go test -cover ./...
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## Troubleshooting

### Build Failures

**Issue**: `go: module github.com/... requires go >= 1.26`
**Solution**: Update Go to 1.26 or later

**Issue**: `frontend build failed`
**Solution**: Run `cd frontend && npm install` then retry

### Test Failures

**Issue**: Integration tests fail with "connection refused"
**Solution**: Run `./scripts/test-db-setup.sh` first

**Issue**: SQLite tests fail with "database is locked"
**Solution**: Ensure no other process is accessing the test database file

### Runtime Issues

**Issue**: "Driver not available" error
**Solution**: Run `go mod tidy` to ensure all driver dependencies are installed

**Issue**: Frontend shows "Connection failed" but backend logs show success
**Solution**: Check Wails runtime events are properly emitted

## Resources

- [Wails v3 Documentation](https://v3.wails.io)
- [Go database/sql Tutorial](https://go.dev/doc/tutorial/database-access)
- [MySQL Driver Documentation](https://github.com/go-sql-driver/mysql)
- [PostgreSQL Driver Documentation](https://github.com/lib/pq)
- [SQL Server Driver Documentation](https://github.com/microsoft/go-mssqldb)
- [SQLite Driver Documentation](https://gitlab.com/cznic/sqlite)
