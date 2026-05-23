# Data Model: LLM-Powered Table Relevance Filtering

**Feature**: LLM-Powered Table Relevance Filtering  
**Date**: 2026-05-23

---

## Entities

### RelevanceAssessor

Orchestrates LLM-powered table relevance assessment:

```go
type RelevanceAssessor struct {
    llm      LLMGeneratorInterface  // existing LLM generator
    cache    *RelevanceCache        // exact-match cache
    config   *RelevanceConfig       // assessment configuration
    logger   *AuditLogger           // observability logging
}
```

**Responsibilities**:
- Build relevance assessment prompt from user question and table schemas
- Call LLM and parse structured response
- Validate returned table names against discovered schema
- Manage cache lookups and storage
- Log assessment results and errors

---

### RelevanceCache

In-memory exact-match cache for relevance assessment results:

```go
type RelevanceCache struct {
    entries map[string]*CacheEntry
    mu      sync.RWMutex
}

type CacheEntry struct {
    Tables    []string
    CreatedAt time.Time
}
```

**Key format**: `"{schemaHash}:{question}"` where `schemaHash` is the topology graph hash and `question` is the normalized user query string.

**Invalidation**: Cleared entirely when `schemaHash` changes (topology rebuilt).

---

### RelevanceConfig

Configuration for relevance assessment behavior:

```go
type RelevanceConfig struct {
    Enabled           bool    `yaml:"enabled"`             // default: true
    TimeoutSeconds    int     `yaml:"timeout_seconds"`     // default: 10
    MaxTablesPerCall  int     `yaml:"max_tables_per_call"` // default: 50
    BypassThreshold   int     `yaml:"bypass_threshold"`    // default: 5 (tables < this skip assessment)
    UseKeywordPreFilter bool  `yaml:"use_keyword_prefilter"` // default: true
}
```

---

### RelevanceResult

The outcome of a relevance assessment:

```go
type RelevanceResult struct {
    Tables       []string          // selected relevant tables
    FilteredOut  []string          // tables that were filtered out
    FromCache    bool              // true if result came from cache
    DurationMs   int64             // assessment duration in milliseconds
    Error        string            // empty if successful
}
```

---

### RelevancePrompt (Internal)

Builder for the LLM relevance assessment prompt:

```go
type RelevancePrompt struct {
    Question   string
    Tables     []TableSchemaSummary
}

type TableSchemaSummary struct {
    Name    string
    Columns []ColumnSummary
}

type ColumnSummary struct {
    Name     string
    DataType string
}
```

**Note**: `TableSchemaSummary` is a lightweight DTO used only for prompt construction. It is distinct from `topology.TableNode` to avoid coupling prompt formatting to the topology package.

---

## Relationships

```
DiscoveryEngine
  ├── graph: *topology.Graph
  ├── cfg: *Config
  │     └── Discovery: DiscoveryConfig
  │           └── Relevance: RelevanceConfig
  └── relevanceAssessor: *RelevanceAssessor
        ├── llm: LLMGeneratorInterface
        ├── cache: *RelevanceCache
        └── logger: *AuditLogger

Pipeline
  ├── discovery: *DiscoveryEngine
  └── streamManager: *StreamManager
        └── EmitTables(sessionID, tables, scores)
```

---

## Validation Rules

1. **RelevanceConfig.TimeoutSeconds**: Must be between 1 and 60
2. **RelevanceConfig.MaxTablesPerCall**: Must be between 1 and 100
3. **RelevanceConfig.BypassThreshold**: Must be between 1 and 20
4. **RelevanceResult.Tables**: All table names MUST exist in the topology graph
5. **RelevancePrompt.Tables**: Maximum length is `MaxTablesPerCall`; if exceeded, truncate to top candidates

---

## State Transitions

### Relevance Assessment State Machine

```
[Idle] --Discover() called--> [Assessing]
                                    |
                                    |--Cache hit--> [Completed] (from cache)
                                    |
                                    |--Cache miss--> [Calling LLM]
                                                        |
                                                        |--Success--> [Parsing]
                                                                        |
                                                                        |--Valid tables--> [Completed]
                                                                        |
                                                                        |--Empty/Invalid--> [Fallback]
                                                                                              |
                                                                                              +--> [Completed] (all tables)
                                                        |
                                                        |--Timeout/Error--> [Fallback]
                                                                              |
                                                                              +--> [Completed] (all tables)
```

States:
- **Idle**: No assessment in progress
- **Assessing**: Checking cache or preparing LLM call
- **Calling LLM**: Waiting for LLM response
- **Parsing**: Extracting and validating table names from LLM response
- **Fallback**: LLM failed or returned invalid data; using all discovered tables
- **Completed**: Assessment finished with final table list

---

## Storage

Relevance cache is stored **in-memory only**. It is not persisted to disk.

**Rationale**:
- Cache entries are small (a list of table names per question)
- Exact-match caching has low hit rate across sessions
- Rebuilding cache on restart is acceptable
- Avoids SQLite migration complexity

**Cache invalidation**:
- Manual: `RelevanceCache.Clear()` called on topology rebuild
- Automatic: Cache key includes schema hash; topology changes naturally miss old entries
