# Feature Specification: NextGen Text2SQL Desktop v2.0.0

**Feature Branch**: `002-nextgen-text2sql-v2`  
**Created**: 2026-05-16  
**Status**: Draft  
**Input**: User description: "Product Specification: NextGen Text2SQL Desktop App (UI/UX & Feature Upgrade)"

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Bright & Minimalist UI/UX Overhaul (Priority: P1)

As a business analyst who uses the Text2SQL desktop app daily, I want a clean, bright, and breathable interface so that I can focus on data insights without visual fatigue from cluttered dark-themed developer-centric layouts.

**Why this priority**: The current dark, heavy interface creates cognitive load and discourages non-technical users. A modern, bright design is foundational to all other features — without it, the enterprise-grade capabilities will not feel accessible.

**Independent Test**: Can be fully tested by launching the application and verifying the visual theme, layout structure, and navigation without any database connection or LLM configuration.

**Acceptance Scenarios**:

1. **Given** the application is launched, **When** the main window opens, **Then** the interface displays a bright white (#FFFFFF) and ultra-light gray (#F8FAFC) background with a vibrant tech blue (#2563EB) accent color, replacing all previous dark-themed chrome.
2. **Given** the user is on any screen, **When** they look at functional zones, **Then** areas are separated by whitespace and an 8px grid system rather than heavy borders or dark separators.
3. **Given** the user wants to navigate between features, **When** they interact with the sidebar, **Then** a collapsible sidebar with lightweight Lucide linear icons provides navigation to Chat, Dashboards, Settings, and other workspaces.

---

### User Story 2 - Conversational Chat-to-SQL with MCP Context (Priority: P1)

As a non-technical business user, I want to type questions in natural language within a chat interface and receive generated SQL with live data previews, so that I can explore data without writing SQL manually.

**Why this priority**: This is the core value proposition of the product. The chat interface democratizes data access and the MCP integration ensures the LLM understands the actual database schema for accurate SQL generation.

**Independent Test**: Can be fully tested by configuring an LLM provider and a database connection, typing a natural language question, and receiving a generated SQL card with executable data preview.

**Acceptance Scenarios**:

1. **Given** the user is in the Chat workspace, **When** they type "Show me total revenue by product category for Q1 this year" and submit, **Then** a chat bubble appears with the question, the system injects database schema context via MCP, and a structured SQL Card is returned with Copy, Execute, and Manual Edit actions.
2. **Given** a SQL Card is displayed, **When** the user clicks Execute, **Then** a high-performance Data Grid renders underneath the chat bubble showing up to 100 rows with client-side sorting, pagination, and filtering.
3. **Given** a successful query result is displayed, **When** the user clicks "Pin to Dashboard", **Then** they can select an existing dashboard or create a new one, and the query widget is added to that dashboard.
4. **Given** an LLM provider is configured, **When** the user switches providers (e.g., from OpenAI to Ollama), **Then** subsequent chat queries are routed through the newly selected provider without requiring app restart.

---

### User Story 3 - MCP Server Management (Priority: P2)

As a power user or IT administrator, I want to configure and manage MCP (Model Context Protocol) servers so that the LLM can access rich contextual data from local and remote sources beyond just database schemas.

**Why this priority**: MCP support elevates the product from a simple SQL generator to an enterprise-grade context-aware data exploration platform. It enables integration with business knowledge bases, documentation, and other structured data sources.

**Independent Test**: Can be fully tested by opening the MCP settings panel, adding a new MCP server, and observing the live status indicator change from Disconnected to Connected.

**Acceptance Scenarios**:

1. **Given** the user is in Settings > MCP Configuration, **When** they add a new MCP server with a command, arguments, and environment variables using stdio transport, **Then** the server appears in the list with a live status indicator.
2. **Given** an MCP server is configured, **When** the server process starts successfully, **Then** the status indicator changes from gray (Disconnected) to green (Connected) within 5 seconds.
3. **Given** an MCP server encounters an error, **When** the connection fails, **Then** the status indicator changes to red (Error) and a concise error message is displayed.

---

### User Story 4 - Fixed Dashboard with Drag-and-Drop Layout (Priority: P2)

As a business analyst, I want to curate persistent dashboards from my chat queries so that I can create executive-ready views that update on demand and remain organized across sessions.

**Why this priority**: Dashboards transform ad-hoc chat queries into reusable business assets. The drag-and-drop layout empowers users to arrange insights meaningfully without developer assistance.

**Independent Test**: Can be fully tested by pinning at least one widget from the Chat tab to a dashboard, switching to the Dashboard workspace, and rearranging the widget on a 12-column grid.

**Acceptance Scenarios**:

1. **Given** the user is in the Dashboard workspace, **When** they create a new dashboard named "Executive Sales Review", **Then** the dashboard appears in the sidebar and an empty 12-column canvas is ready for widgets.
2. **Given** a dashboard has widgets, **When** the user drags a widget to a new position and resizes it, **Then** the layout updates smoothly with <16ms latency (60fps) and the arrangement persists after app restart.
3. **Given** a widget is displayed on a dashboard, **When** the user toggles its view mode, **Then** it switches seamlessly between Table, Bar Chart, Line Chart, Pie Chart, and KPI Stat Card.

---

### User Story 5 - Report Sharing as Polished Images (Priority: P2)

As a business user, I want to export dashboard widgets and full dashboards as beautifully styled images so that I can share insights in Slack, Teams, or presentations without needing to share the app itself.

**Why this priority**: Sharing is the final step in the data-insight lifecycle. High-fidelity image export with aesthetic polishing makes the product outputs presentation-ready, increasing adoption in enterprise environments.

**Independent Test**: Can be fully tested by navigating to any dashboard or widget, clicking "Share as Image", selecting a style, and saving the image to disk or copying it to clipboard.

**Acceptance Scenarios**:

1. **Given** the user is viewing a dashboard, **When** they click "Share as Image" and select "Viewport Capture", **Then** a stylized image is generated within 2 seconds featuring rounded corners, subtle shadows, and an optional gradient background.
2. **Given** the share dialog is open, **When** the user toggles the brand watermark option, **Then** the preview updates to include or exclude the "Generated by Text2SQL App" watermark.
3. **Given** a styled image preview is ready, **When** the user clicks "Copy to Clipboard", **Then** the image is copied to the system clipboard and can be pasted directly into Slack, Teams, or PowerPoint.
4. **Given** a large dashboard with many widgets, **When** the user selects "Full Page Canvas", **Then** the system asynchronously scrolls the DOM tree and stitches a complete image of the entire dashboard.

---

### Edge Cases

- What happens when the LLM provider API is unreachable? The chat interface must display a user-friendly error bubble and allow the user to retry or switch providers.
- What happens when an MCP server crashes during a chat session? The system must fall back to database schema context only and display a non-blocking warning toast.
- What happens when a dashboard has no widgets? The canvas must display a helpful empty state with a CTA to return to the Chat workspace.
- What happens when the user attempts to export a massive dashboard (50+ widgets) as an image? The export must complete within 2 seconds or show a progress indicator with a cancel option.
- What happens when the database connection is lost mid-query? The Data Grid must show a clear error state and offer a reconnect action.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The application MUST adopt a bright, high-contrast color system with pure white (#FFFFFF) primary backgrounds, ultra-light gray (#F8FAFC) secondary backgrounds, and vibrant tech blue (#2563EB) as the primary accent.
- **FR-002**: The interface MUST implement an 8px grid system with increased padding and margin globally, using whitespace rather than heavy borders to separate functional zones.
- **FR-003**: The application MUST provide a collapsible sidebar navigation using lightweight Lucide linear icons, with sections for Chat, Dashboards, Settings, and MCP Configuration.
- **FR-004**: The application MUST meet WCAG 2.1 AA accessibility standards, including: color contrast ratios (4.5:1 for normal text, 3:1 for large text), full keyboard navigation for all interactive elements, visible focus indicators, ARIA labels for screen readers, focus traps in modal dialogs, and appropriate live regions for dynamic content updates.
- **FR-005**: The application MUST support configurable LLM providers (OpenAI, Anthropic, Ollama, DeepSeek, etc.) with input fields for API Key, Base URL, Model Name, and Temperature.
- **FR-006**: The application MUST support adding MCP Servers via stdio or SSE transport, with configuration fields for Server Command, Arguments (args), and Environment Variables (env).
- **FR-007**: Each MCP Server MUST display a live status indicator (Connected / Disconnected / Error) on its configuration banner.
- **FR-008**: The Chat workspace MUST provide a standard bubble-chat interface supporting full Markdown rendering (bold, lists, inline code).
- **FR-009**: Generated SQL MUST be isolated in a dedicated SQL Card component with Copy, Execute, and Manual Edit actions.
- **FR-010**: Upon query execution, a high-performance Data Grid MUST render directly beneath the chat bubble, supporting client-side sorting, pagination (top 100 rows), and filtering.
- **FR-011**: Every successfully generated query card MUST include a "Pin to Dashboard" shortcut allowing the user to select or create a target dashboard.
- **FR-012**: The Dashboard workspace MUST allow users to create, rename, and manage multiple dashboards.
- **FR-013**: The dashboard canvas MUST implement a drag-and-drop and resizable mechanism on a standard 12-column grid.
- **FR-014**: Each dashboard widget MUST support dynamic toggling between Table, Bar Chart, Line Chart, Pie Chart, and KPI Stat Card views.
- **FR-015**: Dashboard layouts MUST persist across application restarts.
- **FR-016**: The application MUST provide a "Share as Image" utility on dashboards and individual widgets.
- **FR-016a**: Dashboards MUST be exportable as structured JSON files containing widget configurations, query definitions, and layout metadata; imported dashboards MUST be re-executable against the importer's configured database.
- **FR-017**: The image export MUST support two modes: "Viewport Capture" (visible area only) and "Full Page Canvas" (complete dashboard via async DOM scrolling).
- **FR-018**: Exported images MUST be wrapped in a stylized frame with rounded corners, subtle drop shadows, and an optional trendy gradient background.
- **FR-019**: The share dialog MUST provide a toggleable option to include or exclude a brand watermark.
- **FR-020**: Exported images MUST be savable to local disk (PNG/JPEG) or copyable directly to the system clipboard.
- **FR-021**: Dashboard drag/resize operations MUST maintain <16ms latency (60fps).
- **FR-022**: Image export operations MUST complete within 2 seconds for standard dashboards.
- **FR-023**: All LLM API keys and database credentials MUST be encrypted at rest using OS-native secure storage (Electron `safeStorage`, which leverages AES-256-GCM on macOS Keychain and DPAPI on Windows) and stored locally; no configuration data shall be uploaded to third-party cloud servers.

### Key Entities *(include if feature involves data)*

- **LLM Provider Configuration**: Represents a configured LLM endpoint (provider type, API key, base URL, model name, temperature). Each provider is independently manageable and switchable at runtime.
- **MCP Server**: Represents an external MCP connector (name, transport type, command, args, env vars, live connection status). Provides schema and context augmentation to the LLM.
- **Chat Session**: Represents a conversational thread (session ID, messages array, pinned status). Messages can be user questions, LLM responses, SQL cards, or data grids.
- **SQL Card**: A structured component within a chat message containing generated SQL, execution results, and action buttons (Copy, Execute, Edit, Pin).
- **Dashboard**: A named workspace containing an ordered collection of widgets arranged on a 12-column grid.
- **Widget**: A pinned query result residing on a dashboard (source query, current view mode, position, size).
- **Export Snapshot**: Represents a captured image configuration (capture mode, styling options, watermark toggle, output format).

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Users can complete a natural-language-to-SQL query and view results in the Data Grid in under 30 seconds from opening the Chat workspace.
- **SC-002**: Dashboard drag-and-drop and resize interactions maintain a consistent 60fps (frame time <16ms) on supported hardware.
- **SC-003**: Image export of a standard 5-widget dashboard completes in under 2 seconds from click to clipboard/file.
- **SC-004**: 90% of non-technical users can successfully generate their first SQL query without reading documentation.
- **SC-005**: The application supports at least 3 concurrent LLM provider configurations with instant switching latency under 1 second.
- **SC-006**: All interface text meets WCAG AA contrast ratios (4.5:1 for normal text, 3:1 for large text) as verified by automated contrast testing.
- **SC-007**: Dashboard layouts persist 100% of the time across application restarts (no layout loss or widget displacement).

## Clarifications

### Session 2026-05-16

- **Q**: Should v2.0 preserve and migrate all existing user data from v1.0, or is a clean-slate migration acceptable? → **A**: Full migration — All v1.0 data (dashboards, connections, queries, settings) auto-migrates to v2.0 schema on first launch.
- **Q**: What is the minimum accessibility compliance target for v2.0 beyond color contrast? → **A**: Full WCAG 2.1 AA — Includes screen reader support (ARIA labels, live regions), full keyboard navigation, focus traps in modals, and skip links.
- **Q**: What is the expected behavior when the application has no network access and no local LLM is configured? → **A**: Graceful degradation — Historical data (dashboards, past queries) is fully browsable; new chat/MCP attempts show a retry/reconfigure prompt; local LLM auto-prompted if installed.
- **Q**: What retention policy should apply to chat sessions and query history? → **A**: Unlimited — All chat sessions and query history retained indefinitely until manually deleted by the user.
- **Q**: Should dashboards be exportable/importable as structured files in addition to image sharing? → **A**: Yes, full support — Dashboards can be exported as JSON files and imported by other app instances; queries are re-executable against the importer's configured database.

## Assumptions

- Users have stable local network connectivity for LLM API calls; offline LLM support (e.g., local Ollama) is available as a fallback.
- The target platforms are Windows 10/11 (22H2+) and macOS Ventura (v13) or newer.
- Existing database connector infrastructure from v1.0.0 will be reused; this specification focuses on UI/UX and feature additions.
- **All v1.0 user data (dashboards, connection profiles, query history, settings) MUST be automatically migrated to the v2.0 schema on first launch.** The migration must be non-destructive and reversible (backup of v1.0 data retained until migration is confirmed successful).
- Mobile and tablet form factors are out of scope for v2.0.0; the application is optimized for desktop window sizes (1024px width and above).
- The MCP protocol specification (v1.0) is stable and will not introduce breaking changes during the v2.0.0 development cycle.
- Users have modern GPUs capable of rendering 60fps CSS animations for dashboard interactions.
