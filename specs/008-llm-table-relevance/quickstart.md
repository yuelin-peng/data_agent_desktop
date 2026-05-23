# Quickstart: LLM-Powered Table Relevance Filtering

**Feature**: LLM-Powered Table Relevance Filtering  
**Date**: 2026-05-23

---

## Prerequisites

- Ollama running locally with `codellama:7b-instruct` (or configured model)
- A test database with 20+ tables (use `tests/integration/discovery_integration_test.go` setup as reference)

## Validate the Feature

### 1. Backend Tests

Run the unit tests for the relevance assessor:

```bash
go test ./internal/service/text2sql/... -run TestRelevanceAssessor -v
```

Expected: All 8 tests pass (cache hit, bypass, disabled, fallback, hallucination filter, unparseable response, duration tracking, filtered-out tables).

Run the integration tests:

```bash
go test ./tests/integration/... -run TestRelevanceFiltering -v
```

Expected: All 3 tests pass (end-to-end, fallback on failure, bypass small schema).

### 2. Manual Validation

1. Start the application and connect to a database with 20+ tables.
2. Open the connection settings and confirm:
   - "LLM Relevance Filtering" toggle is present and enabled by default
   - "Relevance Timeout" can be configured (1-60 seconds)
3. Ask: *"Show me all orders from last month"*
4. **Expected**: The generated SQL references only `orders`, `customers`, and related tables — not `inventory`, `audit_logs`, etc.
5. Check the query response UI: selected tables should be visible as tags below the SQL.
6. Simulate LLM failure (stop Ollama or set timeout to 1 ms in settings).
7. Ask the same question again.
8. **Expected**: SQL still generates without errors, but may include more tables.
9. Check application logs: `relevance_assessment` entries should show selected/filtered tables and duration.

### 3. Benchmark

Run the benchmark suite to verify success criteria:

```bash
go test -bench=BenchmarkRelevanceAccuracy ./internal/service/text2sql/
```

Expected: ≥25% reduction in irrelevant table references vs. keyword-only baseline.

---

## Configuration

Relevance filtering settings are exposed in the connection settings UI:

| Setting | Default | Range | Description |
|---------|---------|-------|-------------|
| Enable LLM Relevance Filtering | `true` | `true`/`false` | Master toggle for the feature |
| Relevance Timeout (seconds) | `10` | 1-60 | Max time for LLM assessment per query |

---

## Troubleshooting

| Symptom | Cause | Solution |
|---------|-------|----------|
| All tables included in every query | Schema has < 5 tables or bypass triggered | Expected behavior for small schemas |
| SQL generation takes longer | LLM relevance assessment adds latency | Check timeout setting; cache warms up after first query |
| Irrelevant tables still included | LLM may err on side of inclusion | Expected for ambiguous queries; check logs for assessment details |
| No tables selected | LLM returned empty or invalid | System falls back to all tables; check logs for errors |

---

## API / Data Model

The feature adds the following to the text2sql config:

```yaml
discovery:
  relevance:
    enabled: true
    timeout_seconds: 10
    max_tables_per_call: 50
    bypass_threshold: 5
    use_keyword_prefilter: true
```

See `internal/service/text2sql/config.go` for the Go struct definition.
