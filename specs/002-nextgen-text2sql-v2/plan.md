# Implementation Plan: NextGen Text2SQL Desktop v2.0.0

**Branch**: `002-nextgen-text2sql-v2` | **Date**: 2026-05-16 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `/specs/002-nextgen-text2sql-v2/spec.md`

## Summary

NextGen Text2SQL Desktop v2.0.0 transitions from the Wails3+Go architecture to an Electron+React+TypeScript stack. This enables deeper OS integration (native window chrome, secure storage via safeStorage), richer UI capabilities (virtualized data grids, advanced animations), and native MCP process lifecycle management. The feature delivers a bright, minimalist UI overhaul; conversational chat-to-SQL with MCP context injection; drag-and-drop fixed dashboards; and high-fidelity image sharing.

## Technical Context

**Language/Version**: TypeScript 5.x (Renderer), Node.js 20+ (Main), Electron 30+  
**Primary Dependencies**: React 18, Tailwind CSS, Lucide React, @modelcontextprotocol/sdk, react-grid-layout, Recharts, html-to-image, SQLite3 (better-sqlite3)  
**Storage**: SQLite (local file via better-sqlite3), Electron safeStorage for secrets  
**Testing**: Vitest (unit), Playwright (E2E), node:test (main process)  
**Target Platform**: Windows 10/11 (22H2+), macOS Ventura (v13+)  
**Project Type**: desktop-app (Electron)  
**Performance Goals**: <1.5s cold start, 60fps dashboard drag/resize, <2s image export  
**Constraints**: Renderer memory ceiling <500MB, no external runtime required by end user  
**Scale/Scope**: Single-user desktop app, unlimited local chat history, dashboards with up to 50 widgets

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Notes |
|-----------|--------|-------|
| I. Data Sovereignty | PASS | Raw data stays local; only schema metadata transmitted to LLM. Electron main process executes all SQL locally. |
| II. Business-Centric Design | PASS | Bright UI, bubble chat, semantic bridge via MCP. No raw SQL stack traces exposed. |
| III. Dual-Core Isolation | VIOLATION (justified) | Constitution was written for Wails3 (Go backend + React frontend). v2.0.0 switches to Electron (Node.js main + React renderer). The architectural principle of logic-binding separation is preserved: `src/main/` handles OS/API/storage (formerly `internal/app`), `src/preload/` provides the ContextBridge IPC layer, and `src/renderer/` contains pure UI logic. The unidirectional dependency flow is maintained. |
| IV. Integration Testing Standards | PASS | Mock LLM and Mock DB modes preserved. Playwright E2E covers full lifecycle. Security injection tests maintained. |
| V. Security & Defense | PASS | Read-only boundary, SQL Auditor, audit logging all preserved. Electron safeStorage replaces file-based AES keyring. |
| VI. Technical Evolution | VIOLATION (justified) | Constitution specifies "Go as the Core" and "Wails+Vite". v2.0.0 amends this to "Node.js/Electron as the Core" and "Electron+React" for deeper OS integration and richer UI capabilities. MCP protocol adherence is maintained. |

**Justification for Architecture Change**: Electron was selected over Wails3 for v2.0.0 because:
1. Native OS integration (safeStorage, native menus, window controls) is required for enterprise security compliance.
2. MCP server lifecycle management (spawning/terminating sub-processes, stdio/SSE transport) is more mature in the Node.js ecosystem.
3. The UI requirements (virtualized grids, complex drag-and-drop, html-to-image canvas capture) are better supported by the Electron+React ecosystem.
4. The official `@modelcontextprotocol/sdk` is a TypeScript-first library.

## Project Structure

### Documentation (this feature)

```text
specs/002-nextgen-text2sql-v2/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/           # Phase 1 output
└── tasks.md             # Phase 2 output
```

### Source Code (repository root)

```text
src/
├── main/                # Electron Main Process
│   ├── index.ts         # Entry point, window lifecycle
│   ├── mcp/             # MCP client and server lifecycle
│   │   ├── client.ts
│   │   ├── transport.ts
│   │   └── registry.ts
│   ├── db/              # SQLite persistence layer
│   │   ├── connection.ts
│   │   ├── schema.ts
│   │   └── migrations/
│   ├── llm/             # LLM provider orchestration
│   │   ├── providers.ts
│   │   ├── streaming.ts
│   │   └── config.ts
│   ├── security/        # SQL auditor, safeStorage, encryption
│   │   ├── auditor.ts
│   │   ├── keychain.ts
│   │   └── audit-log.ts
│   └── ipc/             # IPC handler registration
│       ├── handlers.ts
│       └── channels.ts
├── preload/             # ContextBridge API exposure
│   └── index.ts
├── renderer/            # React UI (Chromium Renderer)
│   ├── main.tsx         # React root
│   ├── App.tsx          # Root layout with sidebar + canvas
│   ├── components/      # Reusable UI components
│   │   ├── ui/          # Design-system primitives (Button, Card, Input)
│   │   ├── sidebar/
│   │   ├── chat/
│   │   │   ├── ChatBubble.tsx
│   │   │   ├── SqlCard.tsx
│   │   │   └── DataGrid.tsx
│   │   ├── dashboard/
│   │   │   ├── DashboardCanvas.tsx
│   │   │   ├── DraggableWidget.tsx
│   │   │   └── ChartWidget.tsx
│   │   └── share/
│   │       ├── ShareDialog.tsx
│   │       └── CarbonWrapper.tsx
│   ├── pages/           # Top-level workspace screens
│   │   ├── ChatPage.tsx
│   │   ├── DashboardPage.tsx
│   │   ├── SettingsPage.tsx
│   │   └── McpConfigPage.tsx
│   ├── hooks/           # Custom React hooks
│   ├── stores/          # Zustand state stores
│   └── lib/             # Utility functions, theme tokens
├── shared/              # Types shared between main and renderer
│   └── types.ts
└── assets/              # Static assets (icons, fonts)

electron.vite.config.ts  # Vite config for main/preload/renderer
tailwind.config.js       # Design tokens (colors, spacing, typography)
tsconfig.json
package.json
```

**Structure Decision**: Electron's multi-process architecture maps naturally to `src/main/` (Node.js backend), `src/preload/` (security bridge), and `src/renderer/` (React UI). This replaces the previous `internal/` Go structure while preserving the Dual-Core Isolation principle.

## Complexity Tracking

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| Architecture switch (Wails→Electron) | Required for native safeStorage, MCP SDK, advanced UI capabilities | Wails3 lacks mature safeStorage, stdio process management, and virtualized grid libraries |
| SQLite in renderer-adjacent main | Required for synchronous, high-performance local queries | Lowdb is JSON-based and cannot handle 100k+ row result sets efficiently |
| html-to-image canvas capture | Required for Carbon-style polished exports | Native screenshot APIs cannot apply CSS gradient wrappers or DOM-level styling |
