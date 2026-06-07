# Tasks: Fix Free LLM Authentication Error Handling

**Input**: Design documents from `specs/016-fix-free-llm-auth/`  
**Prerequisites**: plan.md, spec.md, data-model.md, contracts/, research.md, quickstart.md

**Tests**: Not explicitly requested. Manual validation via quickstart.md scenarios.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

---

## Phase 1: Setup (Registry & Model Updates)

**Purpose**: Add `api_key_url` support to the pre-configured model registry and data model

- [x] T001 [P] Add `api_key_url` field to all free-tier entries in `internal/service/llm/registry_data.json`
- [x] T002 [P] Update `ModelConfiguration` entity in `internal/model/entity.go` to add `APIKeyURL string` field
- [x] T003 [P] Update `ModelConfigDTO` in `internal/app/model.go` to include `APIKeyURL` in JSON response
- [x] T004 Update `initializePreconfiguredModels` in `internal/app/app.go` to sync `APIKeyURL` from registry on startup

---

## Phase 2: Foundational (Error Infrastructure)

**Purpose**: Core error classification types and lookup tables that ALL user stories depend on

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [x] T005 [P] Create `AuthErrorClassification` enum in `internal/service/llm/error_types.go`
- [x] T006 [P] Create `LLMAuthError` struct in `internal/service/llm/error_types.go`
- [x] T007 Create `ProviderErrorMapping` lookup table in `internal/service/llm/error_classifier.go`
- [x] T008 [P] Define error code constants (4601-4604) in `internal/app/errors.go` (or existing error constants file)
- [x] T009 [P] Add structured error helper `NewLLMAuthError(code, message, detail)` in `internal/service/llm/error_types.go`

**Checkpoint**: Foundation ready - auth error types, codes, and mappings are available

---

## Phase 3: User Story 1 - Prevent LLM Calls with Missing API Keys (Priority: P1) 🎯 MVP

**Goal**: Block LLM requests when API key is missing or invalid, before any HTTP call is made

**Independent Test**: Select a free model, remove its API key, send a chat message → should see "This model requires an API key..." and no HTTP request sent

### Implementation for User Story 1

- [x] T010 [P] [US1] Create `AuthValidator` interface in `internal/service/llm/auth_validator.go`
- [x] T011 [US1] Implement keyring presence check in `AuthValidator.Validate()` in `internal/service/llm/auth_validator.go`
- [x] T012 [US1] Implement lightweight provider ping in `AuthValidator.Validate()` in `internal/service/llm/auth_validator.go`
- [x] T013 [US1] Handle network timeout gracefully in auth validator (skip ping, proceed to actual call)
- [x] T014 [US1] Integrate `AuthValidator` into `Client.SendChat()` in `internal/service/llm/client.go`
- [x] T015 [US1] Update chat bindings in `internal/app/chat.go` to transport pre-structured LLMAuthError (code 4601) from service layer to frontend without modification
- [x] T016 [P] [US1] Display missing-key error in chat UI (`frontend/src/pages/ChatPage.tsx` or message list)
- [x] T017 [P] [US1] Display missing-key error in text2sql results panel (`frontend/src/components/text2sql/QueryResults.tsx` or equivalent)
- [x] T018 [P] [US1] Display missing-key error in dashboard chart widgets (`frontend/src/components/dashboard/DashboardCanvas.tsx` or equivalent)

**Checkpoint**: User Story 1 complete — missing/invalid keys are blocked before HTTP requests with user-friendly messages

---

## Phase 4: User Story 2 - Actionable Error Messages for Auth Failures (Priority: P2)

**Goal**: Classify provider HTTP errors into actionable categories instead of surfacing raw technical errors

**Independent Test**: Configure an intentionally wrong API key, send chat → should see "Authentication failed..." not "Authentication Fails (governor)"

### Implementation for User Story 2

- [x] T019 [P] [US2] Create `ErrorClassifier` interface in `internal/service/llm/error_classifier.go`
- [x] T020 [US2] Implement HTTP status code classification (401→Invalid, 403→Invalid, 429→RateLimited, 5xx→ProviderError) in `ErrorClassifier`
- [x] T021 [US2] Implement provider-specific string pattern matching (e.g., "Authentication Fails (governor)") in `ErrorClassifier`
- [x] T022 [US2] Integrate `ErrorClassifier` into `Client.SendChat()` error handling path in `internal/service/llm/client.go`
- [x] T023 [US2] Update all LLM binding methods in `internal/app/` to pass through pre-structured LLMAuthError (codes 4602-4604) from service layer; bindings must not create or classify errors
- [x] T024 [P] [US2] Display classified auth errors in chat UI with appropriate message per category
- [x] T025 [P] [US2] Display classified auth errors in text2sql/dashboard UIs with appropriate message per category

**Checkpoint**: User Story 2 complete — raw provider errors are classified and surfaced as actionable messages

---

## Phase 5: User Story 3 - Provider-Specific Guidance in Settings (Priority: P3)

**Goal**: Show contextual API key guidance in the LLM settings panel for free-tier models

**Independent Test**: Open Settings → LLM, select DeepSeek → should see link to DeepSeek's API key page

### Implementation for User Story 3

- [x] T026 [P] [US3] Update frontend `ModelConfigDTO` TypeScript type in `frontend/src/stores/modelStore.ts` (or types file) to include `apiKeyUrl?: string`
- [x] T027 [US3] Add provider guidance component in `frontend/src/components/settings/LLMSettings.tsx` that renders when `classification === 'free'` and `apiKeyUrl` is present
- [x] T028 [US3] Style the guidance note (green badge for "free", link styling for provider URL) in `frontend/src/components/settings/LLMSettings.tsx`
- [x] T029 [US3] Ensure guidance is hidden for paid/local models or when `apiKeyUrl` is empty

**Checkpoint**: User Story 3 complete — settings panel shows contextual API key guidance for free models

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Validation, documentation, and cleanup across all user stories

- [x] T030 [P] Validate all quickstart.md scenarios manually (missing key, invalid key, rate limit, settings guidance)
- [x] T031 [P] Update `AGENTS.md` error code documentation to reference 4600-4699 range for LLM auth
- [x] T032 Add Go unit tests for `AuthValidator` in `internal/service/llm/auth_validator_test.go` (mock keyring + mock HTTP)
- [x] T033 Add Go unit tests for `ErrorClassifier` in `internal/service/llm/error_classifier_test.go`
- [x] T034 Run `go build ./...` and `npm run typecheck` to verify no compilation errors
- [x] T035 Code review: verify no business logic leaked into `internal/app/` binding layer

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies — can start immediately
- **Foundational (Phase 2)**: Depends on Setup completion — BLOCKS all user stories
- **User Stories (Phase 3-5)**: All depend on Foundational phase completion
  - US1, US2, US3 can proceed in parallel after Foundational is done
  - Or sequentially in priority order (P1 → P2 → P3)
- **Polish (Phase 6)**: Depends on all desired user stories being complete

### User Story Dependencies

- **User Story 1 (P1)**: Can start after Foundational — No dependencies on other stories
- **User Story 2 (P2)**: Can start after Foundational — No dependencies on other stories. May integrate with US1's validator but independently testable
- **User Story 3 (P3)**: Can start after Foundational — Frontend-only, depends only on DTO update from Setup phase

### Within Each User Story

- Core service implementation before UI integration
- US1: AuthValidator interface → presence check → ping → Client integration → UI
- US2: ErrorClassifier interface → status mapping → string mapping → Client integration → UI
- US3: Type update → component → styling → conditional rendering

### Parallel Opportunities

- Phase 1 tasks (T001-T004) can run in parallel
- Phase 2 tasks (T005-T009) can run in parallel
- After Foundational: US1, US2, and US3 can be worked on in parallel by different developers
- UI tasks within each story (T016-T018, T024-T025, T027-T029) can run in parallel
- Polish tasks (T030-T035) can mostly run in parallel

---

## Parallel Example: User Story 1

```bash
# After Foundational phase is complete:

# Backend tasks:
Task: "T010 Create AuthValidator interface in internal/service/llm/auth_validator.go"
Task: "T011 Implement keyring presence check in AuthValidator.Validate()"
Task: "T012 Implement lightweight provider ping in AuthValidator.Validate()"
Task: "T013 Handle network timeout gracefully"
Task: "T014 Integrate AuthValidator into Client.SendChat()"
Task: "T015 Update chat bindings to return structured 4601 error"

# Frontend tasks (can run in parallel with backend once T015 is done):
Task: "T016 Display missing-key error in chat UI"
Task: "T017 Display missing-key error in text2sql results panel"
Task: "T018 Display missing-key error in dashboard chart widgets"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup (registry updates)
2. Complete Phase 2: Foundational (error types and codes)
3. Complete Phase 3: User Story 1 (pre-flight validation + missing key blocking)
4. **STOP and VALIDATE**: Test missing-key scenario in chat
5. Deploy/demo if ready

### Incremental Delivery

1. Complete Setup + Foundational → Foundation ready
2. Add User Story 1 → Test missing/invalid key blocking → Deploy/Demo (MVP!)
3. Add User Story 2 → Test error classification → Deploy/Demo
4. Add User Story 3 → Test settings guidance → Deploy/Demo
5. Each story adds value without breaking previous stories

### Parallel Team Strategy

With multiple developers:

1. Team completes Setup + Foundational together
2. Once Foundational is done:
   - Developer A: User Story 1 (backend + frontend)
   - Developer B: User Story 2 (backend + frontend)
   - Developer C: User Story 3 (frontend only)
3. Stories complete and integrate independently
4. Final polish and validation together

---

## Notes

- [P] tasks = different files, no dependencies
- [Story] label maps task to specific user story for traceability
- Each user story should be independently completable and testable
- Commit after each task or logical group
- Stop at any checkpoint to validate story independently
- Avoid: vague tasks, same file conflicts, cross-story dependencies that break independence
- The `AuthValidator` and `ErrorClassifier` are new service-layer components; they must NOT leak into `internal/app/` binding methods
