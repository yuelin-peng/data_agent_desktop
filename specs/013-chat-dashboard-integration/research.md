# Research: Chat Dashboard Integration

**Feature**: 013-chat-dashboard-integration  
**Date**: 2026-05-25  
**Spec**: specs/013-chat-dashboard-integration/spec.md

## Decisions

### Charting Library: ECharts (Existing)

**Decision**: Continue using Apache ECharts via `echarts-for-react` wrapper.

**Rationale**:
- ECharts is already integrated in the project (`frontend/src/lib/echarts-config.ts`, `frontend/src/components/charts/`)
- Supports all 7 required chart types natively:
  - Bar, Line, Area (line with areaStyle), Pie, Scatter: native ECharts series types
  - Table: custom `renderItem` or separate HTML table component
  - Metric/Card: simple React component (KpiCard already exists)
- Excellent performance with large datasets via `dataZoom` and `progressive` rendering
- Active maintenance, TypeScript definitions available
- No additional bundle size cost (already a dependency)

**Alternatives considered**:
- Recharts: Lighter but missing some advanced features; would add a second charting library
- Chart.js: Good but ECharts already chosen and has more built-in interaction features
- D3.js: Too low-level for this use case; excessive implementation effort

### Dashboard Layout: react-grid-layout

**Decision**: Use `react-grid-layout` for dashboard grid persistence.

**Rationale**:
- Industry standard for React dashboard builders
- Supports drag-and-drop, resizing, and responsive breakpoints
- Layout state serializes to JSON (matches existing `LayoutJSON` field in Dashboard model)
- Compatible with Wails/Vite bundling
- Position data maps directly to existing `LayoutItem` / `Position` DTOs

**Alternatives considered**:
- Custom CSS Grid + dnd-kit: More flexible but higher implementation cost
- Golden Layout: More complex than needed; designed for IDE-style layouts

### Clipboard API: Browser Clipboard API

**Decision**: Use the browser Clipboard API (`navigator.clipboard.writeText`) for message copy.

**Rationale**:
- Wails applications run in a webview with full browser API access
- No backend binding needed for simple text copy
- Works consistently across macOS and Windows
- For formatted content (markdown), copy raw text as specified in requirements

**Fallback**: If Clipboard API is unavailable (older webview), gracefully hide the copy button.

### Draft Storage: SQLite (Extend Chat Session Table)

**Decision**: Store per-session drafts in the SQLite `chat_sessions` table via a new `draft_content` column.

**Rationale**:
- Drafts are session-scoped and should persist across restarts (FR-004)
- SQLite is the established persistence layer for chat data (per spec 012)
- Simple schema migration: add nullable `draft_content TEXT` column
- Saves on window blur and session switch events (no polling needed)
- Aligns with Data Sovereignty principle (data stays local)

**Alternatives considered**:
- In-memory only (Zustand store): Loses drafts on crash/force-close
- JSON config file: Wrong abstraction; drafts are chat data, not settings

### LLM Input Extraction: Extend Existing LLM Client

**Decision**: Reuse `internal/service/llm/client.go` with a new prompt template for field extraction.

**Rationale**:
- LLM infrastructure already exists (client, registry, validator, mock mode)
- Constitution requires Mock LLM mode for testing
- Prompt engineering approach: send SQL + schema context, request field analysis
- Response parsed into structured `ExtractedInputField` array
- 5-second timeout enforced via context with deadline

**Prompt strategy**:
```
Analyze this SQL query and identify fields suitable for dashboard filtering:
- Categorical fields (good for dropdowns)
- Temporal fields (good for date/time pickers)
Return JSON array: [{"field": "...", "type": "dropdown|date", "reason": "..."}]
```

## Unknowns Resolved

1. **Chart type implementation**: All 7 types achievable with ECharts + custom components
2. **Dashboard grid system**: react-grid-layout compatible with existing model
3. **Clipboard mechanism**: Browser API, no backend code needed
4. **Draft persistence**: SQLite column extension, minimal migration
5. **LLM extraction**: Reuse existing client with new prompt
