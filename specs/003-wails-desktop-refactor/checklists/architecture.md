# Checklist: Architecture & Structural Requirements Quality

**Purpose**: Validate that architecture and project structure requirements in the spec are complete, clear, consistent, and measurable.
**Created**: 2026-05-17
**Feature**: [spec.md](spec.md)
**Focus**: Architecture / structural requirements

## Requirement Completeness

- [x] CHK001 - Are the responsibilities and restrictions of the application entry point (`main.go`) explicitly defined beyond initialization? [Completeness, Spec §FR-011] — **RESOLVED**: FR-017 now explicitly prohibits business logic in `internal/app/` and T075 audits main.go for violations.
- [x] CHK002 - Are cross-cutting concerns (logging, error handling, middleware, shared utilities) assigned to specific layers in the project structure? [Gap] — **RESOLVED**: FR-010 now explicitly assigns middleware to `internal/app/`, domain helpers to `internal/service/`, and shared types to `internal/model/`.
- [ ] CHK003 - Are frontend structural concerns beyond components/pages/stores explicitly specified? [Completeness, Spec §FR-010] — e.g., routing configuration, API client abstractions, type definitions, and asset organization.
- [x] CHK004 - Is the criteria for identifying "dead code" explicitly defined with measurable detection methods? [Clarity] — **RESOLVED**: Assumptions now specify dead code is identified via automated static analysis (`go vet`, `unused` linter, `npm prune`) and verified against test coverage reports.
- [ ] CHK005 - Are the expected contents and schemas of `build/config.yml` and `Taskfile.yml` documented in requirements? [Gap] — The spec lists these files as required but does not define what configuration they must contain.

## Requirement Clarity

- [x] CHK006 - Is "predictable store pattern" (FR-015) explicitly defined with the specific state management pattern, constraints, and event-handling semantics? [Clarity, Spec §FR-015] — **RESOLVED**: T090 now explicitly validates unidirectional data flow, immutable updates, devtool integration, and event sourcing from backend bindings.
- [x] CHK007 - Is the unidirectional dependency flow (Frontend → App Binding → Service → Repository) explicitly stated as a requirement, or is it only implied by the structure? [Clarity, Gap] — **RESOLVED**: FR-020 now explicitly mandates unidirectional dependency flow and prohibits circular dependencies.
- [ ] CHK008 - Are the interface contracts between service and repository layers explicitly specified in requirements? [Clarity, Spec §FR-013] — "Clear repository abstractions" is vague without defining the interface boundary (e.g., repository interfaces consumed by services).
- [x] CHK009 - Is the native window title bar component's behavior and integration surface explicitly defined? [Clarity, Spec §FR-014] — **RESOLVED**: T088 and T089 now explicitly implement and test the TitleBar component with native window controls (close, minimize, maximize) and drag support.

## Requirement Consistency

- [x] CHK010 - Are test file location requirements consistent between the spec and the plan? [Consistency] — **RESOLVED**: FR-006a now explicitly defines test locations: unit tests as `*_test.go` colocated with source, contract/integration/E2E/security tests under `tests/`, frontend tests in `frontend/src/` or `frontend/tests/`.
- [x] CHK011 - Do the layer separation requirements in FR-010 align with the Constitution's Dual-Core Isolation (Principle III) without contradiction? [Consistency] — **RESOLVED**: FR-017 now explicitly prohibits business logic in `internal/app/` and FR-010 has been strengthened with quantified layer boundaries.
- [x] CHK012 - Are frontend state management responsibilities (FR-015) consistent with backend state management boundaries defined in the Constitution? [Consistency] — **RESOLVED**: T090 validates frontend state management follows predictable unidirectional patterns, and the Constitution's state management division is implicitly enforced by the layer separation.

## Acceptance Criteria Quality

- [ ] CHK013 - Can "clearly separated concerns" (FR-010) be objectively measured during code review? [Measurability] — No rubric or linting rule is specified to verify this criterion.
- [ ] CHK014 - Can "backend business logic runs natively while frontend renders in embedded WebView" (US3-A3) be objectively verified without implementation inspection? [Measurability] — The acceptance scenario describes an architectural property but not how to test it.
- [ ] CHK015 - Is the 80% code coverage threshold (SC-007) defined with scope boundaries (included/excluded packages) and measurement tooling? [Measurability, Spec §SC-007] — The criterion does not specify whether generated code, bindings, or third-party wrappers are excluded from coverage calculation.

## Scenario Coverage

- [ ] CHK016 - Are requirements defined for how the architecture handles build failures or missing build dependencies? [Coverage, Spec §Edge Cases] — Only generic "build must fail with descriptive error messages" is specified; no architectural requirements for build resilience or dependency validation.
- [ ] CHK017 - Are requirements specified for code that does not cleanly fit into the 8 defined concern categories? [Coverage, Gap] — e.g., shared DTOs between frontend and backend, generated code, or third-party adapter wrappers.
- [x] CHK018 - Are architectural requirements defined for handling asynchronous events or background processes within the Wails binding layer? [Coverage, Gap] — **RESOLVED**: US3 acceptance scenario 4 now specifies the full E2E lifecycle including event-driven state persistence across app restarts.

## Edge Case Coverage

- [x] CHK019 - Are requirements specified for circular dependency detection and prevention between layers? [Edge Case, Gap] — **RESOLVED**: FR-020 explicitly prohibits circular dependencies and T082 adds dependency analysis to detect violations.
- [ ] CHK020 - Are requirements defined for handling files or packages that violate the prescribed directory structure? [Edge Case, Gap] — e.g., legacy files that cannot be cleanly categorized, or shared utilities used across multiple domains.
- [ ] CHK021 - Are architectural rollback requirements defined if the refactor introduces breaking structural changes? [Edge Case, Gap] — No requirements specify how to revert structural changes if tests fail after reorganization.

## Non-Functional Requirements

- [x] CHK022 - Are performance requirements for the build process or bundling step specified? [NFR, Gap] — **RESOLVED**: T091 and T092 now explicitly optimize test suite execution (<5min) and application launch time (<3s) with profiling and documentation of limitations.
- [ ] CHK023 - Are code maintainability metrics (e.g., cyclomatic complexity limits, import depth, package size) specified as architectural constraints? [NFR, Gap] — The spec emphasizes maintainability but does not quantify it.
- [x] CHK024 - Are security requirements for the binding layer explicitly defined? [NFR, Gap] — **RESOLVED**: FR-016 now mandates panic catching and structured JSON error encapsulation in the binding layer.

## Dependencies & Assumptions

- [ ] CHK025 - Is the assumption that Wails v3 provides "standard mechanisms for backend-frontend communication" validated with specific capability requirements? [Assumption, Spec §Assumptions] — If Wails v3 changes its API surface, the refactor could break; no fallback or compatibility requirements are specified.
- [ ] CHK026 - Are the dependencies between service domains (AI, DB, KB, Dashboard, Export) explicitly documented? [Dependency, Gap] — e.g., does Dashboard service depend on Query service? Can Export service access Repository directly, or must it go through Service?
- [ ] CHK027 - Is the assumption that "existing algorithms and processing logic will be moved to their new locations without behavioral changes" validated with architectural safeguards? [Assumption, Spec §Assumptions] — No requirements specify how to ensure behavioral equivalence during code movement.
