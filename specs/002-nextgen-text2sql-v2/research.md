# Research: NextGen Text2SQL Desktop v2.0.0

## Architecture Decision: Electron over Wails3

**Decision**: Migrate from Wails3 (Go + React) to Electron (Node.js + React) for v2.0.0.

**Rationale**:
1. **Native OS Integration**: Electron provides direct access to `safeStorage` (Windows DPAPI / macOS Keychain) for credential encryption, which is superior to the file-based AES keyring used in v1.0.
2. **MCP Ecosystem**: The official `@modelcontextprotocol/sdk` is TypeScript-first and designed for Node.js environments. Managing MCP server subprocess lifecycles (stdio/SSE) is significantly more mature in Node.js than in Go.
3. **UI Ecosystem**: Advanced requirements like virtualized data grids, complex drag-and-drop (react-grid-layout), and DOM-to-image capture (html-to-image) have first-class support in the npm ecosystem.
4. **Cold Start**: Electron's V8 snapshotting and code caching can achieve <1.5s Time-to-Interactive, comparable to Wails3.

**Alternatives considered**:
- **Tauri**: Rust-based, smaller binary size, but lacks mature MCP SDK support and the React ecosystem breadth for complex grids/charts.
- **Wails3 (status quo)**: Could not meet the safeStorage, MCP SDK, and advanced UI requirements without significant custom native module development.
- **Flutter Desktop**: Excellent performance but would require rewriting the entire UI layer in Dart, losing the React component ecosystem.

## UI Framework Decision

**Decision**: React 18 + Tailwind CSS + Lucide React

**Rationale**:
- Tailwind's utility-first approach enables rapid implementation of the 8px grid system and bright color palette without custom CSS bloat.
- Lucide provides lightweight linear icons that align with the minimalist design mandate.
- React 18's concurrent features (useTransition, useDeferredValue) help maintain 60fps during dashboard drag/resize.

## Data Grid Decision

**Decision**: TanStack Virtual (formerly react-virtual) for virtualization + custom styling

**Rationale**:
- The spec requires virtualized rendering for >100 row result sets to prevent OOM crashes.
- TanStack Virtual is headless (no imposed styling), allowing full Tailwind integration for the bright theme.
- Client-side sorting, filtering, and pagination are implemented at the data layer (Zustand store) rather than the grid component.

## Charting Decision

**Decision**: Recharts (SVG-based)

**Rationale**:
- SVG charts integrate natively with Tailwind's color tokens via CSS custom properties.
- Recharts is composable and React-native, fitting the component architecture.
- Alternative (ECharts) was rejected because it uses Canvas (harder to style with CSS) and has heavier bundle size.

## Image Export Decision

**Decision**: html-to-image (modern fork of html2canvas)

**Rationale**:
- Supports CSS3 custom properties, CSS variables, and complex Flexbox/Grid layouts required for the Carbon-style wrapper.
- `toPng()` returns a Blob that can be directly passed to `clipboard.writeImage()` or saved via Electron's `dialog.showSaveDialog`.
- Retina supersampling is achieved by setting `pixelRatio: window.devicePixelRatio * 2` in the options.

## Storage Decision

**Decision**: better-sqlite3 (synchronous SQLite for Node.js)

**Rationale**:
- Synchronous API eliminates async complexity in the main process for CRUD operations.
- SQLite handles structured relational data (dashboard layouts, widget metadata, chat history) more efficiently than JSON file storage.
- Migration path from v1.0's FileDB: read old JSON collections, write to SQLite tables on first launch.

## MCP Transport Decision

**Decision**: @modelcontextprotocol/sdk with StdioClientTransport and SSEClientTransport

**Rationale**:
- Official SDK ensures protocol compatibility.
- Stdio transport for local MCP servers (e.g., database schema introspection).
- SSE transport for remote MCP servers (e.g., cloud-hosted knowledge bases).
- Main process manages transport lifecycle and reconnection with exponential backoff (max 3 retries).

## Security Decision

**Decision**: Electron safeStorage + SQL Auditor (ported from Go)

**Rationale**:
- `safeStorage.encryptString()` / `decryptString()` uses OS-native keychains (DPAPI on Windows, Keychain on macOS).
- The SQL Auditor (regex deny-list + whitelist) is ported from the v1.0 Go implementation to TypeScript in the main process.
- All SQL execution happens in the main process; the renderer never sees raw database credentials.

## Performance Targets

| Metric | Target | Verification Method |
|--------|--------|---------------------|
| Cold start (Time-to-Interactive) | <1.5s | Electron `ready-to-show` + React hydration complete |
| Dashboard drag/resize fps | 60fps | React DevTools Profiler, frame duration <16ms |
| Image export (5-widget dashboard) | <2s | `performance.now()` around html-to-image call |
| Data grid scroll (10k rows) | 60fps | TanStack Virtual + React.memo on row components |
| Query-to-result (Chat) | <30s | User timing from submit to DataGrid render |
| MCP reconnect (after failure) | <5s | Exponential backoff: 1s, 2s, 4s (capped at 3 retries) |
