# Research: LLM-Powered Table Relevance Filtering

**Feature**: LLM-Powered Table Relevance Filtering  
**Date**: 2026-05-23

---

## Decisions

### Prompt Design: Structured JSON Response

**Decision**: Use a structured JSON response format from the LLM rather than free-text parsing.

**Rationale**:
- Free-text parsing is fragile and prone to hallucination extraction errors
- JSON provides explicit schema validation and predictable parsing
- The local Ollama model (codellama:7b-instruct) supports structured JSON output when instructed
- Easier to test with MockLLM using fixed JSON responses

**Prompt structure**:
```
You are a database expert. Given a user's question and a list of database tables with their columns,
identify which tables are needed to answer the question.

User question: "{question}"

Available tables:
- table_name (col1: type, col2: type, ...)
- ...

Respond ONLY with a JSON object in this exact format:
{
  "relevant_tables": ["table1", "table2"],
  "reasoning": "brief explanation"
}

If no tables are relevant, return: {"relevant_tables": [], "reasoning": "..."}
```

**Alternatives considered**:
- Free-text with regex extraction: Rejected due to fragility
- Yes/no per table: Rejected — too verbose for 100 tables and wastes context window
- Ranked list with scores: Rejected — adds complexity; binary relevance is sufficient for v1

---

### Parsing Strategy: Strict Validation with Fallback

**Decision**: Parse JSON response strictly; if parsing fails or table names are invalid, fall back to all tables.

**Rationale**:
- Strict validation prevents hallucinated table names from corrupting the SQL generation context
- Fallback aligns with FR-004 (graceful degradation)
- Simple to implement with `encoding/json` and set intersection

**Validation steps**:
1. Parse JSON using `encoding/json`
2. Extract `relevant_tables` array
3. Filter against actual discovered table names
4. If resulting set is empty, fallback to all tables

---

### Caching Strategy: Exact-Match In-Memory

**Decision**: Cache exact question strings → relevant table sets in memory. Invalidate on topology change.

**Rationale**:
- Exact match is simple, predictable, and avoids false positive cache hits
- In-memory cache avoids SQLite schema migrations
- Invalidation on topology change ensures freshness when schema evolves
- Cache key includes connection identifier to prevent cross-connection contamination

**Cache structure**:
```go
type RelevanceCache struct {
    entries map[string]*CacheEntry  // key: "connID:question"
    mu      sync.RWMutex
}

type CacheEntry struct {
    Tables    []string
    CreatedAt time.Time
}
```

**TTL**: No TTL for v1; cache lives for application session. Topology rebuild clears cache.

---

### Integration Point: Augment (Not Replace) Keyword Discovery

**Decision**: LLM relevance assessment runs as a second pass after keyword discovery, not as a replacement.

**Rationale**:
- Keyword discovery is fast and reliable; LLM assessment is slower and may fail
- Running keyword discovery first produces a candidate set (e.g., top 20 tables), which reduces the LLM context window
- If LLM assessment fails, we already have keyword results to fall back to
- This two-pass approach improves accuracy while preserving reliability

**Flow**:
1. Keyword discovery produces candidate tables (up to `MaxCandidateTables`)
2. LLM relevance assessment filters candidates to final relevant set
3. If LLM fails, return keyword candidates (already sorted by relevance)

---

### Batch Size: 50 Tables per LLM Call

**Decision**: Limit LLM relevance assessment to 50 tables per call. For larger candidate sets, use the top 50 keyword matches.

**Rationale**:
- 50 tables with schema summaries fit comfortably within a 2048-token context window
- The LLM model (codellama:7b-instruct) has limited context; keeping prompts concise improves response quality
- Keyword discovery already ranks tables; top 50 are the most likely candidates
- This aligns with FR-007 (handle up to 100 tables) by using keyword pre-filtering

---

## Unknowns Resolved

| Unknown | Resolution |
|---------|------------|
| Prompt format | Structured JSON with explicit schema |
| Parsing approach | Strict JSON validation with fallback to all tables |
| Cache strategy | Exact-match in-memory, invalidated on topology change |
| Integration with existing discovery | Two-pass: keyword candidates → LLM filtering |
| Batch size for LLM call | 50 tables maximum per assessment |
| LLM interface reuse | Extend `LLMGeneratorInterface` with `GenerateFromPrompt` (already exists) |

---

## Assumptions Validated

1. **Local LLM only**: The project uses Ollama exclusively. No cloud LLM fallback is needed.
2. **Schema sharing is acceptable**: The constitution allows de-identified schema transmission to local LLM.
3. **MockLLM supports structured responses**: The existing `MockLLM` can be extended to return JSON responses for testing.
