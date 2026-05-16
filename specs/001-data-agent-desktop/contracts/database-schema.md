# Database Schema Contract

**Date**: 2026-05-16
**Feature**: DataAgent-Desktop

## Overview

This document defines the local SQLite database schema used by DataAgent-Desktop for
configuration, query history, dashboard state, audit logging, and metadata caching.

The schema is versioned using a simple `schema_version` table. Migrations are applied
sequentially on application startup.

## Schema Versioning

### Table: `schema_version`

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| version | INTEGER | PRIMARY KEY | Migration version number |
| applied_at | DATETIME | NOT NULL DEFAULT CURRENT_TIMESTAMP | When migration was applied |

## Migrations

### Version 1 — Initial Schema

```sql
CREATE TABLE connection_profiles (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    db_type TEXT NOT NULL CHECK(db_type IN ('mysql', 'postgres', 'sqlserver', 'sqlite')),
    host TEXT,
    port INTEGER,
    database_name TEXT,
    username TEXT,
    keyring_key TEXT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE query_sessions (
    id TEXT PRIMARY KEY,
    connection_id TEXT NOT NULL REFERENCES connection_profiles(id) ON DELETE CASCADE,
    natural_language TEXT NOT NULL,
    generated_sql TEXT NOT NULL,
    dialect TEXT NOT NULL,
    status TEXT NOT NULL CHECK(status IN ('pending', 'success', 'error', 'blocked')),
    execution_time_ms INTEGER,
    row_count INTEGER,
    visualization_type TEXT,
    result_snapshot BLOB,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_query_sessions_connection_created ON query_sessions(connection_id, created_at DESC);

CREATE TABLE dashboards (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT,
    layout_json TEXT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE dashboard_widgets (
    id TEXT PRIMARY KEY,
    dashboard_id TEXT NOT NULL REFERENCES dashboards(id) ON DELETE CASCADE,
    query_session_id TEXT REFERENCES query_sessions(id) ON DELETE SET NULL,
    widget_type TEXT NOT NULL,
    title TEXT NOT NULL,
    config_json TEXT NOT NULL,
    position_json TEXT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE business_metrics (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT,
    formula TEXT NOT NULL,
    connection_id TEXT REFERENCES connection_profiles(id) ON DELETE CASCADE,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE field_aliases (
    id TEXT PRIMARY KEY,
    connection_id TEXT NOT NULL REFERENCES connection_profiles(id) ON DELETE CASCADE,
    table_name TEXT NOT NULL,
    column_name TEXT NOT NULL,
    alias TEXT NOT NULL,
    description TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(connection_id, table_name, column_name)
);

CREATE TABLE knowledge_documents (
    id TEXT PRIMARY KEY,
    filename TEXT NOT NULL,
    content TEXT NOT NULL,
    chunk_count INTEGER NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE document_chunks (
    id TEXT PRIMARY KEY,
    document_id TEXT NOT NULL REFERENCES knowledge_documents(id) ON DELETE CASCADE,
    chunk_text TEXT NOT NULL,
    embedding_blob BLOB,
    keywords TEXT
);

CREATE TABLE audit_logs (
    id TEXT PRIMARY KEY,
    query_session_id TEXT REFERENCES query_sessions(id) ON DELETE SET NULL,
    event_type TEXT NOT NULL CHECK(event_type IN ('sql_generated', 'safety_passed', 'safety_blocked', 'executed', 'error')),
    details_json TEXT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_audit_logs_created ON audit_logs(created_at DESC);

CREATE TABLE app_config (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE schema_cache (
    id TEXT PRIMARY KEY,
    connection_id TEXT NOT NULL REFERENCES connection_profiles(id) ON DELETE CASCADE,
    table_name TEXT NOT NULL,
    column_name TEXT NOT NULL,
    data_type TEXT NOT NULL,
    comment TEXT,
    sample_values TEXT,
    keywords TEXT,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(connection_id, table_name, column_name)
);

INSERT INTO schema_version (version) VALUES (1);
```

## Constraints & Rules

1. **Foreign Key Enforcement**: SQLite foreign keys MUST be enabled via
   `PRAGMA foreign_keys = ON` on every connection.

2. **Audit Log Immutability**: The `audit_logs` table is append-only. Application code
   MUST NOT provide UPDATE or DELETE operations.

3. **Query Session FIFO Cleanup**: When storage quota is reached, delete from
   `query_sessions` ordered by `created_at ASC`, but only if the session is not
   referenced by any `dashboard_widgets`.

4. **Dashboard Widget Integrity**: On `query_session` deletion (FIFO cleanup), set
   `dashboard_widgets.query_session_id` to NULL rather than deleting the widget.
   The frontend MUST handle null query sessions by displaying a "Data refreshed" placeholder.

5. **Schema Cache Refresh**: `schema_cache` entries older than 7 days SHOULD be
   refreshed on next connection use.

## Migration Strategy

Migrations are executed sequentially on application startup using a simple runner:

1. Read current version from `schema_version`.
2. For each migration file `NNN_description.sql` where `NNN > current_version`:
   a. Execute within a transaction.
   b. Insert `NNN` into `schema_version`.
3. If any migration fails, rollback and abort startup with error.

Migration files are embedded in the Go binary using `embed`.
