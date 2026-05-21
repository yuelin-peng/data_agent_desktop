# Contract: Text2SQL Pipeline Protocol (stdio)

**Date**: 2026-05-19  
**Version**: 1.0  
**Scope**: NDJSON line protocol between Wails main process and Go Text2SQL subprocess

## Protocol Overview

- **Transport**: stdin/stdout pipes
- **Format**: Newline-Delimited JSON (NDJSON)
- **Encoding**: UTF-8
- **Direction**: Bidirectional
  - Wails → Go: Requests (stdin)
  - Go → Wails: Events (stdout)
- **Concurrency**: Multiple concurrent sessions supported; each message includes `session_id`

## Message Format

All messages are single-line JSON objects terminated by `\n`.

### Request Message (Wails → Go)

```json
{
  "action": "execute",
  "session_id": "550e8400-e29b-41d4-a716-446655440000",
  "connection_string": "user:pass@tcp(localhost:3306)/db?charset=utf8mb4",
  "dialect": "mysql",
  "query": "Show me top 10 products by revenue"
}
```

**Fields**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| action | string | Yes | `execute` or `cancel` |
| session_id | string | Yes | UUID v4 identifying this pipeline |
| connection_string | string | Yes* | Database DSN (required for `execute`) |
| dialect | string | Yes* | `mysql`, `postgres`, `sqlserver`, `sqlite` |
| query | string | Yes* | Natural language query (required for `execute`) |
| offset | number | No | Row offset for `load_more` (default: 0) |

### Event Message (Go → Wails)

```json
{
  "session_id": "550e8400-e29b-41d4-a716-446655440000",
  "event": "status",
  "payload": {
    "stage": "discovery",
    "message": "Scanning database schema..."
  },
  "timestamp": "2026-05-19T14:30:00Z"
}
```

**Fields**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| session_id | string | Yes | UUID matching the request |
| event | string | Yes | Event type (see below) |
| payload | object | Yes | Event-specific data |
| timestamp | string | Yes | ISO 8601 timestamp |

## Event Types

### `status`

Pipeline stage transition notification.

**Payload**:
```json
{
  "stage": "discovery",
  "message": "Analyzing database schema for relevant tables..."
}
```

**Stages**:
- `input` — Request received and validated
- `discovery` — Table topology analysis in progress
- `generation` — LLM SQL generation in progress
- `audit` — Security audit in progress
- `execution` — Database execution in progress
- `self-correction` — Error recovery in progress
- `complete` — Pipeline finished

### `tables`

Candidate tables have been identified.

**Payload**:
```json
{
  "tables": ["orders", "customers", "products"],
  "match_scores": {
    "orders": 0.95,
    "customers": 0.87,
    "products": 0.72
  }
}
```

### `sql`

SQL has been generated (or regenerated during self-correction).

**Payload**:
```json
{
  "sql": "SELECT p.name, SUM(o.amount) as revenue FROM orders o JOIN products p ON o.product_id = p.id GROUP BY p.name ORDER BY revenue DESC LIMIT 100",
  "modified": true,
  "modification_reason": "Added LIMIT 100 for resource protection"
}
```

### `result`

Query execution succeeded.

**Payload**:
```json
{
  "headers": [
    {"key": "name", "display_name": "Product Name", "data_type": "string"},
    {"key": "revenue", "display_name": "Revenue", "data_type": "number"}
  ],
  "rows": [
    {"name": "Widget Pro", "revenue": 150000},
    {"name": "Gadget X", "revenue": 120000}
  ],
  "execution_time_ms": 145,
  "has_more": false
}
```

### `error`

Pipeline encountered an error.

**Payload**:
```json
{
  "code": 502,
  "message": "Query generation failed",
  "detail": "Ollama model returned empty response",
  "recoverable": true,
  "retry_count": 1
}
```

**Error Codes**:

| Code | Description | Recoverable |
|------|-------------|-------------|
| 400 | Invalid request parameters | No |
| 401 | Database connection failed | Yes |
| 403 | Security audit failed (mutation detected) | No |
| 404 | No tables matched query | No |
| 502 | LLM generation failed | Yes (self-correction) |
| 503 | Database execution error | Yes (self-correction) |
| 504 | Execution timeout | Yes (simpler query) |
| 507 | Resource limit exceeded | No |
| 509 | Max retries exceeded | No |

### `complete`

Pipeline has finished (success or failure).

**Payload**:
```json
{
  "status": "success",
  "total_execution_time_ms": 3245,
  "row_count": 10,
  "cached": false
}
```

**Status Values**:
- `success` — Query executed and results returned
- `error` — Pipeline failed after all retries
- `cancelled` — Pipeline was cancelled by user
- `rejected` — Security audit blocked the query

## Lifecycle Examples

### Successful Query

```ndjson
{"action":"execute","session_id":"s1","connection_string":"...","dialect":"mysql","query":"top products"}

{"session_id":"s1","event":"status","payload":{"stage":"discovery","message":"Scanning schema..."},"timestamp":"..."}
{"session_id":"s1","event":"tables","payload":{"tables":["products","sales"]},"timestamp":"..."}
{"session_id":"s1","event":"status","payload":{"stage":"generation","message":"Generating SQL..."},"timestamp":"..."}
{"session_id":"s1","event":"sql","payload":{"sql":"SELECT ... LIMIT 100","modified":true},"timestamp":"..."}
{"session_id":"s1","event":"status","payload":{"stage":"audit","message":"Security audit passed"},"timestamp":"..."}
{"session_id":"s1","event":"status","payload":{"stage":"execution","message":"Executing query..."},"timestamp":"..."}
{"session_id":"s1","event":"result","payload":{"headers":[...],"rows":[...],"execution_time_ms":120,"has_more":false},"timestamp":"..."}
{"session_id":"s1","event":"complete","payload":{"status":"success","total_execution_time_ms":2150,"row_count":10},"timestamp":"..."}
```

### Failed Query with Self-Correction

```ndjson
{"action":"execute","session_id":"s2","connection_string":"...","dialect":"mysql","query":"sales by region"}

{"session_id":"s2","event":"status","payload":{"stage":"discovery","message":"Scanning schema..."},"timestamp":"..."}
{"session_id":"s2","event":"tables","payload":{"tables":["sales","regions"]},"timestamp":"..."}
{"session_id":"s2","event":"status","payload":{"stage":"generation","message":"Generating SQL..."},"timestamp":"..."}
{"session_id":"s2","event":"sql","payload":{"sql":"SELECT ...","modified":false},"timestamp":"..."}
{"session_id":"s2","event":"status","payload":{"stage":"execution","message":"Executing query..."},"timestamp":"..."}
{"session_id":"s2","event":"error","payload":{"code":503,"message":"Unknown column 'region_name'","detail":"Error 1054","recoverable":true,"retry_count":1},"timestamp":"..."}
{"session_id":"s2","event":"status","payload":{"stage":"self-correction","message":"Attempting to fix SQL..."},"timestamp":"..."}
{"session_id":"s2","event":"sql","payload":{"sql":"SELECT r.name as region_name, SUM(s.amount)...","modified":false},"timestamp":"..."}
{"session_id":"s2","event":"status","payload":{"stage":"execution","message":"Executing corrected query..."},"timestamp":"..."}
{"session_id":"s2","event":"result","payload":{"headers":[...],"rows":[...],"execution_time_ms":95,"has_more":false},"timestamp":"..."}
{"session_id":"s2","event":"complete","payload":{"status":"success","total_execution_time_ms":4520,"row_count":5},"timestamp":"..."}
```

### Cancelled Query

```ndjson
{"action":"cancel","session_id":"s3"}

{"session_id":"s3","event":"status","payload":{"stage":"complete","message":"Query cancelled by user"},"timestamp":"..."}
{"session_id":"s3","event":"complete","payload":{"status":"cancelled","total_execution_time_ms":850},"timestamp":"..."}
```

## Go Subprocess Startup

**Command**:
```bash
./go-text2sql -stdio
```

**Startup Sequence**:
1. Wails spawns Go binary with `-stdio` flag
2. Go process prints ready marker to stdout:
   ```json
   {"event":"system","payload":{"status":"ready","version":"1.0.0"}}
   ```
3. Wails waits for ready marker before sending requests
4. If ready marker not received within 5 seconds, Wails kills and restarts the subprocess

**Shutdown**:
- Wails sends SIGTERM to Go process on app quit
- Go process flushes pending events and exits within 2 seconds
- If Go process does not exit, Wails sends SIGKILL after 3 seconds

## Error Handling

### Parse Errors

If either side receives a line that is not valid JSON:
- Log the error locally
- Do not terminate the connection
- Skip the invalid line and continue

### Missing Fields

If a required field is missing:
- Go side: Emit `error` event with code 400
- Wails side: Reject IPC invoke with error response

### Session Not Found

If a `cancel` request references a non-existent session:
- Go side: Emit `error` event with code 404 and `recoverable: false`
