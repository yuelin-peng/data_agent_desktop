# Data Model: Chat Dashboard Integration

**Feature**: 013-chat-dashboard-integration  
**Date**: 2026-05-25  
**Spec**: specs/013-chat-dashboard-integration/spec.md

## Overview

This feature extends the existing SQLite schema (from spec 012-optimize-ui-storage) with new tables for dashboards, pinned charts, dashboard inputs, and session drafts. Dashboards currently use FileDB (deprecated); this plan migrates them to SQLite.

## Entity Relationships

```
connection_profiles ||--o{ chat_sessions : has
connection_profiles ||--o{ dashboards : has
chat_sessions ||--o{ chat_messages : contains
chat_sessions ||--o{ session_drafts : has
dashboards ||--o{ pinned_charts : contains
dashboards ||--o{ dashboard_inputs : has
pinned_charts ||--o{ chart_inputs : filtered_by
```

## Schema

### Table: `chat_sessions` (Extended)

Existing table with one new column for draft persistence.

```sql
ALTER TABLE chat_sessions ADD COLUMN draft_content TEXT;
```

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | TEXT | PK | UUID v4 |
| name | TEXT | NOT NULL | Display name |
| connection_id | TEXT | FK → connection_profiles.id | Associated DB connection |
| created_at | DATETIME | NOT NULL | Creation timestamp |
| deleted_at | DATETIME | NULL | Soft-delete timestamp |
| draft_content | TEXT | NULL | Unsent message draft |

### Table: `dashboards` (New — SQLite Migration)

Replaces FileDB storage with SQLite. Soft-delete aligns with session pattern.

```sql
CREATE TABLE dashboards (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  description TEXT,
  connection_id TEXT NOT NULL REFERENCES connection_profiles(id),
  layout_json TEXT NOT NULL DEFAULT '[]',
  auto_refresh_enabled BOOLEAN NOT NULL DEFAULT 0,
  auto_refresh_interval_seconds INTEGER NOT NULL DEFAULT 30,
  created_at DATETIME NOT NULL,
  updated_at DATETIME NOT NULL,
  deleted_at DATETIME
);

CREATE INDEX idx_dashboards_connection ON dashboards(connection_id);
CREATE INDEX idx_dashboards_deleted ON dashboards(deleted_at) WHERE deleted_at IS NULL;
```

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | TEXT | PK | UUID v4 |
| name | TEXT | NOT NULL | Display name |
| description | TEXT | NULL | Optional description |
| connection_id | TEXT | FK, NOT NULL | Scoped to connection |
| layout_json | TEXT | NOT NULL | react-grid-layout JSON |
| auto_refresh_enabled | BOOLEAN | NOT NULL DEFAULT 0 | Auto-refresh toggle |
| auto_refresh_interval_seconds | INTEGER | NOT NULL DEFAULT 30 | Refresh interval |
| created_at | DATETIME | NOT NULL | Creation timestamp |
| updated_at | DATETIME | NOT NULL | Last update timestamp |
| deleted_at | DATETIME | NULL | Soft-delete timestamp |

### Table: `pinned_charts` (New)

Represents a SQL query pinned as a chart on a dashboard.

```sql
CREATE TABLE pinned_charts (
  id TEXT PRIMARY KEY,
  dashboard_id TEXT NOT NULL REFERENCES dashboards(id),
  message_id TEXT NOT NULL REFERENCES chat_messages(id),
  title TEXT NOT NULL,
  chart_type TEXT NOT NULL CHECK(chart_type IN ('bar','line','area','pie','table','metric','scatter')),
  sql_query TEXT NOT NULL,
  config_json TEXT NOT NULL DEFAULT '{}',
  position_json TEXT NOT NULL DEFAULT '{}',
  created_at DATETIME NOT NULL,
  updated_at DATETIME NOT NULL
);

CREATE INDEX idx_charts_dashboard ON pinned_charts(dashboard_id);
```

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | TEXT | PK | UUID v4 |
| dashboard_id | TEXT | FK, NOT NULL | Parent dashboard |
| message_id | TEXT | FK, NOT NULL | Source chat message |
| title | TEXT | NOT NULL | Chart title |
| chart_type | TEXT | NOT NULL | One of 7 supported types |
| sql_query | TEXT | NOT NULL | Executed SQL |
| config_json | TEXT | NOT NULL | Chart-specific config (axes, colors) |
| position_json | TEXT | NOT NULL | Grid position JSON |
| created_at | DATETIME | NOT NULL | Creation timestamp |
| updated_at | DATETIME | NOT NULL | Last update timestamp |

### Table: `dashboard_inputs` (New)

Global filter controls on a dashboard.

```sql
CREATE TABLE dashboard_inputs (
  id TEXT PRIMARY KEY,
  dashboard_id TEXT NOT NULL REFERENCES dashboards(id),
  field_name TEXT NOT NULL,
  input_type TEXT NOT NULL CHECK(input_type IN ('dropdown','date')),
  label TEXT NOT NULL,
  default_value TEXT,
  config_json TEXT NOT NULL DEFAULT '{}',
  created_at DATETIME NOT NULL,
  updated_at DATETIME NOT NULL
);

CREATE INDEX idx_inputs_dashboard ON dashboard_inputs(dashboard_id);
```

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | TEXT | PK | UUID v4 |
| dashboard_id | TEXT | FK, NOT NULL | Parent dashboard |
| field_name | TEXT | NOT NULL | Target SQL field name |
| input_type | TEXT | NOT NULL | `dropdown` or `date` |
| label | TEXT | NOT NULL | Display label |
| default_value | TEXT | NULL | Default filter value |
| config_json | TEXT | NOT NULL | Options, date format, etc. |
| created_at | DATETIME | NOT NULL | Creation timestamp |
| updated_at | DATETIME | NOT NULL | Last update timestamp |

## State Transitions

### Chat Session

```
[Active] --rename--> [Active] (name updated)
[Active] --delete--> [Soft-Deleted] (deleted_at set, hidden from UI)
[Soft-Deleted] --(v1: no restore)--> [Soft-Deleted] (retained indefinitely)
```

### Dashboard

```
[Active] --rename--> [Active]
[Active] --delete--> [Soft-Deleted] (deleted_at set, charts hidden)
[Soft-Deleted] --(v1: no restore)--> [Soft-Deleted]
```

### Pinned Chart

```
[Created] --change type--> [Active] (chart_type updated)
[Active] --refresh--> [Active] (data re-queried)
[Active] --dashboard deleted--> [Soft-Deleted] (cascades with parent)
```

## Validation Rules

1. **Dashboard name uniqueness**: Names must be unique per connection; duplicates appended with discriminator
2. **Chart type constraint**: Must be one of `bar`, `line`, `area`, `pie`, `table`, `metric`, `scatter`
3. **Input type constraint**: Must be `dropdown` or `date`
4. **SQL validation**: Query must execute successfully before pinning (FR-018)
5. **Field compatibility**: Dashboard inputs only filter charts referencing the same field name
6. **Referential integrity**: `ON DELETE RESTRICT` on `dashboard_id` to prevent orphaned charts

## Migration Plan

### FileDB → SQLite (Dashboards)

1. Create new SQLite tables (`dashboards`, `pinned_charts`, `dashboard_inputs`)
2. On first run after update, detect existing FileDB dashboards
3. If found, migrate to SQLite with `deleted_at = NULL`
4. After migration, mark FileDB dashboards as migrated (do not delete for safety)
5. All new dashboard operations use SQLite exclusively

### Chat Sessions (Draft Column)

1. Add `draft_content` column via `ALTER TABLE`
2. Default `NULL` (no draft)
3. No data migration needed
