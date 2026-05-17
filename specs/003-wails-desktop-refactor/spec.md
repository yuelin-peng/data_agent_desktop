# Feature Specification: Wails Desktop Application Refactor

**Feature Branch**: `003-wails-desktop-refactor`  
**Created**: 2026-05-17  
**Status**: Draft  
**Input**: User description: "Refactor the Entire Project: Architecture Overview - Desktop application running in native window using Go 1.26 backend, React + TypeScript frontend, Wails v3 shell. Specific project structure required. Preserve existing functionality, preserve existing tests, comprehensive test coverage, all tests must pass."

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Maintain All Existing Functionality (Priority: P1)

As an existing user of the DataAgent Desktop application, I want all current features to continue working after the architectural refactor so that my workflows remain uninterrupted and no data or capabilities are lost.

**Why this priority**: Preserving existing functionality is the foundational requirement of any refactor. Without this guarantee, the refactor introduces risk rather than value. All downstream features depend on the current capabilities remaining intact.

**Independent Test**: Can be fully tested by executing the full existing test suite and verifying that all contract tests, integration tests, security tests, and end-to-end tests continue to pass without modification to test logic.

**Acceptance Scenarios**:

1. **Given** the application has been refactored to the new architecture, **When** the full test suite runs, **Then** 100% of previously passing tests continue to pass with identical assertions and expectations.
2. **Given** the application provides SQL generation, database connectivity, security auditing, dashboard management, and export capabilities, **When** users interact with these features, **Then** the behavior and outputs match the pre-refactor experience exactly.

---

### User Story 2 - Comprehensive Test Coverage (Priority: P1)

As a developer and quality assurance engineer, I want every function in the codebase to have unit or integration tests covering normal, edge, and abnormal cases so that the application is robust against regressions and unexpected inputs.

**Why this priority**: Comprehensive test coverage is the safety net that makes future development sustainable. Without it, the refactor cannot be validated, and subsequent changes will introduce undetected bugs.

**Independent Test**: Can be fully tested by running coverage analysis tools and verifying that every exported function and significant internal function has corresponding test cases covering the three required case types.

**Acceptance Scenarios**:

1. **Given** the codebase contains business logic functions, **When** test coverage is analyzed, **Then** every function has at least one test covering its normal expected input and output.
2. **Given** the codebase handles user inputs and external data, **When** test coverage is analyzed, **Then** every function has tests covering edge cases such as empty inputs, boundary values, maximum lengths, and null/nil states.
3. **Given** the codebase interacts with external systems and user inputs, **When** test coverage is analyzed, **Then** every function has tests covering abnormal cases such as invalid inputs, network failures, timeout scenarios, and permission errors.
4. **Given** a test suite with comprehensive coverage, **When** tests are executed, **Then** the entire suite completes successfully with no failures or skips.

---

### User Story 3 - Desktop-Native Architecture (Priority: P2)

As a user of the DataAgent Desktop application, I want the application to run as a native desktop window with a clear separation between backend business logic and frontend user interface so that the application feels responsive, integrates with my operating system, and follows desktop application conventions.

**Why this priority**: While the application already functions as a desktop app, the architectural refactor ensures long-term maintainability by establishing clear boundaries between layers. This enables independent evolution of the UI and backend services.

**Independent Test**: Can be fully tested by launching the application and verifying it opens as a native window, the frontend renders correctly in the embedded WebView, and frontend actions trigger backend responses through the bridge.

**Acceptance Scenarios**:

1. **Given** the application is built and launched, **When** the process starts, **Then** a native desktop window opens with the React-based user interface rendered inside.
2. **Given** the user interacts with UI elements (buttons, forms, navigation), **When** actions require backend processing, **Then** the frontend communicates with the Go backend through the bridge and receives responses.
3. **Given** the application is running, **When** examining the process structure, **Then** the backend business logic runs natively while the frontend renders in an embedded WebView component.
4. **Given** the application is fully operational, **When** a user performs the complete lifecycle (Connect DB → Ask Question → Generate Chart → Drag Layout → Restart App), **Then** all steps complete successfully and the dashboard state persists after restart.

---

### User Story 4 - Organized Project Structure (Priority: P2)

As a developer maintaining the DataAgent Desktop application, I want the codebase to follow a well-defined project structure with clear separation of concerns so that I can locate code, understand responsibilities, and onboard new team members efficiently.

**Why this priority**: A well-organized project structure reduces cognitive load, prevents accidental coupling between unrelated components, and makes the codebase approachable for new contributors.

**Independent Test**: Can be fully tested by inspecting the directory structure and verifying that every file resides in its designated location according to the architecture specification.

**Acceptance Scenarios**:

1. **Given** the project repository is examined, **When** viewing the top-level structure, **Then** the entry point, build configuration, task runner, internal packages, frontend source, scripts, and tests are organized according to the specified layout.
2. **Given** the internal directory is examined, **When** viewing subdirectories, **Then** business logic is separated into service domains (AI, database, knowledge base, dashboard, export), persistence lives in repository, safety checks live in auditor, data structures live in model, and framework bindings live in app.
3. **Given** the frontend directory is examined, **When** viewing subdirectories, **Then** the React application has clear separation between entry points, layout components, reusable UI components, page-level screens, and state management.

---

### Edge Cases

- What happens when a test from the existing suite fails after the refactor? The failing test must be investigated, and either the implementation corrected or the test updated only if the original behavior was incorrect.
- What happens when a function has no clear edge cases? The test suite must still include at least one normal case and one abnormal case (e.g., unexpected input type or nil pointer).
- What happens when the application launches with corrupted or missing user data files? The application may start with default settings; backward data compatibility is not required for this refactor.
- What happens when the build process encounters missing dependencies or configuration? The build must fail with descriptive error messages indicating exactly what is missing.
- What happens when a new function is added during the refactor? It must be accompanied by tests covering normal, edge, and abnormal cases before being merged.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The application MUST preserve all existing functionality including SQL generation, database connectivity, security auditing, dashboard management, knowledge base operations, and export capabilities.
- **FR-002**: All existing tests MUST remain intact and continue to pass after the refactor without modification to test assertions or expected behavior.
- **FR-003**: Every function in the codebase MUST have corresponding unit or integration tests covering normal expected operation.
- **FR-004**: Every function in the codebase MUST have corresponding tests covering edge cases such as empty inputs, boundary values, maximum limits, and nil/null states.
- **FR-005**: Every function in the codebase MUST have corresponding tests covering abnormal cases such as invalid inputs, resource failures, timeout conditions, and permission errors.
- **FR-006**: The entire test suite MUST execute successfully with zero failures after the refactor is complete.
- **FR-006a**: New Go unit tests MUST be colocated with source files as `*_test.go` within the same package. Contract, integration, E2E, and security tests MUST reside under the `tests/` directory at the repository root. Frontend tests MUST reside in `frontend/src/` alongside components or in `frontend/tests/`.
- **FR-007**: The application MUST run as a native desktop window using a backend-for-frontend architecture where business logic runs natively and the user interface renders in an embedded WebView.
- **FR-008**: The backend MUST handle business logic, database connectivity, AI orchestration, file storage, and security auditing independently of the frontend presentation layer.
- **FR-009**: The frontend MUST provide the user interface including query input, data visualization, charts, dashboards, and settings management.
- **FR-010**: The project structure MUST organize code into clearly separated concerns with enforceable layer boundaries:
  - `internal/app/`: Wails binding methods only (no business logic)
  - `internal/service/<domain>/`: Pure business logic by domain (AI, DB, KB, Dashboard, Export)
  - `internal/repository/`: Data persistence and file-based storage only
  - `internal/auditor/`: SQL safety auditing only
  - `internal/model/`: Shared DTOs, entities, and error types only
  - `frontend/src/components/`: Reusable UI components only
  - `frontend/src/pages/`: Screen-level page components only
  - `frontend/src/stores/`: State management logic only
  - `internal/app/`: Request-level middleware and binding-specific logging only
  - `internal/service/<domain>/`: Domain-specific logging, metrics, and shared helpers
  - `internal/model/`: Shared DTOs, entities, error types, and cross-package type definitions
  - Cross-cutting utilities MUST reside in the layer that owns them or in `internal/model/` for shared types.
- **FR-011**: The application entry point MUST initialize the desktop shell, configure services, and launch the main application window. The entry point MUST NOT contain business logic, SQL execution, direct database access, or complex data transformations.
- **FR-012**: Business services MUST be organized by domain: AI services for SQL generation and external protocol adapters, database services for connectors and query execution, knowledge base services for data classification and indexing, dashboard services for layout and widget management, and export services for document and image generation.
- **FR-013**: Data persistence MUST use file-based storage for configuration, user data, and application state, with clear repository abstractions separating storage concerns from business logic.
- **FR-014**: The frontend MUST include a native window title bar component that integrates with the desktop shell's window controls.
- **FR-015**: State management in the frontend MUST use a predictable store pattern that enables components to share data and respond to backend events consistently.
- **FR-016**: The Go backend MUST catch all panics within Wails binding methods (`internal/app/`) and encapsulate them into a structured JSON error format: `{code: int, message: string, detail: string}`. The frontend MUST receive only structured errors and translate them into business-friendly messages.
- **FR-017**: The `internal/app/` binding layer MUST NOT contain business logic, SQL execution, direct database access, or complex data transformations. All binding methods MUST delegate to `internal/service/` domain services. No business logic leakage into the binding layer is permitted.
- **FR-018**: The system MUST provide a Mock LLM mode that returns fixed responses for testing AI parsing and execution logic without requiring live cloud API calls. The Mock LLM MUST be maintained alongside production drivers; regressions in Mock mode are release blockers.
- **FR-019**: The system MUST provide a Mock DB driver (`internal/service/db/mock_driver.go`) for testing UI rendering performance under large data result sets without requiring live database connections. The Mock DB driver MUST be maintained alongside production database drivers.
- **FR-020**: Dependencies MUST flow unidirectionally: Frontend → App Binding → Service → Repository. Circular dependencies between layers are strictly prohibited. The `internal/app/` layer MUST NOT import `internal/repository/` directly.
- **FR-020a**: The project MUST include an automated check (CI pipeline, pre-commit hook, or architecture test) that enforces unidirectional dependency flow and detects business logic leakage into `internal/app/`.
- **FR-021**: By default, the SQL Auditor (`internal/auditor/`) MUST block all write operations (UPDATE, DELETE, DROP, INSERT, ALTER, TRUNCATE) and permit only SELECT queries. Any non-SELECT command MUST be intercepted before execution unless the connection is explicitly configured with elevated privileges.
- **FR-021a**: Security injection tests MUST execute on every CI run and MUST maintain a 100% pass rate. Any failure in the security test suite is a release blocker.
- **FR-022**: The application MUST detect when database connections use elevated privileges beyond read-only and display a warning to the user. Users MUST be encouraged to connect using restricted read-only credentials.

### Key Entities *(include if feature involves data)*

- **Application Configuration**: Represents desktop application settings including window dimensions, theme preferences, and startup behavior. Persisted locally and loaded on application launch.
- **Database Connection Profile**: Represents a configured database endpoint including connection string, credentials, driver type, and connection pool settings. Managed through the backend and exposed to the frontend via the bridge.
- **Generated Query**: Represents a natural-language-to-SQL translation including the original question, generated SQL statement, execution results, and metadata. Created by AI services and displayed in the frontend chat interface.
- **Dashboard**: Represents a named workspace containing an organized collection of widgets with layout information. Persisted across sessions and managed by the dashboard service.
- **Widget**: Represents a visual data component on a dashboard including its data source, visualization type, position, and dimensions. Rendered in the frontend and populated by backend query results.
- **Audit Log**: Represents a record of security-relevant events including SQL query safety checks, access attempts, and configuration changes. Generated by the auditor and stored in the repository.
- **Knowledge Document**: Represents an indexed piece of business knowledge including text content, classification tags, and relationship mappings. Processed by knowledge base services for context augmentation.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 100% of existing tests pass without modification to test logic or expected outcomes after the architectural refactor.
- **SC-002**: Every exported or significant internal function has measurable test coverage for normal, edge, and abnormal cases (verified by coverage tooling and test inventory).
- **SC-005**: The full test suite completes execution in under 5 minutes on standard development hardware.
- **SC-006**: The application launches as a native desktop window within 3 seconds of execution on supported platforms.
- **SC-007**: Code coverage reporting shows a minimum of 80% overall coverage across all backend service domains, repository layers, and frontend utility functions.

## Clarifications

### Session 2026-05-17

- **Q**: What categories of "unused parts" should be targeted for deletion during this refactor? → **A**: Dead code and unused dependencies only — Remove unreferenced functions, unreachable code branches, and unused third-party libraries. All features, tests, and documentation remain intact.
- **Q**: What minimum overall code coverage percentage should be achieved for the test suite to be considered comprehensive? → **A**: 80% minimum overall coverage across all backend service domains, repository layers, and frontend utility functions.
- **Q**: What is the maximum acceptable performance regression for existing operations compared to pre-refactor baselines? → **A**: No specific performance regression limit — focus is purely on structure, functionality preservation, and test coverage.
- **Q**: If the refactor changes file paths or storage structure, how should existing user data be handled? → **A**: No need to consider data compatibility — backward data migration and legacy format support are not required.
- **Q**: Are there any existing features, platforms, database connectors, or capabilities that should be explicitly removed rather than preserved during this refactor? → **A**: Preserve all current features — no features, platforms, or connectors are dropped; everything existing is preserved and refactored into the new structure.

## Assumptions

- The existing codebase already implements the core features (SQL generation, database connectivity, dashboards, exports) and these features are working correctly in the current architecture.
- The refactor is primarily structural and organizational rather than a rewrite of business logic; existing algorithms and processing logic will be moved to their new locations without behavioral changes.
- Test frameworks and tooling currently in use will continue to be used after the refactor; no changes to testing infrastructure are required.
- The target platforms remain Windows 10/11 and macOS Ventura or newer, consistent with the existing application.
- Developers performing the refactor have access to all existing tests and can run them locally to verify correctness during the restructuring process.
- The desktop shell framework provides standard mechanisms for backend-frontend communication, window management, and asset serving that do not require custom protocol development.
- Dead code removal is limited to unreferenced functions, unreachable branches, and unused third-party libraries. No existing features, tests, or documentation will be removed.
- Dead code is identified via automated static analysis (e.g., `go vet`, `unused` linter, `npm prune`) and verified against test coverage reports. Manual review is used only when static analysis produces ambiguous results.
- Performance regression for existing operations is not a constraint for this refactor; the focus is on structural correctness, functionality preservation, and test coverage rather than optimizing execution speed.
- Backward data compatibility is not required; the refactor does not need to support migration of existing user data, dashboards, or settings from previous versions.
- All existing features, platforms, and database connectors are in scope for preservation; no existing capabilities will be dropped during the refactor.
