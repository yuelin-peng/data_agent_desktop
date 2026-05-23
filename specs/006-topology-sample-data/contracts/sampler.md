# Contract: Sampler Interface

**Feature**: Topology Sample Data Enhancement  
**Date**: 2026-05-23

---

## Interface: Sampler

```go
type Sampler interface {
    // SampleTable retrieves sample data from a single table
    // Returns TableSample or error if sampling fails
    SampleTable(ctx context.Context, db *sql.DB, tableName string, columns []ColumnInfo) (*TableSample, error)
    
    // DetectEnumColumns identifies enum-like columns from column metadata
    // Returns list of column names classified as enums
    DetectEnumColumns(ctx context.Context, db *sql.DB, tableName string, columns []ColumnInfo) ([]string, error)
    
    // CollectEnumValues retrieves distinct values for enum columns
    // Returns EnumValueSet for each enum column
    CollectEnumValues(ctx context.Context, db *sql.DB, tableName string, enumColumns []string) ([]EnumValueSet, error)
    
    // FilterPIIColumns excludes or masks columns based on PII filter level
    // Returns filtered column list and any masked values
    FilterPIIColumns(columns []ColumnInfo, filterLevel string) ([]ColumnInfo, map[string]string)
}
```

## Input/Output Specifications

### SampleTable Input
- `db`: Active database connection (must have SELECT privileges)
- `tableName`: Name of table to sample
- `columns`: Column metadata from topology graph
- Configurable limits from `SamplingConfig`

### SampleTable Output
- `TableSample`: Contains sampled rows and enum values
- Error: Returns error for access denied, timeout, or network issues
- **Contract**: Never returns error for empty tables (returns TableSample with zero rows)

### DetectEnumColumns Input
- `db`: Active database connection
- `tableName`: Name of table to analyze
- `columns`: All columns from table schema

### DetectEnumColumns Output
- List of column names classified as enums
- **Contract**: Returns empty slice if no enum columns detected

### CollectEnumValues Input
- `db`: Active database connection
- `tableName`: Name of table
- `enumColumns`: Columns identified as enums

### CollectEnumValues Output
- `EnumValueSet` slice with distinct values
- **Contract**: Values sorted alphabetically for consistency
- **Contract**: Maximum 50 values per column (configurable)

### FilterPIIColumns Input
- `columns`: All columns from table
- `filterLevel`: "strict", "moderate", or "off"

### FilterPIIColumns Output
- Filtered column list (excluded columns removed in strict mode)
- Masking map: column name → masked value pattern (e.g., "***@***.com")
- **Contract**: Returns all columns unchanged when filterLevel is "off"

## Error Codes

| Code | Condition | Handling |
|------|-----------|----------|
| `SAMPLER_TIMEOUT` | Table sampling exceeded timeout | Skip table, use schema only |
| `SAMPLER_ACCESS_DENIED` | SELECT privilege missing | Skip table, use schema only |
| `SAMPLER_NETWORK_ERROR` | Connection lost during sampling | Retry once, then skip |
| `SAMPLER_INVALID_CONFIG` | SamplingConfig validation failed | Return error, fail topology build |

## Performance Contracts

- `SampleTable`: ≤ 30 seconds per table (configurable)
- `DetectEnumColumns`: ≤ 5 seconds per table (uses LIMIT 51)
- `CollectEnumValues`: ≤ 10 seconds per table (uses LIMIT 50)
- Memory: ≤ 10 MB for 50 tables worth of sample data
