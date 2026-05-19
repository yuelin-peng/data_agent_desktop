# Research: Database Driver Implementation & Frontend Backend Separation

**Feature**: Database Driver Fixes and Frontend Backend Separation  
**Date**: 2026-05-19  
**Branch**: 004-fix-db-drivers-frontend-refactor

## Decisions

### Database Driver Libraries

**Decision**: Use the following standard Go database drivers:
- **MySQL**: `github.com/go-sql-driver/mysql` v1.8.1 — Most widely used, pure Go, supports connection pooling
- **PostgreSQL**: `github.com/lib/pq` v1.10.9 — Standard PostgreSQL driver for Go, supports SSL and advanced features
- **SQL Server**: `github.com/microsoft/go-mssqldb` v1.7.2 — Official Microsoft driver, supports Azure AD authentication
- **SQLite**: `modernc.org/sqlite` v1.29.10 — Pure Go implementation (no CGO), simplifies cross-compilation

**Rationale**: These are the most mature and widely-adopted drivers in the Go ecosystem. All support `database/sql` interface, enabling uniform connection management. The SQLite choice of `modernc.org/sqlite` over `github.com/mattn/go-sqlite3` eliminates CGO dependency, which simplifies cross-platform builds for desktop distribution.

**Alternatives considered**:
- `github.com/jackc/pgx` for PostgreSQL — More performant but adds complexity; `lib/pq` is sufficient for this use case
- `github.com/denisenkom/go-mssqldb` for SQL Server — Deprecated; `microsoft/go-mssqldb` is the successor

### Connection Pooling Strategy

**Decision**: Use `database/sql` built-in connection pooling with driver-specific defaults:
- MaxOpenConns: 25 (default)
- MaxIdleConns: 25 (default)
- ConnMaxLifetime: 5 minutes
- Implement per-driver customization via configuration

**Rationale**: The standard library pooling is well-tested and sufficient for a desktop application. Desktop apps typically have 1-5 concurrent users, so aggressive pooling isn't needed. Timeouts prevent stale connections.

### Test Infrastructure

**Decision**: Use Docker containers via shell scripts and Go test helpers for integration testing.

**Rationale**: 
- `testcontainers-go` requires Docker-in-Docker for CI, adding complexity
- Simple Docker Compose or shell scripts with `docker run` provide sufficient isolation
- SQLite tests can use temporary files (no container needed)
- Each test suite starts/stops its own database container

**Implementation approach**:
- Create `scripts/test-db-setup.sh` to start containers
- Create `scripts/test-db-teardown.sh` to stop containers
- Use `*_integration_test.go` build tags to separate integration tests
- Integration tests check for `TEST_DB_HOST` environment variable

### Frontend-Backend Communication

**Decision**: Use Wails v3 runtime events and service bindings for all frontend-backend communication.

**Rationale**: 
- Wails v3 provides automatic TypeScript bindings for Go methods
- Existing binding infrastructure in `internal/app/` should be filled with actual implementations
- Frontend stores remain for UI state only; all data operations go through Wails bindings

### Error Handling Pattern

**Decision**: Implement structured error responses as required by Constitution Principle III.

**Format**:
```json
{
  "code": 1001,
  "message": "Connection failed",
  "detail": "Unable to reach database at localhost:3306"
}
```

**Rationale**: 
- Constitution explicitly requires this format
- Frontend can translate codes to user-friendly messages
- Preserves debugging information without exposing internals

## Open Questions Resolved

| Question | Resolution |
|----------|------------|
| Which database driver libraries? | Standard mature libraries: go-sql-driver/mysql, lib/pq, microsoft/go-mssqldb, modernc.org/sqlite |
| How to test without permanent DBs? | Docker containers with shell script orchestration |
| What constitutes "production" code? | All tests pass, static analysis clean, graceful error recovery, input validation |
| Scope of frontend refactoring? | All existing business logic in frontend must be moved to backend |

## Risk Assessment

| Risk | Likelihood | Impact | Mitigation |
|------|------------|--------|------------|
| SQL Server driver requires Windows-specific features | Low | Medium | Use cross-platform connection string format; test on both Windows and macOS |
| SQLite file locking issues in concurrent tests | Medium | Low | Use unique temp files per test; implement test cleanup |
| Frontend refactoring breaks existing UI | Medium | High | Maintain component interfaces; only change internal implementation |
| Database driver dependencies increase binary size | High | Low | Drivers are lightweight; desktop app size increase is acceptable |

## References

- [Go database/sql documentation](https://pkg.go.dev/database/sql)
- [go-sql-driver/mysql](https://github.com/go-sql-driver/mysql)
- [lib/pq](https://github.com/lib/pq)
- [microsoft/go-mssqldb](https://github.com/microsoft/go-mssqldb)
- [modernc.org/sqlite](https://gitlab.com/cznic/sqlite)
- [Wails v3 Runtime documentation](https://v3.wails.io)
