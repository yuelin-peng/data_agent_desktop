# Research: DataAgent-Desktop Technology Decisions

**Date**: 2026-05-16
**Feature**: DataAgent-Desktop

## Decision: Desktop Framework — Wails v3

**Decision**: Use Wails v3 (Go + React/Vite) for the desktop application framework.

**Rationale**:
- Wails v3 provides native desktop integration (menus, dialogs, keychain access) with a
  modern web frontend stack.
- Single binary output suitable for one-click installer distribution.
- Smaller package size compared to Electron (<80MB constraint).
- Native Go backend enables direct database driver integration without IPC overhead.

**Alternatives considered**:
- **Tauri (Rust)**: Smaller binaries, but requires Rust expertise; team's core competency is Go.
- **Electron (Node.js)**: Mature ecosystem but package size typically >150MB; violates constraint.
- **Fyne (Pure Go)**: No CGO-free cross-compilation issues, but UI quality is below SaaS-grade standard.

**Risks**:
- Wails v3 is pre-release; API stability not guaranteed. Mitigation: Pin to a specific
  commit/tag and abstract Wails-specific code behind `internal/app` bindings.

---

## Decision: Local Database — modernc.org/sqlite

**Decision**: Use modernc.org/sqlite (pure Go SQLite implementation) for local storage.

**Rationale**:
- No CGO required, enabling trivial cross-compilation for Windows/macOS.
- Compatible with database/sql standard interface.
- Sufficient for local config, query history, dashboard state, and audit logs.

**Alternatives considered**:
- **mattn/go-sqlite3**: Requires CGO, complicates cross-compilation.
- **boltdb/bbolt**: Key-value only; relational features needed for dashboards and history.
- **badger**: Overkill for local config; adds complexity.

---

## Decision: External DB Layer — sqlx + native drivers

**Decision**: Use sqlx over database/sql with native Go drivers for each target database.

**Rationale**:
- sqlx provides struct scanning and named queries, reducing boilerplate.
- Native drivers (go-sql-driver/mysql, lib/pq, microsoft/go-mssqldb) offer full dialect
  feature support and are actively maintained.
- Abstracted behind repository interfaces for testability.

**Alternatives considered**:
- **GORM**: Adds heavy abstraction; raw SQL control needed for dynamic LLM-generated queries.
- **ent**: Code-generation heavy; overkill for a desktop app with dynamic schemas.

---

## Decision: Vector Search — Custom lightweight index

**Decision**: Build a custom lightweight vector/index system instead of embedding Chroma or
similar vector databases.

**Rationale**:
- Chroma client + server adds significant binary size and runtime complexity.
- Schema mapping is keyword-to-semantic matching, not high-dimensional embedding search.
- A simple TF-IDF or inverted index with business aliases suffices for the use case.
- Fits within <80MB package constraint.

**Alternatives considered**:
- **Chroma**: Native vector DB but requires running a server or embedding a large dependency.
- **milvus-lite**: Still adds ~50MB+ to binary; excessive for keyword matching.
- **sqlite-vec**: Extension to SQLite; requires custom SQLite build, complicating pure-Go path.

---

## Decision: SQL Safety / AST Parsing — Multi-strategy approach

**Decision**: Use a multi-strategy approach for SQL safety auditing.

**Rationale**:
- No single Go library parses all four target dialects (MySQL, PostgreSQL, SQL Server, SQLite).
- pg_query_go provides robust PostgreSQL AST parsing.
- For MySQL/SQLite/SQL Server, use a combination of:
  1. Regex-based deny-list for dangerous keywords (DROP, TRUNCATE, DELETE, etc.)
  2. Whitelist validation (only SELECT, WITH, CTE patterns allowed)
  3. Statement-type enumeration (ensure only read statements)

**Alternatives considered**:
- **sqlparse (Python)**: Not available in Go; would require Python embedding.
- **vitess/sqlparser**: MySQL-only; insufficient for PostgreSQL/SQL Server.
- **pingcap/parser**: MySQL-only; unmaintained.

---

## Decision: PII Detection — Local pattern library

**Decision**: Implement a local PII detection engine using regex and heuristic patterns.

**Rationale**:
- Cloud-based PII detection would violate Data Sovereignty (raw data cannot leave local
  network).
- Pattern matching for common PII types (email, phone, SSN, credit card) is well understood.
- Can be augmented with column name heuristics (e.g., column named `email` is likely PII).

**Alternatives considered**:
- **Microsoft Presidio**: Python-based; requires Python runtime.
- **Cloud DLP APIs**: Violates data sovereignty principles.

---

## Decision: State Management — Zustand

**Decision**: Use Zustand for React state management.

**Rationale**:
- Lightweight (~1KB) compared to Redux.
- Perfect for desktop apps where global state is manageable.
- Simple API reduces cognitive overhead for a small frontend team.

**Alternatives considered**:
- **Redux Toolkit**: More boilerplate than needed for desktop scope.
- **React Context**: Insufficient for complex cross-component state (dashboard layouts).

---

## Decision: UI Components — Shadcn UI + Tailwind CSS

**Decision**: Use Shadcn UI component primitives with Tailwind CSS for styling.

**Rationale**:
- Shadcn provides accessible, customizable primitives without a heavy runtime component library.
- Tailwind enables rapid styling with consistent design tokens.
- Copy-paste component model fits well with a desktop app (no need to worry about bundle
  splitting for web delivery).

**Alternatives considered**:
- **Material UI**: Heavy dependency, opinionated styling hard to customize.
- **Radix UI (raw)**: Shadcn is built on Radix; using Shadcn saves setup time.

---

## Decision: Charts — Apache ECharts

**Decision**: Use Apache ECharts via echarts-for-react for visualizations.

**Rationale**:
- Industry standard for interactive web charts.
- Supports all required chart types (line, bar, pie, KPI, area).
- Rich interactivity (zoom, hover, legend toggle) out of the box.
- Export to PNG/SVG supported natively.

**Alternatives considered**:
- **D3.js**: Too low-level; requires significant custom code for standard charts.
- **Chart.js**: Simpler but less powerful for advanced interactions.
- **Recharts**: React-native but less feature-rich than ECharts.

---

## Decision: Layout Engine — react-grid-layout

**Decision**: Use react-grid-layout for the dashboard drag-and-drop canvas.

**Rationale**:
- Mature, widely-used React grid system with drag-and-drop and resize support.
- Snap-to-grid behavior matches requirement.
- Serializable layout state enables easy persistence to SQLite.

**Alternatives considered**:
- **react-grid-system**: Read-only grid; no drag-and-drop.
- **Custom implementation**: Excessive effort for standard grid behavior.

---

## Decision: Credential Storage — go-keyring

**Decision**: Use go-keyring for OS-level credential vault integration.

**Rationale**:
- Cross-platform support for macOS Keychain, Windows Credential Manager, Linux Secret Service.
- Simple API for storing/retrieving connection credentials.
- Aligns with FR-002 (encrypted credential storage).

**Alternatives considered**:
- **Encrypted file on disk**: Less secure than OS vault; key management problematic.
- **HashiCorp Vault**: Overkill for single-user desktop app.

---

## Decision: Testing Strategy — testcontainers-go + Mock modes

**Decision**: Use testcontainers-go for DB integration tests, plus Mock LLM and Mock DB drivers
for unit/UI testing.

**Rationale**:
- testcontainers-go spins up real MySQL/PostgreSQL/SQL Server containers for dialect testing.
- Mock LLM enables fast, deterministic testing of the AI pipeline without cloud costs.
- Mock DB driver allows testing UI rendering with large datasets without real DB connections.

**Alternatives considered**:
- **Docker Compose in CI**: More complex setup than testcontainers-go.
- **In-memory SQLite for all tests**: Cannot validate dialect-specific SQL generation.

---

## Decision: MCP Protocol — Custom adapter

**Decision**: Implement a Model Context Protocol (MCP) adapter for LLM communication.

**Rationale**:
- MCP is an emerging standard for AI tool integration; adopting it future-proofs against
  vendor lock-in.
- The protocol is relatively simple (JSON-RPC based context exchange).
- A custom adapter can enforce the Data Sovereignty principle by filtering outbound context.

**Alternatives considered**:
- **Direct OpenAI/Anthropic SDK**: Tight coupling to a single vendor; harder to switch.
- **LangChain/LangGo**: Heavy abstraction; unnecessary for a single-purpose NL→SQL pipeline.
