# Research: Text2SQL Chat Skill Module

**Date**: 2026-05-19  
**Feature**: Text2SQL Chat Skill Module  
**Reference**: `/Users/pengyuelin/llm/text2sql-skill`

## Architecture Decision: Go Subprocess with stdio Communication

**Decision**: Implement the Text2SQL pipeline as a dedicated Go subprocess spawned by the Wails main process, communicating via newline-delimited JSON (NDJSON) over stdio.

**Rationale**:
- User explicitly requires a "local Go process" and langchaingo for LLM integration
- The reference implementation (`text2sql-skill`) is Go-based with mature security/audit patterns
- Go provides superior performance for database operations and concurrent pipeline management
- stdio communication is simpler than HTTP/gRPC for local inter-process communication
- No network ports required — fully offline and air-gapped compatible
- Go binary can be bundled as a static executable within the Wails app

**Alternatives Considered**:
- **Pure TypeScript in Wails main**: Rejected — cannot use langchaingo; would require rewriting all reference security/audit patterns from scratch
- **HTTP localhost server (Go)**: Rejected — requires port management, firewall considerations, and adds unnecessary network surface area
- **gRPC over Unix domain socket**: Rejected — adds protobuf dependency complexity; stdio NDJSON is sufficient for the event volume
- **Shared file-based communication**: Rejected — high latency, file locking issues, not suitable for real-time streaming

## LLM Integration: langchaingo with Ollama

**Decision**: Use `github.com/tmc/langchaingo` with the Ollama adapter for local LLM-based SQL generation.

**Rationale**:
- langchaingo is the most mature Go library for LLM interactions
- Native Ollama adapter supports local model execution without API keys
- Streaming support via callbacks enables real-time `sql` event emission
- Supports structured prompt templates and chain-of-thought patterns
- Active maintenance and Go-native implementation

**Prompt Strategy**:
- System prompt: "You are a SQL expert. Generate only SELECT queries. Do not use DELETE, DROP, UPDATE, INSERT, ALTER, or TRUNCATE."
- Context injection: Wrap candidate table schemas in `<schema>` XML tags
- Few-shot examples: Include 2-3 examples per dialect (MySQL, PostgreSQL, SQL Server, SQLite)
- Output format: Request raw SQL only, no markdown code blocks

**Model Recommendation**:
- Default: `codellama:7b-code` or `qwen2.5-coder:7b` (good SQL generation, fits in 8GB RAM)
- Fallback: `llama3.1:8b` (general purpose, widely available)

## Table Discovery: Vectorless Heuristic Routing

**Decision**: Implement in-memory table topology graph with trigram + prefix fuzzy matching.

**Rationale**:
- Constitution explicitly prohibits external vector databases (Principle I)
- Desktop apps must work offline with no network dependencies
- Trigram matching provides good accuracy with minimal memory overhead
- Prefix matching catches table names that start with query terms
- FK adjacency expansion (1-hop BFS) ensures JOIN-capable schema coverage

**Algorithm**:
1. **Preloading Phase**: On DB connection, scan metadata tables:
   - `information_schema.tables` / `information_schema.columns` (MySQL, PostgreSQL, SQL Server)
   - `sqlite_master` / `PRAGMA table_info()` (SQLite)
   - Build `map[string]TableNode` with columns, comments, FK relationships
2. **Runtime Phase**:
   - Tokenize NL query into terms (split on whitespace/punctuation)
   - For each term, compute trigram overlap with table names, column names, comments
   - Score = trigram_similarity * 0.6 + prefix_bonus * 0.4
   - Select top-N tables above threshold (default: 0.3)
   - Expand via FK adjacency: include directly related tables (parents, children, lookups)
   - Return candidate set with DDL snippets

**Accuracy Target**: 90% for multi-table JOINs (SC-006)

## Security: Reference Implementation Adaptation

**Decision**: Adapt the five-layer guard system, permission controller, and execution controller from `text2sql-skill` with modifications for LLM-generated SQL.

**Components Adapted**:
- **GuardSystem**: L1 (semantic safety), L2 (operation permission), L3 (keyword filter), L4 (resource control), L5 (execution safety)
- **PermissionController**: Entropy-based input validation, forbidden keyword detection, operation mode enforcement
- **ExecutionController**: Timeout contexts, isolation levels, resource limit checks
- **AuditLogger**: File-based structured logging with rotation

**Modifications**:
- Replace template-based execution with LLM-generated SQL validation
- Add explicit LIMIT injection after generation (before execution)
- Add self-correction loop for execution errors
- Add stream event emission at each guard stage

## Communication Protocol: NDJSON over stdio

**Decision**: Use newline-delimited JSON (NDJSON) for bidirectional stdio communication.

**Protocol Specification**:
- **Request Format** (Wails → Go):
  ```json
  {"action":"execute","session_id":"uuid","connection_string":"dsn","dialect":"mysql","query":"show sales by region"}
  ```
- **Event Format** (Go → Wails):
  ```json
  {"session_id":"uuid","event":"status","payload":{"stage":"discovery","message":"Analyzing database schema..."}}
  ```
- **Event Types**: `status`, `tables`, `sql`, `result`, `error`, `complete`
- **Delimiter**: `\n` (newline) between JSON objects
- **Encoding**: UTF-8

**Rationale**:
- Simple to implement on both sides
- No framing complexity (each line is self-contained)
- Easy to debug (human-readable)
- Supports streaming naturally (read line-by-line)
- Low overhead compared to protobuf or gRPC

## Database Driver Support

**Decision**: Support all 4 database types via Go `database/sql` drivers:
- MySQL: `github.com/go-sql-driver/mysql`
- PostgreSQL: `github.com/lib/pq`
- SQL Server: `github.com/microsoft/go-mssqldb`
- SQLite: `modernc.org/sqlite` (CGO-free)

**Rationale**:
- Aligns with existing project database driver requirements
- `database/sql` provides unified interface for metadata scanning
- Each driver has native `information_schema` or equivalent support
- SQLite via `modernc.org/sqlite` avoids CGO dependency issues

## Error Handling Strategy

**Decision**: Implement structured error hierarchy in Go subprocess with user-friendly translation in Wails.

**Error Categories**:
1. **LLM Errors**: Model offline, timeout, malformed response
2. **Security Errors**: Mutation keywords detected, audit failure
3. **Database Errors**: Connection failure, permission denied, syntax error
4. **Resource Errors**: Query too large, timeout, memory limit
5. **System Errors**: Subprocess crash, parse failure, internal error

**Error Event Format**:
```json
{"session_id":"uuid","event":"error","payload":{"code":502,"message":"Query generation failed","detail":"Ollama model is not responding"}}
```

**Self-Correction Trigger**: Database syntax errors and column-not-found errors feed back to LLM with correction prompt.

## Performance Targets

| Metric | Target | Measurement |
|--------|--------|-------------|
| Table discovery (100 tables) | < 1s | Time from query submit to candidate tables locked |
| LLM SQL generation | < 5s | Time from discovery to SQL generated |
| Security audit | < 100ms | Static analysis time |
| Query execution | < 3s | Time from audit to results returned |
| End-to-end (simple query) | < 10s | Total pipeline time |
| Stream event latency | < 500ms | Time from stage transition to event received in UI |
| Concurrent pipelines | 3 | Maximum simultaneous queries without degradation |

## Assumptions & Risks

**Assumptions**:
- Ollama is installed and accessible at `http://localhost:11434`
- Target databases have standard metadata schemas (information_schema, sqlite_master)
- Foreign key constraints are defined in database metadata
- Go subprocess binary can be built statically for target platforms

**Risks**:
- LLM hallucination: Mitigated by self-correction loop and security audit
- Large schemas (>1000 tables): May require lazy loading or pagination
- Go binary size: Static binary with all drivers may be 50-100MB
- Cross-platform builds: Requires CGO-free SQLite driver; MySQL/PostgreSQL/SQLServer drivers are pure Go
