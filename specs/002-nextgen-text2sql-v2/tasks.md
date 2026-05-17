# Tasks: NextGen Text2SQL Desktop v2.0.0

**Input**: Design documents from `/specs/002-nextgen-text2sql-v2/`
**Prerequisites**: plan.md (required), spec.md (required for user stories), research.md, data-model.md, contracts/ipc.md

**Tests**: Optional test tasks included for security-critical and success-criteria verification paths. Tests are OPTIONAL per spec — implement if TDD approach is desired.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Electron project initialization, build tooling, and dependency installation

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [x] T001 Create Electron project directory structure: `src/main/`, `src/preload/`, `src/renderer/`, `src/shared/`, `src/assets/`
- [x] T002 Initialize `package.json` with Electron 30+, React 18, TypeScript 5.x, Tailwind CSS, Vite, better-sqlite3, @modelcontextprotocol/sdk, react-grid-layout, Recharts, html-to-image, lucide-react, zustand, tanstack/react-virtual
- [x] T003 [P] Configure `electron.vite.config.ts` with three build targets: main (`src/main/index.ts`), preload (`src/preload/index.ts`), renderer (`src/renderer/main.tsx`)
- [x] T004 [P] Configure `tsconfig.json` with strict mode, path aliases (`@main/*`, `@renderer/*`, `@shared/*`), and DOM lib for renderer
- [x] T005 [P] Configure `tailwind.config.js` with custom color tokens (`primary: #2563EB`, `bg-primary: #FFFFFF`, `bg-secondary: #F8FAFC`), 8px grid spacing scale, and content paths for `src/renderer/**/*`
- [x] T006 Create `index.html` entry point in project root for renderer Vite build with `<div id="root">`
- [x] T007 Install and configure ESLint with TypeScript parser, React hooks rules, and Prettier integration in `.eslintrc.cjs` and `.prettierrc`

**Checkpoint**: `npm install` completes without errors; `npm run dev` launches Electron window

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure that MUST be complete before ANY user story can be implemented

**⚠️ CRITICAL**: All Phase 2 tasks must be done before user stories begin

### Shared Types & IPC

- [x] T008 Create `src/shared/types.ts` with ALL IPC type definitions: `LlmProviderConfig`, `LlmGenerateRequest`, `LlmStreamChunk`, `McpServerConfig`, `McpServerState`, `McpTool`, `McpResource`, `ChatMessage`, `SqlCard`, `QueryResult`, `ChatRequest`, `ChatResponse`, `Dashboard`, `GridLayoutItem`, `Widget`, `ChartConfig`, `DbConnection`, `ConnectionTestResult`, `SchemaInfo`, `ShareImageRequest`, `ShareImageResult`, `AppState`, `AuditLogEntry`
- [x] T009 Create `src/main/ipc/channels.ts` defining all IPC channel names as typed constants: `DA_LLM`, `DA_MCP`, `DA_CHAT`, `DA_DASHBOARD`, `DA_DB`, `DA_SHARE`, `DA_APP`
- [x] T010 Create `src/preload/index.ts` exposing typed ContextBridge API: `window.electron` with all channel methods per `contracts/ipc.md`; NEVER expose credentials to renderer

### Database & Persistence

- [x] T011 [P] Create `src/main/db/connection.ts` with better-sqlite3 synchronous database initialization, path resolution to `~/.dataagent/v2/data-agent.db`, and WAL mode enablement
- [x] T012 [P] Create `src/main/db/schema.ts` with SQLite CREATE TABLE statements for ALL 13 entities: `AppConfig`, `LlmProvider`, `McpServer`, `DbConnection`, `SchemaCache`, `FieldAlias`, `BusinessMetric`, `ChatSession`, `ChatMessage`, `SqlCard`, `QueryResult`, `Dashboard`, `Widget`, `AuditLog`
- [x] T013 Create `src/main/db/migrations/v1-to-v2.ts` implementing v1.0 FileDB to SQLite migration: detect `~/.dataagent/`, read JSON collections, insert into SQLite, backup old dir to `~/.dataagent/.backup-v1/`, write `migration_version` to AppConfig
- [x] T014 Create `src/main/db/config.ts` with CRUD operations for `AppConfig` key-value store
- [x] T014a [P] Create `src/main/db/db-connection.ts` with CRUD for `DbConnection` table; `createConnection` encrypts password via `keychain.ts`; `listConnections` strips `password_encrypted` field
- [x] T014b [P] Create `src/main/db/drivers/` with database driver abstractions: `mysql.ts`, `postgres.ts`, `sqlserver.ts`, `sqlite.ts` — each exposing `connect()`, `execute(sql)`, `test()`, `getSchema()`
- [x] T014c Create `src/main/ipc/handlers/db.ts` registering `da:db` handlers: `listConnections`, `createConnection`, `updateConnection`, `deleteConnection`, `testConnection`, `getSchema`, `refreshSchema`

### Security Layer

- [x] T015 [P] Create `src/main/security/auditor.ts` with default-deny SQL Auditor:
  - **Deny-list** (blocked unconditionally): `DROP`, `DELETE`, `TRUNCATE`, `INSERT`, `UPDATE`, `CREATE`, `ALTER`, `GRANT`, `REVOKE`, `EXEC` (and all variants)
  - **Allow-list** (permitted patterns): `SELECT ... FROM ... WHERE ...` (read-only SELECT statements)
  - Return `{ passed: boolean; reason?: string }`
  - Log all blocked queries to `AuditLog` with full SQL text
- [x] T016 [P] Create `src/main/security/keychain.ts` with `encryptCredential()` and `decryptCredential()` using Electron `safeStorage.encryptString()` / `decryptString()`
- [x] T017 Create `src/main/security/audit-log.ts` with `logEvent()` function writing to `AuditLog` table for all `sql_generated`, `safety_passed`, `safety_blocked`, `executed`, `error` events

### Main Process Entry

- [x] T018 Create `src/main/index.ts` with Electron app lifecycle: `app.whenReady()`, `BrowserWindow` creation with `contextIsolation: true`, `preload` script injection, `safeStorage` availability check, trigger v1-to-v2 migration on first launch
- [x] T019 Create `src/renderer/main.tsx` with React 18 `createRoot`, StrictMode, and Tailwind CSS import
- [x] T020 [P] Create base UI primitives in `src/renderer/components/ui/`: `Button.tsx` (with focus ring, aria-label), `Card.tsx`, `Input.tsx`, `Modal.tsx` (with focus trap and ESC close)
- [x] T021 Create `src/renderer/stores/appStore.ts` with Zustand store for app-level state: active workspace, sidebar collapse, theme (always `'light'`)

**Checkpoint**: `npm run dev` launches Electron; main process can read/write SQLite; preload API is accessible from renderer DevTools console

---

## Phase 3: User Story 1 - Bright & Minimalist UI/UX Overhaul (Priority: P1) 🎯 MVP

**Goal**: Deliver a clean, bright, breathable interface with collapsible sidebar, 8px grid, Lucide icons, and full WCAG 2.1 AA accessibility

**Independent Test**: Launch app without DB/LLM config; verify white background (#FFFFFF), ultra-light gray (#F8FAFC) secondary, blue (#2563EB) accent, collapsible sidebar with Lucide icons, keyboard navigation works, ARIA labels present

### Implementation for User Story 1

- [x] T022 [P] [US1] Apply bright theme color tokens to `tailwind.config.js`: map `bg-white` to `#FFFFFF`, `bg-slate-50` to `#F8FAFC`, `text-primary` to `#2563EB`
- [x] T023 [P] [US1] Configure Tailwind spacing scale to 8px grid (4=8px, 8=16px, 12=24px, etc.) in `tailwind.config.js`
- [x] T024 [US1] Create `src/renderer/components/sidebar/Sidebar.tsx` with collapsible state, Lucide linear icons (`MessageSquare`, `LayoutDashboard`, `Settings`, `Server`), navigation to Chat/Dashboard/Settings/MCP workspaces
- [x] T025 [US1] Create `src/renderer/components/TitleBar.tsx` with window controls (macOS traffic lights or custom), app title, and drag region for frameless window
- [x] T026 [US1] Create `src/renderer/App.tsx` with root layout: fixed TitleBar + collapsible Sidebar + main workspace canvas; implement `grid`/`flex` layout with whitespace separation (no heavy borders)
- [x] T027 [P] [US1] Create `src/renderer/pages/SettingsPage.tsx` shell with sections placeholder: LLM Providers, MCP Configuration, Database Connections, Appearance
- [x] T028 [P] [US1] Implement full keyboard navigation in `src/renderer/components/sidebar/Sidebar.tsx`: Tab through nav items, Enter to activate, arrow keys for vertical navigation
- [x] T029 [P] [US1] Add ARIA labels (`aria-label`, `aria-expanded`, `aria-current="page"`) and live regions (`aria-live="polite"`) to `src/renderer/components/sidebar/Sidebar.tsx` and `src/renderer/App.tsx`
- [x] T030 [US1] Implement focus trap in `src/renderer/components/ui/Modal.tsx`: Tab cycles within modal, Shift+Tab reverses, focus returns to trigger on close
- [x] T031 [US1] Add skip link (`<a href="#main-content" className="sr-only focus:not-sr-only">`) to `src/renderer/App.tsx` for screen reader users
- [x] T032 [P] [US1] Implement visible focus indicators on all interactive elements in `src/renderer/components/ui/Button.tsx`, `src/renderer/components/ui/Input.tsx`, and `src/renderer/components/sidebar/Sidebar.tsx`: `focus:outline-none focus:ring-2 focus:ring-primary focus:ring-offset-2`
- [x] T033 [US1] Create `src/renderer/lib/theme.ts` with design token constants (colors, spacing, typography) exported as typed objects; zero hard-coded hex values in component files

**Checkpoint**: App launches with bright theme; sidebar collapses; keyboard navigates all interactive elements; axe-core or manual audit shows zero WCAG AA contrast/navigation violations

---

## Phase 4: User Story 2 - Conversational Chat-to-SQL with MCP Context (Priority: P1) 🎯 MVP

**Goal**: Natural language chat interface that generates SQL with live data previews, supports LLM provider switching, and can pin queries to dashboards

**Independent Test**: Configure one LLM provider and DB connection; type natural language question; receive SQL Card with Copy/Execute/Edit; click Execute to see DataGrid; click Pin to Dashboard to create/select dashboard

### Tests for User Story 2 (Optional)

- [x] T034 [P] [US2] Contract test for `da:chat` IPC methods in `tests/contract/chat.contract.test.ts`
- [x] T035 [P] [US2] Integration test for end-to-end chat flow: send message → receive SQL Card → execute → view DataGrid in `tests/integration/chat.integration.test.ts`

### Implementation for User Story 2

- [x] T036 [P] [US2] Create `src/main/db/llm-provider.ts` with CRUD for `LlmProvider` table; `createProvider` encrypts API key via `keychain.ts`; `listProviders` strips `api_key_encrypted` field
- [x] T037 [P] [US2] Create `src/main/db/chat-session.ts` with CRUD for `ChatSession` and `ChatMessage` tables
- [x] T038 [P] [US2] Create `src/main/db/sql-card.ts` with CRUD for `SqlCard` table; includes `pinToDashboard()` method updating `pinned_to_dashboard_id`
- [x] T039 [P] [US2] Create `src/main/db/query-result.ts` with CRUD for `QueryResult` table; truncate rows to 100 on cache write
- [x] T040 [US2] Implement `src/main/llm/providers.ts` with `LlmProviderManager`: register providers, switch active provider without restart, get provider by ID
- [x] T041 [US2] Implement `src/main/llm/streaming.ts` with `StreamHandler`: manage `da:llm` streaming responses, chunk aggregation, error handling
- [x] T042 [P] [US2] Implement `src/main/llm/adapters/openai.ts` with `OpenAiAdapter`: chat.completions.create with streaming, schema context injection via system prompt
- [x] T043 [P] [US2] Implement `src/main/llm/adapters/anthropic.ts` with `AnthropicAdapter`: messages.create with streaming
- [x] T044 [P] [US2] Implement `src/main/llm/adapters/ollama.ts` with `OllamaAdapter`: local API streaming support
- [x] T045 [US2] Implement `src/main/llm/adapters/deepseek.ts` with `DeepSeekAdapter`: OpenAI-compatible API streaming
- [x] T046 [US2] Implement `src/main/ipc/handlers/llm.ts` registering `da:llm` handlers: `listProviders`, `createProvider`, `updateProvider`, `deleteProvider`, `setDefaultProvider`, `generateStream`, `onStreamChunk`
- [x] T047 [US2] Implement `src/main/ipc/handlers/chat.ts` registering `da:chat` handlers: `createSession`, `listSessions`, `getSession`, `deleteSession`, `sendMessage`, `executeSql`, `editSql`, `pinToDashboard`
- [x] T048 [US2] Implement `src/main/db/query-executor.ts` with `executeQuery()`: route to correct DB driver, run SQL through auditor FIRST, measure execution time, cache result in `QueryResult`, log to `AuditLog`
- [x] T049 [US2] Implement MCP context injection in `src/main/llm/context-builder.ts`: gather schema from `SchemaCache` + MCP server tools/resources, format as system prompt preamble
- [x] T050 [US2] Create `src/renderer/pages/ChatPage.tsx` with chat input, message history area, and session sidebar
- [x] T051 [US2] Create `src/renderer/components/chat/ChatBubble.tsx` with Markdown rendering (bold, lists, inline code), user/assistant role styling, timestamp
- [x] T052 [US2] Create `src/renderer/components/chat/SqlCard.tsx` with SQL syntax highlighting, Copy button (writes to clipboard), Execute button, Manual Edit button (inline textarea)
- [x] T053 [US2] Create `src/renderer/components/chat/DataGrid.tsx` with TanStack Virtual for row virtualization, client-side sorting (click headers), pagination (top 100 rows indicator), column filtering
- [x] T054 [US2] Implement streaming chat UI in `src/renderer/pages/ChatPage.tsx`: show typing indicator, render markdown chunks as they arrive, transition to SqlCard when SQL detected
- [x] T055 [US2] Implement "Pin to Dashboard" flow in `src/renderer/components/chat/SqlCard.tsx`: click opens dashboard selector modal (create new or select existing), calls `window.electron.chat.pinToDashboard(sqlCardId, dashboardId)`
- [x] T056 [US2] Create `src/renderer/stores/chatStore.ts` with Zustand: active session, messages array, streaming state, SQL cards cache
- [x] T057 [US2] Implement LLM provider runtime switching in `src/renderer/pages/SettingsPage.tsx` LLM section: dropdown of configured providers, `setDefaultProvider` call, immediate effect without restart
- [x] T058 [US2] Add error bubble handling in `src/renderer/pages/ChatPage.tsx`: LLM unreachable → friendly error bubble with retry button; DB connection lost → DataGrid error state with reconnect CTA

**Checkpoint**: Type "Show me total revenue by product category" → SQL Card appears → Execute → DataGrid renders with sorting/filtering → Pin to Dashboard creates widget

---

## Phase 5: User Story 3 - MCP Server Management (Priority: P2)

**Goal**: Configure and manage MCP servers with stdio/SSE transport, live status indicators, and automatic reconnection

**Independent Test**: Open Settings > MCP Configuration; add stdio MCP server with command/args/env; observe status change from Disconnected (gray) to Connected (green) within 5s; trigger error and see red status with message

### Tests for User Story 3 (Optional)

- [x] T059 [P] [US3] Contract test for `da:mcp` IPC methods in `tests/contract/mcp.contract.test.ts`

### Implementation for User Story 3

- [x] T060 [P] [US3] Create `src/main/db/mcp-server.ts` with CRUD for `McpServer` table
- [x] T061 [P] [US3] Create `src/main/mcp/transport.ts` with `StdioTransport` class (spawn child process, manage stdin/stdout/stderr, kill on disconnect) and `SseTransport` class (EventSource connection, headers, reconnection logic)
- [x] T063 [US3] Implement `src/main/mcp/client.ts` with `McpClient`: initialize connection per MCP protocol v1.0, list tools, list resources, call tool, handle errors
- [x] T064 [US3] Implement `src/main/mcp/registry.ts` with `McpRegistry`: manage multiple active connections, status tracking (`connected`/`disconnected`/`error`), exponential backoff retry (1s, 2s, 4s, max 3 retries)
- [x] T065 [US3] Implement `src/main/ipc/handlers/mcp.ts` registering `da:mcp` handlers: `listServers`, `addServer`, `updateServer`, `deleteServer`, `listTools`, `listResources`, `onStatusChange`
- [x] T066 [US3] Create `src/renderer/pages/McpConfigPage.tsx` with MCP server list, add/edit forms (command, args JSON array, env JSON object, SSE URL), delete confirmation
- [x] T067 [US3] Implement live status indicator component in `src/renderer/pages/McpConfigPage.tsx`: colored dot (gray=disconnected, green=connected, red=error) with tooltip showing `lastError`
- [x] T068 [US3] Implement MCP server process lifecycle in `src/main/mcp/registry.ts`: start on add, restart on update, kill on delete, emit `onStatusChange` events to renderer
- [x] T069 [US3] Add MCP fallback handling in chat flow in `src/main/llm/context-builder.ts`: if MCP crashes mid-session, fall back to database schema only, show non-blocking warning toast in renderer via `window.electron.app.onError`
- [x] T070 [US3] Validate MCP server health on app startup in `src/main/index.ts`: attempt to reconnect all configured servers, update statuses in database via `src/main/db/mcp-server.ts`

**Checkpoint**: Add MCP server → status turns green within 5s → kill server process → status turns red with error message → auto-retry 3 times with backoff → chat still works with schema fallback

---

## Phase 6: User Story 4 - Fixed Dashboard with Drag-and-Drop Layout (Priority: P2)

**Goal**: Create persistent dashboards with drag-and-drop, resizable widgets on 12-column grid, multiple view modes, and layout persistence across restarts

**Independent Test**: Pin widget from Chat to "Executive Sales Review" dashboard; switch to Dashboard workspace; drag widget to new position, resize; restart app; layout and widgets restored exactly

### Tests for User Story 4 (Optional)

- [x] T071 [P] [US4] Contract test for `da:dashboard` IPC methods in `tests/contract/dashboard.contract.test.ts`
- [x] T072 [P] [US4] Integration test for dashboard CRUD and layout persistence in `tests/integration/dashboard.integration.test.ts`

### Implementation for User Story 4

- [x] T073 [P] [US4] Create `src/main/db/dashboard.ts` with CRUD for `Dashboard` table; `createDashboard` initializes empty `layout_json` (`[]`)
- [x] T074 [P] [US4] Create `src/main/db/widget.ts` with CRUD for `Widget` table; `createWidget` from `SqlCard` source
- [x] T075 [US4] Implement `src/main/ipc/handlers/dashboard.ts` registering `da:dashboard` handlers: `listDashboards`, `createDashboard`, `renameDashboard`, `deleteDashboard`, `getDashboard`, `updateLayout`, `updateWidget`, `deleteWidget`, `toggleViewMode`
- [x] T076 [US4] Create `src/renderer/pages/DashboardPage.tsx` with dashboard selector sidebar and main canvas area
- [x] T077 [US4] Create `src/renderer/components/dashboard/DashboardCanvas.tsx` integrating `react-grid-layout` with 12-column grid, `isDraggable={true}`, `isResizable={true}`, `onLayoutChange` debounced save
- [x] T078 [US4] Create `src/renderer/components/dashboard/DraggableWidget.tsx` wrapper with widget chrome (title bar, view mode toggle, remove button), passes children to grid layout
- [x] T079 [US4] Create `src/renderer/components/dashboard/ChartWidget.tsx` with Recharts: `BarChart`, `LineChart`, `PieChart`, `KPI Stat Card` (big number), and `Table` view mode; reads `config_json` for axes/aggregation
- [x] T080 [US4] Implement widget view mode toggling in `src/renderer/components/dashboard/ChartWidget.tsx`: dropdown or icon buttons to switch between `table`, `bar`, `line`, `pie`, `kpi`; re-render chart with transitioned animation
- [x] T081 [US4] Implement dashboard layout persistence: `updateLayout` IPC call writes `layout_json` to `Dashboard` table on every drag/resize (debounced 500ms)
- [x] T082 [US4] Implement dashboard layout restoration in `src/renderer/components/dashboard/DashboardCanvas.tsx`: `getDashboard` returns widgets with positions; hydrate `react-grid-layout` from saved layout
- [x] T083 [US4] Create empty state in `src/renderer/pages/DashboardPage.tsx`: when dashboard has zero widgets, show illustration + CTA button "Go to Chat to add widgets"
- [x] T084 [US4] Implement dashboard create/rename/delete in sidebar: inline edit for rename, confirmation modal for delete, create with prompt for name
- [x] T085 [US4] Optimize dashboard performance: wrap `DraggableWidget` and `ChartWidget` with `React.memo`, use `useDeferredValue` for layout updates, ensure <16ms frame time during drag/resize
- [x] T086 [US4] Implement widget data refresh in `src/renderer/components/dashboard/DraggableWidget.tsx`: "Refresh" button in widget chrome re-executes source SQL via `executeSql` and updates displayed data

**Checkpoint**: Create "Sales Review" dashboard → Pin 3 queries from Chat → Drag/resize widgets smoothly at 60fps → Restart app → exact layout restored → Toggle widget to Bar Chart → works

---

## Phase 7: User Story 5 - Report Sharing as Polished Images (Priority: P2)

**Goal**: Export dashboard widgets and full dashboards as beautifully styled images with Carbon-style frames, gradient backgrounds, watermark toggle, and clipboard support

**Independent Test**: Navigate to any dashboard/widget → click "Share as Image" → select Viewport Capture → preview shows rounded corners + shadows + gradient → toggle watermark → click Copy to Clipboard → paste into Slack/Teams

### Tests for User Story 5 (Optional)

- [x] T087 [P] [US5] Contract test for `da:share` IPC methods in `tests/contract/share.contract.test.ts`

### Implementation for User Story 5

- [x] T088 [US5] Implement `src/main/ipc/handlers/share.ts` registering `da:share` handlers: `captureImage`, `saveToFile`, `copyToClipboard`
- [x] T089 [US5] Implement `src/main/ipc/handlers/app.ts` extending with `exportDashboard` (serialize dashboard + widgets + query metadata to JSON string) and `importDashboard` (parse JSON, create dashboard, re-executable against local DB)
- [x] T090 [P] [US5] Create `src/renderer/lib/image-export.ts` with `captureViewport()` using `html-to-image.toPng()` (target element selector, `pixelRatio: window.devicePixelRatio * 2`, CarbonWrapper styles) and `captureFullPage()` (measure DOM height, scroll and stitch, return composite Blob)
- [x] T092 [US5] Create `src/renderer/components/share/CarbonWrapper.tsx`: absolutely positioned wrapper with configurable `padding`, `gradient` background, `shadow`, `borderRadius` applied to captured DOM clone
- [x] T093 [US5] Create `src/renderer/components/share/ShareDialog.tsx` modal with: capture mode toggle (Viewport / Full Page), style preview, watermark toggle, format selector (PNG/JPEG), Save and Copy buttons
- [x] T094 [US5] Implement `saveToFile` in main process: `dialog.showSaveDialog` with `.png`/`.jpeg` filters, write `Uint8Array` blob to selected path
- [x] T095 [US5] Implement `copyToClipboard` in main process in `src/main/ipc/handlers/share.ts`: `clipboard.writeImage(nativeImage.createFromBuffer(blob))` for system clipboard paste support
- [x] T096 [US5] Implement brand watermark overlay in `src/renderer/components/share/CarbonWrapper.tsx`: conditional "Generated by Text2SQL App" text with semi-transparent styling at bottom-right
- [x] T097 [US5] Add "Share as Image" button to `src/renderer/components/dashboard/DraggableWidget.tsx` chrome (individual widget export) and `src/renderer/pages/DashboardPage.tsx` toolbar (full dashboard export)
- [x] T098 [US5] Implement progress indicator for large exports (>50 widgets): show spinner with cancel button in `src/renderer/components/share/ShareDialog.tsx`, abort `html-to-image` promise on cancel
- [x] T099 [US5] Implement dashboard JSON export UI in `src/renderer/pages/DashboardPage.tsx`: "Export JSON" button calls `exportDashboard`, downloads `.json` file via renderer blob URL
- [x] T100 [US5] Implement dashboard JSON import UI in `DashboardPage.tsx`: "Import Dashboard" button with file picker, calls `importDashboard`, shows success/error toast

**Checkpoint**: Share a 5-widget dashboard → image generates in <2s → copy to clipboard → paste into Slack; Export JSON → re-import on fresh app → dashboard re-executable

---

## Phase 8: Polish & Cross-Cutting Concerns

**Purpose**: v1.0 migration, performance, security, accessibility validation, and production readiness

- [x] T101 [P] Implement v1.0 data migration trigger in `src/main/index.ts`: on first launch, check `~/.dataagent/` for v1.0 data, run `src/main/db/migrations/v1-to-v2.ts`, show progress in splash screen
- [x] T102 Create `src/renderer/components/ErrorBoundary.tsx` with React class component: catch renderer crashes, show friendly error UI with "Reload App" button, log to main via `window.electron.app.onError`
- [x] T103 Implement global error toast system in `src/renderer/App.tsx`: `onError` IPC listener renders non-blocking toast notifications with dismiss button
- [x] T104 [P] Implement keyboard shortcuts in `src/renderer/hooks/useKeyboardShortcuts.ts`: Cmd/Ctrl+K (focus chat input), Cmd/Ctrl+D (new dashboard), Cmd/Ctrl+Shift+E (export image), ESC (close modal)
- [x] T105 [P] Add React performance optimizations in `src/renderer/components/chat/ChatBubble.tsx`, `src/renderer/components/chat/DataGrid.tsx`, `src/renderer/components/dashboard/ChartWidget.tsx`: wrap with `React.memo`; code-split `src/renderer/pages/DashboardPage.tsx` and `src/renderer/pages/McpConfigPage.tsx` with `React.lazy`
- [x] T106 Add Content Security Policy in `src/main/index.ts` `webPreferences`: `contentSecurityPolicy` restricting `script-src 'self'`, `connect-src` to LLM API hosts + MCP SSE URLs
- [x] T107 Validate context isolation across `src/renderer/**/*`: audit all renderer code ensuring NO `require('electron')` or `process` access; all main communication via `window.electron` only
- [x] T108 [P] Implement automated contrast ratio testing script in `scripts/test-contrast.js`: scan renderer DOM for text elements, compute contrast ratios, fail if <4.5:1 for normal text or <3:1 for large text
- [x] T109 Create `tests/e2e/onboarding.spec.ts` with Playwright: launch app → verify bright theme → navigate all sidebar items → create dashboard → share image → validate export
- [x] T110 [P] Write comprehensive `README.md` update in project root: v2.0.0 features, architecture diagram, development setup, testing commands, migration notes
- [x] T111 Final build verification: `npm run build` succeeds for main + renderer; `npm run dist` packages `.dmg`/`.exe` without errors; verify binary launches with all features functional
- [x] T112 Implement database connection recovery in `src/main/db/query-executor.ts`: detect connection loss mid-query, throw typed error, renderer shows reconnect button calling `window.electron.db.testConnection(id)`
- [x] T113 Add query execution timeout protection in `src/main/db/query-executor.ts`: 30-second hard timeout on all SQL queries, cancel long-running queries, show timeout error in `src/renderer/components/chat/DataGrid.tsx`
- [x] T114 [P] Implement `src/main/db/schema-cache.ts` with automatic schema harvesting: on DB connection test success, introspect tables/columns, populate `SchemaCache`, refresh on demand via `refreshSchema` IPC

---

## Dependencies & Execution Order

### Phase Dependencies

- **Phase 1 (Setup)**: No dependencies — can start immediately
- **Phase 2 (Foundational)**: Depends on Phase 1 completion — BLOCKS all user stories
- **Phase 3–7 (User Stories)**: All depend on Phase 2 completion
  - US1 (P1) → US2 (P1) → US3 (P2) → US4 (P2) → US5 (P2) in priority order
  - Stories can proceed in parallel if team capacity allows (after Phase 2)
- **Phase 8 (Polish)**: Depends on all desired user stories complete

### User Story Dependencies

| Story | Depends On | Independently Testable |
|-------|-----------|----------------------|
| US1 (P1) | Phase 2 | ✅ Yes — launch app, verify UI without DB/LLM |
| US2 (P1) | Phase 2, US1 (layout shell) | ✅ Yes — with LLM + DB configured |
| US3 (P2) | Phase 2, US1 (settings page) | ✅ Yes — add MCP server, observe status |
| US4 (P2) | Phase 2, US1, US2 (pin-to-dashboard) | ✅ Yes — pin widget, rearrange, persist |
| US5 (P2) | Phase 2, US1, US4 (dashboard canvas) | ✅ Yes — export any dashboard/widget |

### Within Each User Story

- Tests (if included) MUST be written and FAIL before implementation
- Database models before services
- Services before IPC handlers
- IPC handlers before renderer components
- Core implementation before integration/polish

### Parallel Opportunities

- All Setup tasks marked [P] can run in parallel (T003–T007)
- All Foundational tasks marked [P] can run in parallel (T009–T017, T020–T021)
- Once Phase 2 completes, ALL user stories can start in parallel:
  - Developer A: US1 (T022–T033)
  - Developer B: US2 (T036–T058)
  - Developer C: US3 (T060–T070)
  - Developer D: US4 (T073–T086)
  - Developer E: US5 (T088–T100)
- Models within a story marked [P] can run in parallel (e.g., T036–T039 in US2)
- Provider adapters in US2 marked [P] can run in parallel (T042–T045)
- Dashboard and Widget models in US4 marked [P] (T073–T074)

---

## Parallel Example: User Story 2

```bash
# Launch all models for User Story 2 together:
Task: "Create src/main/db/llm-provider.ts"
Task: "Create src/main/db/chat-session.ts"
Task: "Create src/main/db/sql-card.ts"
Task: "Create src/main/db/query-result.ts"

# Launch all LLM provider adapters together:
Task: "Implement OpenAI adapter in src/main/llm/adapters/openai.ts"
Task: "Implement Anthropic adapter in src/main/llm/adapters/anthropic.ts"
Task: "Implement Ollama adapter in src/main/llm/adapters/ollama.ts"
Task: "Implement DeepSeek adapter in src/main/llm/adapters/deepseek.ts"

# Launch all chat UI components together:
Task: "Create ChatBubble component in src/renderer/components/chat/ChatBubble.tsx"
Task: "Create SqlCard component in src/renderer/components/chat/SqlCard.tsx"
Task: "Create DataGrid component in src/renderer/components/chat/DataGrid.tsx"
```

---

## Implementation Strategy

### MVP First (User Stories 1 + 2 Only)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational (CRITICAL — blocks all stories)
3. Complete Phase 3: US1 — Bright & Minimalist UI/UX Overhaul
4. Complete Phase 4: US2 — Conversational Chat-to-SQL
5. **STOP and VALIDATE**: Test natural-language-to-SQL query end-to-end, verify DataGrid, test provider switching
6. Deploy/demo if ready — core value proposition delivered

### Incremental Delivery

1. Setup + Foundational → Foundation ready
2. Add US1 → Test independently (launch app, verify theme, keyboard nav, accessibility)
3. Add US2 → Test independently (chat → SQL → execute → DataGrid → pin)
4. Add US3 → Test independently (MCP config, connection, status)
5. Add US4 → Test independently (dashboard CRUD, drag-drop, persist)
6. Add US5 → Test independently (image export, JSON import/export)
7. Each story adds value without breaking previous stories

### Parallel Team Strategy

With multiple developers:

1. Team completes Phase 1 + Phase 2 together (foundational infrastructure)
2. Once Phase 2 is done:
   - Developer A: US1 (UI/UX overhaul + accessibility)
   - Developer B: US2 (chat-to-SQL core — highest business value)
   - Developer C: US3 (MCP management)
   - Developer D: US4 (dashboards)
   - Developer E: US5 (sharing/export)
3. Stories integrate via shared IPC contract (already defined in Phase 2)
4. Final Phase 8 polish done collaboratively

---

## Notes

- **[P] tasks** = different files, no dependencies on incomplete tasks
- **[Story] label** maps task to specific user story for traceability
- Each user story is independently completable and testable
- Stop at any checkpoint to validate story independently
- Commit after each task or logical group
- Avoid: vague tasks, same file conflicts, cross-story dependencies that break independence
- All file paths follow the Electron project structure defined in `plan.md`
- Credentials (API keys, passwords) are NEVER exposed to renderer process per IPC contract
- SQL execution always runs through Auditor in main process before hitting database
