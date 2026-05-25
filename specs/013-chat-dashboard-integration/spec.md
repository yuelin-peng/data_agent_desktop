# Feature Specification: Chat Page Enhancements with Dashboard Integration

**Feature Branch**: `013-chat-dashboard-integration`  
**Created**: 2026-05-25  
**Status**: Draft  
**Input**: User description: "Chat Page Requirements
1. Session Management
Support renaming sessions
Support deleting sessions
2. Chat Message Copy
Support copying chat messages, including both user-sent messages and assistant responses
3. Draft Input Independence
The input component for each session must be independent — meaning every session maintains its own draft input
4. SQL Pinning & Dashboard Integration
SQL can be pinned to either:
The original dashboard, or
A new dashboard
Dashboards must support different chart types
5. Smart Input Field Extraction (via LLM)
When pinning SQL as a chart, certain fields can be extracted as dashboard inputs
Which fields are eligible for input is determined by an LLM
Supported input condition types include:
Dropdown boxes
Time/date boxes"

## Clarifications

### Session 2026-05-25

- **Q**: Should users be able to restore soft-deleted chat sessions themselves, and if so, how? → **A**: No user-facing restore in v1; soft-deleted sessions are retained purely as a safety net for data recovery and cannot be self-served.
- **Q**: Is the "original (default)" dashboard automatically created per database connection, and can users rename or delete it? → **A**: Not auto-created; users must explicitly create their first dashboard before any pinning is possible.
- **Q**: How frequently should draft inputs be auto-saved? → **A**: Only on window blur and session switch; no periodic auto-save.
- **Q**: How should pinned charts update their data after the initial load? → **A**: Both manual refresh and auto-refresh; users can toggle auto-refresh on/off per dashboard with a default interval of 30 seconds.
- **Q**: When a user interacts with a dashboard input, which charts are affected? → **A**: Global filters — inputs apply to all charts on the dashboard that reference compatible fields or the same underlying data source.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Session Management (Priority: P1)

As a user, I want to rename and delete my chat sessions so that I can organize my conversation history and remove sessions I no longer need.

**Why this priority**: Session management is foundational to the chat experience. Without the ability to organize and clean up sessions, users will struggle to navigate growing conversation histories, leading to frustration and reduced productivity.

**Independent Test**: Can be fully tested by creating multiple chat sessions, renaming them to meaningful names, deleting unwanted sessions, and verifying that the session list reflects all changes accurately.

**Acceptance Scenarios**:

1. **Given** a user has an existing chat session with an auto-generated or default name, **When** they trigger the rename action and enter a new name, **Then** the session is immediately renamed and the new name persists across application restarts
2. **Given** a user attempts to rename a session to a name that is already used by another session in the same connection group, **When** they confirm the rename, **Then** the system allows duplicate names but visually distinguishes them with a subtle discriminator
3. **Given** a user has an existing chat session, **When** they trigger the delete action and confirm the deletion, **Then** the session is soft-deleted (hidden from the main list but retained in the database). No user-facing restore mechanism is provided in v1
4. **Given** a user triggers the delete action on a session, **When** they cancel or dismiss the confirmation dialog, **Then** the session remains fully visible and unchanged
5. **Given** a user navigates the session list using only the keyboard, **When** they trigger rename or delete actions, **Then** all interactions are completable without a mouse and screen reader feedback is provided

---

### User Story 2 - SQL Pinning and Dashboard Integration (Priority: P2)

As a user, I want to pin SQL queries from chat responses to dashboards so that I can create persistent visualizations and monitor key metrics without re-running queries manually.

**Why this priority**: SQL pinning transforms transient chat interactions into reusable business intelligence assets. This bridges the gap between ad-hoc data exploration and structured reporting, delivering significant long-term value.

**Independent Test**: Can be fully tested by running a SQL query in a chat session, pinning the results to a dashboard as a chart, and verifying the chart renders correctly and persists across sessions.

**Acceptance Scenarios**:

1. **Given** a chat message contains a SQL query and its result set, **When** the user selects the pin action, **Then** they can choose an existing dashboard or create a new dashboard with a custom name
2. **Given** a user is pinning SQL to a new dashboard, **When** they enter a dashboard name and confirm, **Then** the dashboard is created and the SQL is pinned as a chart within it
3. **Given** a SQL query result has been pinned to a dashboard, **When** the user views that dashboard, **Then** the chart renders the data correctly using the selected chart type
4. **Given** a dashboard contains multiple pinned charts, **When** the user rearranges or resizes the charts, **Then** the layout persists and the dashboard remains functional
5. **Given** a user views a pinned chart on a dashboard, **When** the underlying data changes (e.g., database is updated), **Then** the chart reflects the current data on next refresh or load
6. **Given** a user views a dashboard using a screen reader, **When** they navigate to a pinned chart, **Then** the chart data is accessible via an alternative representation or descriptive text

---

### User Story 3 - Draft Input Independence (Priority: P3)

As a user, I want each chat session to maintain its own draft input so that I can switch between sessions without losing partially composed messages.

**Why this priority**: Draft independence is essential for productive multi-session workflows. Users frequently context-switch between conversations, and losing draft content discourages exploration and reduces efficiency.

**Independent Test**: Can be fully tested by typing partial messages in multiple sessions, switching between them, and verifying that each session retains its unique draft content.

**Acceptance Scenarios**:

1. **Given** a user is typing a message in Session A but has not sent it, **When** they switch to Session B, **Then** the draft in Session A is preserved and the input field shows Session B's draft (or empty if none exists)
2. **Given** a user has drafts in multiple sessions, **When** they close and reopen the application, **Then** all draft inputs are restored to their respective sessions
3. **Given** a user sends a message in a session that had a draft, **When** the message is successfully sent, **Then** the draft is cleared for that session
4. **Given** a user clears the input field manually (e.g., by selecting all and deleting), **When** they switch to another session and back, **Then** the cleared state is preserved (no draft remains)

---

### User Story 4 - Chat Message Copy (Priority: P4)

As a user, I want to copy chat messages so that I can reuse content, share insights, or paste queries into other tools.

**Why this priority**: Message copy is a basic but essential quality-of-life feature. It enables users to leverage chat outputs in external workflows and reduces friction when transferring information.

**Independent Test**: Can be fully tested by selecting copy actions on both user messages and assistant responses and verifying the clipboard contains the exact message content.

**Acceptance Scenarios**:

1. **Given** a chat message from the user is displayed, **When** the user triggers the copy action (e.g., via a copy button or context menu), **Then** the complete message content is copied to the system clipboard
2. **Given** an assistant response containing text, SQL code, or formatted output is displayed, **When** the user triggers the copy action, **Then** the complete response content is copied to the system clipboard preserving formatting where applicable
3. **Given** a user has copied a message, **When** they paste the content elsewhere, **Then** the pasted text matches the original message exactly
4. **Given** a message contains special characters, code blocks, or markdown formatting, **When** the user copies it, **Then** the raw text content is copied without UI artifacts or truncation
5. **Given** a user navigates to a chat message using only the keyboard, **When** they trigger the copy action, **Then** the action is completable without a mouse and a screen reader announces "Message copied"

---

### User Story 5 - Smart Input Field Extraction (Priority: P5)

As a user, I want the system to automatically identify which SQL query fields can serve as dashboard inputs so that I can create interactive, filterable dashboards without manually analyzing the query structure.

**Why this priority**: Smart input extraction dramatically lowers the barrier to creating interactive dashboards. Manual field identification requires SQL expertise and is error-prone; LLM-assisted extraction makes dashboard interactivity accessible to all users.

**Independent Test**: Can be fully tested by pinning a SQL query to a dashboard, triggering input field extraction, and verifying that the suggested fields correctly populate dropdown or date input controls on the dashboard.

**Acceptance Scenarios**:

1. **Given** a user is pinning a SQL query to a dashboard, **When** they opt to enable smart input extraction, **Then** the system uses an LLM to analyze the query and identify candidate fields for dashboard inputs
2. **Given** the LLM has identified candidate input fields, **When** the user reviews the suggestions, **Then** they can select which fields to expose as dashboard inputs and choose the input type (dropdown or time/date) for each
3. **Given** a dashboard has configured input fields, **When** a user interacts with a dropdown input, **Then** the dropdown is populated with distinct values from the corresponding database field
4. **Given** a dashboard has configured time/date inputs, **When** a user selects a date range, **Then** the pinned charts are filtered to show only data within that range
5. **Given** the LLM fails to identify any suitable input fields or the analysis times out, **When** the user is notified, **Then** they can proceed to pin the chart without inputs or manually configure inputs later

---

### Edge Cases

- What happens when a user renames a session to an empty string or only whitespace? The system should reject the rename and prompt for a valid name, or fall back to the previous name.
- What happens when a user deletes a session that is currently active? The system should soft-delete the session, clear the active session view, and redirect the user to another available session or the empty state.
- What happens when a user switches sessions rapidly? Drafts are saved at the moment of switch; if the switch occurs before blur, the last known draft state is preserved per session without cross-session leakage.
- What happens when a SQL query returns no rows or errors during pinning? The system should allow pinning but display an appropriate empty-state or error indicator on the dashboard chart.
- What happens when a chart type does not suit the query result structure (e.g., pie chart with negative values)? The system should either warn the user or gracefully degrade to a compatible chart type (e.g., table).
- What happens when a user pins the same SQL query to multiple dashboards? Each pin is treated as an independent chart instance with its own configuration.
- What happens when an extracted input field's distinct value list is very large (e.g., thousands of values)? The system should either paginate the dropdown, support search within the dropdown, or warn the user that the field may not be suitable as a dropdown input.
- What happens when the LLM service is unavailable during input field extraction? The system should notify the user and allow them to retry or proceed without smart extraction.
- What happens when a dashboard is deleted? All pinned charts within it are soft-deleted along with the dashboard (hidden from the dashboard list but retained in storage). Users MUST be warned that the action hides the dashboard and its charts; they can be restored or permanently purged in a future version.
- What happens when a user asks to restore a deleted session? The system should inform the user that restore is not available in v1 and direct them to create a new session if needed.
- What happens when a user tries to pin SQL but no dashboards exist yet? The system should prompt the user to create a new dashboard first, or guide them through dashboard creation as part of the pinning flow.
- What happens when a dashboard input targets a field that is not present in all charts? The input MUST only filter charts that reference the compatible field; charts without the field MUST display unfiltered data.
- What happens when a user copies a message that contains interactive elements (e.g., buttons, embedded charts)? Only the text content should be copied, not UI controls or interactive components.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The system MUST allow users to rename any chat session via an explicit rename action (e.g., button, context menu, or inline edit). Renamed titles MUST persist immediately and survive application restarts.
- **FR-002**: The system MUST allow users to delete any chat session via an explicit delete action with a confirmation dialog. Deleted sessions MUST be soft-deleted (hidden from the main list, retained in storage) and MUST NOT be permanently removed. No user-facing restore mechanism is required in v1.
- **FR-003**: The system MUST provide a copy action for every chat message (both user-sent and assistant responses). When triggered, the complete message content MUST be copied to the system clipboard.
- **FR-004**: The system MUST maintain an independent draft input for each chat session. Drafts MUST auto-save on window blur and on session switch, and MUST be restored when the user returns to the session. No periodic timer-based auto-save is required.
- **FR-005**: The system MUST allow users to pin SQL query results from chat messages to dashboards. Users MUST be able to choose an existing dashboard or create a new named dashboard. If no dashboards exist, the user MUST create one before pinning.
- **FR-006**: Dashboards MUST support the following chart types for rendering pinned SQL data: bar, line, area, pie, table, metric/card, and scatter. Users MUST be able to change the chart type after pinning.
- **FR-007**: The system MUST allow users to create new dashboards with custom names when pinning SQL. Newly created dashboards MUST be immediately available for future pins.
- **FR-008**: The system MUST allow users to rename and delete dashboards. When a dashboard is deleted, it and all pinned charts within it MUST be soft-deleted (hidden but retained in storage). Users MUST be warned that the action hides the dashboard and charts before they can be restored or permanently purged in a future version.
- **FR-009**: When pinning SQL to a dashboard, the system MUST automatically trigger smart input field extraction powered by an LLM as part of the pinning flow. The analysis MUST complete within 5 seconds and MUST NOT block the user from proceeding with the pin if the analysis is slow or fails.
- **FR-010**: If smart input extraction is enabled, the system MUST use an LLM to analyze the SQL query and identify candidate fields that can serve as dashboard inputs (e.g., fields suitable for filtering or parameterization).
- **FR-011**: The system MUST support at least two input condition types for extracted dashboard inputs: dropdown boxes (for categorical or discrete values) and time/date boxes (for temporal filtering). Dashboard inputs MUST act as global filters applied to all compatible charts on the dashboard.
- **FR-012**: For dropdown inputs, the system MUST populate the dropdown with distinct values from the corresponding database field, or provide a search mechanism if the value set is large.
- **FR-013**: For time/date inputs, the system MUST allow users to select date or date-time ranges, and all compatible charts on the dashboard MUST filter their displayed data accordingly.
- **FR-014**: The system MUST allow users to review, accept, reject, or modify the LLM-suggested input fields before they are applied to the dashboard.
- **FR-015**: If the LLM service is unavailable or the analysis fails, the system MUST notify the user with a clear error message and allow them to proceed with pinning without smart inputs or retry later.
- **FR-016**: The system MUST handle duplicate dashboard names by appending a subtle discriminator (e.g., sequential number or timestamp) to ensure uniqueness.
- **FR-017**: Pinned charts on dashboards MUST reflect the current database state when loaded, manually refreshed, or auto-refreshed. Auto-refresh MUST be togglable per dashboard with a default interval of 30 seconds. Charts MUST NOT show stale cached results beyond the configured refresh interval.
- **FR-018**: The system MUST validate that a SQL query executes successfully before allowing it to be pinned to a dashboard. Queries that fail or return errors MUST NOT be pin-able.

### Key Entities *(include if feature involves data)*

- **Chat Session**: Represents a conversation thread. Extended with rename capability (user-editable display name) and soft-delete state (deletion timestamp, hidden flag).
- **Chat Message**: Represents a single message within a session. Extended with a copy action capability; message content is treated as immutable once sent.
- **Draft Input**: Represents the ephemeral, unsent text content associated with a specific chat session. Maintained independently per session and auto-persisted.
- **Dashboard**: Represents a collection of pinned visualizations. Attributes include unique identifier, display name, creation timestamp, associated database connection, and ordered collection of pinned charts.
- **Pinned Chart**: Represents a SQL query result visualized as a chart on a dashboard. Attributes include unique identifier, reference to the source SQL message, selected chart type, query configuration, and visual layout settings.
- **Dashboard Input**: Represents an interactive global filter control on a dashboard. Attributes include unique identifier, target database field, input type (dropdown or time/date), current filter value, and scope (applied to all compatible charts on the dashboard).

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Users can rename a chat session in under 5 seconds, and the new name is visible immediately and persists across application restarts.
- **SC-002**: Users can delete a chat session in under 5 seconds (including confirmation), and the session is hidden from the list immediately without data loss.
- **SC-003**: Users can copy any chat message content to the clipboard in a single action, and the pasted content matches the original exactly (verified by text comparison).
- **SC-004**: Users can switch between 5 or more chat sessions, each with unique draft content, and all drafts are preserved correctly after switching and across application restarts.
- **SC-005**: Users can pin a SQL query to a dashboard in under 30 seconds, and the resulting chart renders correctly within 3 seconds of dashboard load.
- **SC-006**: Dashboards support at least 7 distinct chart types (bar, line, area, pie, table, metric/card, scatter), and users can change chart types after pinning.
- **SC-007**: Users can create a new dashboard, pin multiple charts to it, and the dashboard layout persists across sessions.
- **SC-008**: When smart input extraction is used, the LLM identifies candidate input fields within 5 seconds for queries with up to 10 columns, and users can configure at least 2 input types (dropdown and time/date).
- **SC-009**: Dashboard input controls correctly filter all compatible chart data with 100% accuracy for valid inputs, and the system handles invalid or empty inputs gracefully (showing all data or a clear empty state). Charts without the target field remain unfiltered.
- **SC-010**: The system gracefully handles LLM unavailability during input extraction by completing the pin operation without inputs and displaying a user-friendly notification within 2 seconds.

### Accessibility Requirements

- **A11Y-001**: All interactive elements (rename, delete, copy, pin, chart type switch) MUST be keyboard-navigable without mouse interaction.
- **A11Y-002**: All modal dialogs (delete confirmation, pin chart, LLM suggestion review) MUST trap focus and support Escape to close.
- **A11Y-003**: Screen reader announcements MUST be provided for: session rename completion, session deletion, message copy confirmation, and LLM extraction status.
- **A11Y-004**: Chart visualizations MUST provide accessible data table alternatives or ARIA descriptions for screen reader users.
- **A11Y-005**: Color MUST NOT be the sole means of conveying information (e.g., chart type differentiation, error states).
- **A11Y-006**: The application MUST respect `prefers-reduced-motion` for auto-refresh animations and layout transitions.
- **A11Y-007**: Focus indicators MUST meet WCAG 2.2 visible focus requirements (minimum 2px outline, 3:1 contrast ratio).

## Assumptions

- Users have a single application instance and dashboards are local to that instance (no multi-user dashboard sharing in v1).
- The existing chat page already supports sending messages, receiving responses, and displaying session lists (per spec 012-optimize-ui-storage).
- SQL queries eligible for pinning are those executed by the assistant and displayed in chat messages; ad-hoc user queries without execution results are not pin-able.
- The system already has access to an LLM service for smart input extraction (building on spec 010-llm-support).
- Dashboards are scoped per database connection group, similar to chat sessions.
- Chart rendering uses a suitable visualization library capable of handling the agreed chart types.
- Mobile support and localization are out of scope for this version; dashboard and chat enhancements target desktop usage.
- Data retention for soft-deleted sessions follows the policy established in spec 012-optimize-ui-storage (retained indefinitely in v1).
- Pinned charts re-execute their SQL query on each dashboard load or refresh rather than caching static snapshots, ensuring data freshness.
