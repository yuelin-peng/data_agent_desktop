# Data Model: Topology Sample Data Enhancement

**Feature**: Topology Sample Data Enhancement  
**Date**: 2026-05-23

---

## Entities

### TableNode (Extended)

The existing `TableNode` in the topology graph gains sample-related fields:

```go
type TableNode struct {
    Name        string
    Columns     []ColumnNode
    ForeignKeys []ForeignKeyNode
    
    // NEW: Sample data fields
    SampleData  *TableSample   // nullable: nil if sampling disabled/failed
    HasSampling bool           // true if sampling was attempted
}
```

### TableSample

Represents sampled data from a single table:

```go
type TableSample struct {
    TableName     string
    SampledAt     time.Time      // when sampling occurred
    RowCount      int            // actual rows sampled (≤ 100)
    Rows          []SampleRow    // representative rows
    EnumColumns   []EnumValueSet // enum-like columns with distinct values
}
```

### SampleRow

A single sampled row with column names and string values:

```go
type SampleRow struct {
    Values map[string]string  // column name → string representation
}
```

**Note**: All values stored as strings for uniform handling across data types. The LLM prompt formatter handles type-specific formatting (dates, numbers, booleans).

### EnumValueSet

Distinct values from an enumeration-like column:

```go
type EnumValueSet struct {
    ColumnName string
    Values     []string  // distinct values (≤ 50)
    Count      int       // actual distinct count
}
```

### SamplingConfig

Per-connection configuration for sampling behavior:

```go
type SamplingConfig struct {
    Enabled           bool   // default: true
    MaxRowsPerTable   int    // default: 100
    MaxEnumValues     int    // default: 50
    PIIFilterLevel    string // "strict" | "moderate" | "off", default: "moderate"
    TimeoutSeconds    int    // default: 30
    RefreshInterval   int    // hours, default: 24
}
```

### PIIPattern (Internal)

Regex patterns for PII detection:

```go
type PIIPattern struct {
    Name        string   // "email", "phone", "ssn", "credit_card"
    ColumnNames []string // wildcard patterns for column names
    ContentRegex *regexp.Regexp // regex for content validation (optional)
}
```

---

## Relationships

```
TopologyGraph
  └── Tables: TableNode[]
        └── SampleData: TableSample (optional)
              ├── Rows: SampleRow[]
              └── EnumColumns: EnumValueSet[]
  
ConnectionProfile
  └── SamplingConfig: SamplingConfig
```

---

## Validation Rules

1. **MaxRowsPerTable**: Must be between 1 and 1000
2. **MaxEnumValues**: Must be between 1 and 200
3. **TimeoutSeconds**: Must be between 1 and 300
4. **PIIFilterLevel**: Must be one of "strict", "moderate", "off"
5. **EnumValueSet.Values**: Length must not exceed MaxEnumValues; truncate if necessary
6. **SampleRow.Values**: Keys must match table column names

---

## State Transitions

### Sampling State Machine (per table)

```
[Not Sampled] --BuildTopology--> [Sampling] --Success--> [Sampled]
                                           --Timeout--> [Schema Only]
                                           --Error--> [Schema Only]
                                           --Disabled--> [Not Sampled]
```

States:
- **Not Sampled**: Initial state, sampling not yet attempted
- **Sampling**: Actively querying database for sample data
- **Sampled**: Successfully retrieved sample data
- **Schema Only**: Sampling failed or timed out; only schema metadata available

---

## Storage

Sample data is stored **in-memory** in the topology graph. It is not persisted to disk between application restarts. On restart, topology rebuilding re-samples data according to the connection's SamplingConfig.

**Rationale**: 
- Sample data is relatively small (< 10 MB for 50 tables)
- Stale sample data is worse than no sample data
- Re-sampling on restart ensures freshness
- No need for SQLite migration complexity
