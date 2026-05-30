# Implementation Plan: Chat Page Enhancements with Dashboard Integration

**Branch**: `013-chat-dashboard-integration` | **Date**: 2026-05-25 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `/specs/013-chat-dashboard-integration/spec.md`

## Summary

Extend the DataAgent Desktop chat experience with session management (rename/delete), per-session draft persistence, message copying, and full dashboard integration with SQL pinning, chart type switching, auto-refresh, and LLM-powered input field extraction. Migrate dashboards from FileDB to SQLite.

## Technical Context

**Language/Version**: Go 1.21+, TypeScript/React (Vite)  
**Primary Dependencies**: Wails v2, ECharts (echarts-for-react), react-grid-layout, Zustand, SQLite (wal mode)  
**Storage**: SQLite (migrate dashboards from FileDB), OS keyring for credentials  
**Testing**: Go test + testcontainers-go, Vitest, Playwright E2E  
**Target Platform**: Desktop (macOS, Windows) via Wails  
**Project Type**: desktop-app  
**Performance Goals**: <200ms session write, <3s chart render, <5s LLM extraction, <1s dropdown population  
**Constraints**: 5s LLM timeout (non-blocking), 30s auto-refresh default, single-user desktop  
**Scale/Scope**: 1,000 sessions/connection, 10,000 messages, 100 dashboards/connection, 50 charts/dashboard

## Constitution Check

| Principle | Status | Notes |
|-----------|--------|-------|
| I. Data Sovereignty | ✅ Pass | All SQL execution stays local; no raw data leaves device |
| II. Business-Centric Design | ✅ Pass | Rename/delete/copy are intuitive; dashboard inputs abstract SQL complexity |
| III. Dual-Core Isolation | ⚠️ Watch | Dashboard bindings (`internal/app/dashboard.go`) currently stubs; must delegate to `internal/service/dashboard/` |
| IV. Integration Testing | ✅ Pass | testcontainers-go for DB; Mock LLM mode for extraction testing |
| V. Security & Defense | ✅ Pass | SQL auditor already intercepts dangerous queries; pinned charts re-execute through existing pipeline |
| VI. Technical Evolution | ✅ Pass | ECharts already chosen; MCP protocol preserved |
| VII. Combinatorial Priority | ✅ Pass | Stories are independently implementable; P1 (sessions) can ship without P2 (dashboards) |

**Re-evaluation Post-Design**: Dual-Core Isolation risk mitigated — all new dashboard logic will live in `internal/service/dashboard/` and `internal/service/chart/`, with bindings remaining thin wrappers.

## Project Structure

### Documentation (this feature)

```text
specs/013-chat-dashboard-integration/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/           # Phase 1 output
│   └── wails-bindings.md
└── tasks.md             # Phase 2 output (/speckit.tasks)
```

### Source Code (repository root)

```text
internal/
├── app/
│   ├── chat.go              # Extended: RenameSession, DeleteSession, draft bindings
│   ├── dashboard.go         # Extended: Full CRUD, pin, refresh, input management
│   └── app.go               # Wire new repositories and services
├── service/
│   ├── chat/
│   │   └── session.go       # Existing: name generation, uniqueness
│   ├── dashboard/
│   │   ├── service.go       # Extended: soft-delete, auto-refresh config
│   │   ├── chart_service.go # NEW: SQL execution, data transformation, refresh
│   │   └── input_service.go # NEW: dropdown population, date filtering
│   └── llm/
│       └── extractor.go     # NEW: prompt template + field extraction
├── repository/
│   ├── chat_session.go      # Extended: draft_content column
│   ├── dashboard.go         # MIGRATED: FileDB → SQLite
│   ├── pinned_chart.go      # NEW: SQLite CRUD
│   └── dashboard_input.go   # NEW: SQLite CRUD
└── model/
    ├── chat.go              # Extended: DraftContent field
    ├── entity.go            # Extended: Dashboard soft-delete, ConnectionID
    └── dto.go               # Extended: DashboardInputDTO, ExtractedFieldDTO

frontend/src/
├── components/
│   ├── chat/
│   │   ├── SessionSidebar.tsx      # Extended: rename/delete actions
│   │   ├── ChatMessageList.tsx     # Extended: copy button per message
│   │   └── ChatInput.tsx           # Extended: per-session draft
│   ├── dashboard/
│   │   ├── DashboardGrid.tsx       # Extended: react-grid-layout integration
│   │   ├── DashboardCanvas.tsx     # Extended: auto-refresh, inputs
│   │   ├── DashboardList.tsx       # Extended: create/rename/delete
│   │   ├── PinChartModal.tsx       # NEW: chart type + LLM extraction
│   │   ├── ChartRenderer.tsx       # NEW: ECharts wrapper (7 types)
│   │   ├── DashboardInputBar.tsx   # NEW: global filter controls
│   │   └── DashboardInputConfig.tsx# NEW: LLM suggestion review
│   └── charts/
│       ├── BarChart.tsx            # Existing
│       ├── LineChart.tsx           # Existing
│       ├── PieChart.tsx            # Existing
│       ├── AreaChart.tsx           # NEW
│       ├── ScatterChart.tsx        # NEW
│       ├── TableChart.tsx          # NEW
│       └── MetricCard.tsx          # Existing (KpiCard rename)
├── stores/
│   ├── sessionStore.ts      # Extended: per-session drafts, rename/delete actions
│   └── dashboardStore.ts    # Extended: inputs, auto-refresh, layout
├── pages/
│   ├── ChatPage.tsx         # Extended: draft save on blur/switch
│   ├── DashboardCanvas.tsx  # Extended
│   └── DashboardList.tsx    # Extended
└── types/
    └── bindings.d.ts        # Extended: new Wails binding types
```

**Structure Decision**: Single project (default). Backend Go services with Wails bindings; React/Vite frontend. Dashboard components organized under `frontend/src/components/dashboard/`.

## Complexity Tracking

> No constitution violations requiring justification. All complexity is within acceptable bounds for the existing architecture.
