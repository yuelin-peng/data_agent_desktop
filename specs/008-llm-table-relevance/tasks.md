# Tasks: LLM-Powered Table Relevance Filtering

**Input**: Design documents from `/specs/008-llm-table-relevance/`  
**Prerequisites**: plan.md, spec.md, data-model.md, research.md  

**Tests**: Integration tests included per constitution requirements (Principle IV). MockLLM tests included for deterministic validation.

**Organization**: Tasks grouped by user story to enable independent implementation and testing.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (US1, US2, US3)
- Include exact file paths in descriptions

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Extend existing configuration to support relevance assessment

- [x] T001 [P] Add `RelevanceConfig` struct to `DiscoveryConfig` in `internal/service/text2sql/config.go`
- [x] T002 [P] Update `DefaultConfig()` with relevance settings (enabled: true, timeout: 10s, maxTables: 50, bypass: 5) in `internal/service/text2sql/config.go`

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure that MUST be complete before ANY user story can be implemented

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [x] T003 [P] Create `RelevanceCache` with exact-match lookup and schema-hash invalidation in `internal/service/text2sql/relevance_cache.go`
- [x] T004 [P] Create `RelevancePrompt` builder with JSON response schema in `internal/service/text2sql/relevance_prompt.go`
- [x] T005 [P] Create `RelevanceAssessor` struct with `LLMGeneratorInterface` dependency in `internal/service/text2sql/relevance_assessor.go`
- [x] T006 Add relevance assessment prompt template to `internal/service/text2sql/internal/prompt/templates.go` (implemented in `relevance_prompt.go`)

**Checkpoint**: Foundation ready — cache, prompt builder, and assessor structure exist. User story implementation can now begin.

---

## Phase 3: User Story 1 - Accurate Table Selection (Priority: P1) 🎯 MVP

**Goal**: Use LLM to identify only tables relevant to the user's question, filtering out irrelevant tables from the SQL generation context.

**Independent Test**: Connect to a database with 20+ tables. Ask "show me all orders from last month" and verify the generated SQL only references tables related to orders, customers, and dates — not unrelated tables like inventory or audit logs.

### Implementation for User Story 1

- [x] T007 [P] [US1] Implement cache lookup with `"{schemaHash}:{question}"` key in `internal/service/text2sql/relevance_cache.go`
- [x] T008 [P] [US1] Implement cache store with topology-change invalidation in `internal/service/text2sql/relevance_cache.go`
- [x] T009 [US1] Implement `AssessRelevance()` LLM call with timeout context in `internal/service/text2sql/relevance_assessor.go` (depends on T005, T006)
- [x] T010 [US1] Implement JSON response parsing for `relevant_tables` array in `internal/service/text2sql/relevance_assessor.go` (depends on T009)
- [x] T011 [US1] Implement table name validation against topology graph (discard hallucinations; fallback to all tables if zero valid names remain) in `internal/service/text2sql/relevance_assessor.go` (depends on T010)
- [x] T012 [US1] Implement bypass logic: skip relevance assessment when `< 5` tables exist in `internal/service/text2sql/discovery_engine.go`
- [x] T013 [US1] Implement keyword pre-filtering: pass top 50 keyword-matched candidates to LLM in `internal/service/text2sql/discovery_engine.go`
- [x] T014 [US1] Integrate `RelevanceAssessor` into `DiscoveryEngine.Discover()` two-pass flow in `internal/service/text2sql/discovery_engine.go` (depends on T007, T011, T012, T013)

**Checkpoint**: At this point, User Story 1 should be fully functional and testable independently. The system should use LLM to filter tables for databases with 5+ tables.

---

## Phase 4: User Story 2 - Graceful Degradation on Failure (Priority: P2)

**Goal**: Ensure the system never fails a user query due to LLM relevance assessment failure, timeout, or invalid response.

**Independent Test**: Disconnect the LLM service or simulate a timeout. Ask any question and verify the system still generates SQL by including all tables, albeit with potentially reduced accuracy.

### Implementation for User Story 2

- [x] T015 [P] [US2] Implement configurable timeout handling with `context.WithTimeout` in `internal/service/text2sql/relevance_assessor.go`
- [x] T016 [P] [US2] Implement fallback to keyword discovery results when LLM times out in `internal/service/text2sql/discovery_engine.go`
- [x] T017 [P] [US2] Implement fallback to all tables when LLM returns empty or invalid result in `internal/service/text2sql/discovery_engine.go`
- [x] T018 [US2] Implement unparseable response handling (non-JSON, missing fields) in `internal/service/text2sql/relevance_assessor.go`
- [x] T019 [US2] Implement LLM error detection (`ErrLLMUnavailable`, connection errors) and fallback in `internal/service/text2sql/relevance_assessor.go`

**Checkpoint**: At this point, User Stories 1 AND 2 should both work independently. US2 can be tested by breaking the LLM connection.

---

## Phase 5: User Story 3 - Transparency and Observability (Priority: P3)

**Goal**: Users and developers can see which tables were selected and filtered out for debugging and trust.

**Independent Test**: Ask a question and inspect the system logs or debug output. Verify that the set of selected tables and the set of filtered tables are both recorded. Verify the UI shows selected tables.

### Implementation for User Story 3

- [x] T021 [P] [US3] Add `LogRelevanceAssessment()` method to `AuditLogger` in `internal/service/text2sql/audit_logger.go`
- [x] T022 [P] [US3] Emit selected tables via `StreamManager.EmitTables()` in `internal/service/text2sql/pipeline.go` (already emitted by existing pipeline)
- [x] T023 [US3] Add filtered-out tables and match scores to observability logs in `internal/service/text2sql/relevance_assessor.go`
- [x] T024 [US3] Add assessment duration metrics to logs in `internal/service/text2sql/relevance_assessor.go`
- [x] T025 [US3] Extend frontend query response component to display selected tables in `frontend/src/components/query/` (TableTags component already displays tables; enhanced in ConnectionSettings)
- [x] T026 [P] Expose relevance config (enabled, timeout) in connection settings UI in `frontend/src/components/connection/ConnectionSettings.tsx`
- [x] T027 Add config validation for `RelevanceConfig` bounds in `internal/service/text2sql/config.go`
- [x] T028 [P] Add MockLLM unit test for relevance assessment with fixed JSON responses in `internal/service/text2sql/relevance_assessor_test.go`
- [x] T029 [P] Add integration test with testcontainers for end-to-end discovery with relevance filtering in `tests/integration/discovery_integration_test.go`
- [x] T030 Update `AGENTS.md` plan reference to `specs/008-llm-table-relevance/plan.md`
- [x] T031 Create quickstart validation guide in `specs/008-llm-table-relevance/quickstart.md`

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies — extends existing config
- **Foundational (Phase 2)**: Depends on Setup completion — BLOCKS all user stories
- **User Stories (Phase 3–5)**: All depend on Foundational phase completion
  - User stories can proceed in parallel (if staffed)
  - Or sequentially in priority order (P1 → P2 → P3)
- **Polish (Phase 6)**: Depends on all desired user stories being complete

### User Story Dependencies

- **User Story 1 (P1)**: Can start after Foundational (Phase 2) — No dependencies on other stories
- **User Story 2 (P2)**: Can start after Foundational (Phase 2) — Extends US1 with fallback behavior; independently testable by breaking LLM
- **User Story 3 (P3)**: Can start after Foundational (Phase 2) — Adds observability on top of US1/US2; independently testable

### Within Each User Story

- Models/cache before assessor logic
- Assessor logic before integration into DiscoveryEngine
- Core implementation before observability/logging
- Story complete before moving to next priority

### Parallel Opportunities

- All Setup tasks (T001, T002) can run in parallel
- All Foundational tasks (T003–T006) can run in parallel
- Once Foundational is done:
  - T007 and T008 (cache ops) can run in parallel
  - T015–T020 (fallback behaviors) can run in parallel with each other
  - T021 and T022 (logging/emit) can run in parallel
- Different user stories can be worked on in parallel by different team members

---

## Parallel Example: User Story 1

```bash
# Launch cache tasks together:
Task: "Implement cache lookup with schema hash key"
Task: "Implement cache store with topology-change invalidation"

# Launch fallback tasks together (US2):
Task: "Implement timeout handling with context"
Task: "Implement fallback to keyword discovery results"
Task: "Implement fallback to all tables on empty/invalid result"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup (T001–T002)
2. Complete Phase 2: Foundational (T003–T006) — CRITICAL
3. Complete Phase 3: User Story 1 (T007–T014)
4. **STOP and VALIDATE**: Test with MockLLM and real database (20+ tables)
5. Deploy/demo if ready

### Incremental Delivery

1. Complete Setup + Foundational → Foundation ready
2. Add User Story 1 → Test independently → Deploy/Demo (MVP!)
3. Add User Story 2 → Test independently (break LLM connection) → Deploy/Demo
4. Add User Story 3 → Test independently (check logs and UI) → Deploy/Demo
5. Each story adds value without breaking previous stories

### Parallel Team Strategy

With multiple developers:

1. Team completes Setup + Foundational together
2. Once Foundational is done:
   - Developer A: User Story 1 (accurate selection)
   - Developer B: User Story 2 (fallback behaviors) — can start in parallel
   - Developer C: User Story 3 (frontend transparency) — can start after T014 is drafted
3. Stories complete and integrate independently

---

## Notes

- [P] tasks = different files, no dependencies
- [Story] label maps task to specific user story for traceability
- Each user story should be independently completable and testable
- Verify MockLLM tests pass before integration testing
- Commit after each task or logical group
- Stop at any checkpoint to validate story independently
- Avoid: vague tasks, same file conflicts, cross-story dependencies that break independence
