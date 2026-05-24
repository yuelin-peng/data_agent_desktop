# Tasks: LLM Support

**Input**: Design documents from `/specs/009-llm-support/`  
**Prerequisites**: plan.md (required), spec.md (required for user stories), research.md, data-model.md, contracts/

**Tests**: Tests are included per plan.md integration testing standards.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Create package structure and shared assets

- [x] T001 Create `internal/service/llm/` directory with package files (`client.go`, `local.go`, `registry.go`, `validator.go`)
- [x] T002 Create `internal/service/llm/registry_data.json` with 2-3 pre-configured free endpoints (e.g., OpenAI GPT-3.5 free tier)
- [x] T003 [P] Create `frontend/src/stores/modelStore.ts` scaffold with ModelState interface and basic actions

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core data models and services that MUST be complete before ANY user story can be implemented

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [x] T004 Add `ModelConfiguration` struct to `internal/model/entity.go` with all fields (ID, Name, Provider, BaseURL, ModelIdentifier, Classification, ContextWindow, IsPreconfigured, IsEnabled, RequiresAuth, APIKeyKeyringID, CreatedAt, UpdatedAt)
- [x] T005 Add `RegistryEntry` struct to `internal/model/entity.go` (BaseURL, ModelIdentifier, Classification, ProviderName, Notes, LastVerified)
- [x] T006 [P] Add `LocalModelInfo` struct to `internal/model/dto.go` (Name, Provider, BaseURL, Size, IsRunning)
- [x] T007 Create `ModelConfigRepository` in `internal/repository/model.go` with Save, Get, List, Delete, ListPreconfigured methods
- [x] T008 Implement `RegistryLoader` in `internal/service/llm/registry.go` to load embedded `registry_data.json`
- [x] T009 Implement universal LLM client in `internal/service/llm/client.go` with OpenAI-compatible HTTP client supporting base URL + model identifier + optional API key
- [x] T010 [P] Add `ModelConfigDTO` struct to `internal/app/model.go` with JSON tags for frontend binding
- [x] T011 Configure error code constants in `internal/model/error.go` for model errors (4000-4499 range)

**Checkpoint**: Foundation ready - models, repository, and universal client are in place. User story implementation can now begin in parallel.

---

## Phase 3: User Story 1 - Use Free Remote Model (Priority: P1) 🎯 MVP

**Goal**: Users can select and use pre-configured free remote models from the chat page without any setup

**Independent Test**: Open app → navigate to Chat page → select pre-configured free model from dropdown → send message → receive response without API key prompt

### Tests for User Story 1

- [x] T012 [P] [US1] Write unit test for `RegistryLoader.Load()` in `internal/service/llm/registry_test.go`
- [x] T013 [P] [US1] Write unit test for `ModelConfigRepository.ListPreconfigured()` in `internal/repository/model_test.go`
- [x] T014 [US1] Write integration test for free model chat flow in `tests/integration/llm_free_model_test.go`

### Implementation for User Story 1

- [x] T015 [P] [US1] Implement `ListModelConfigurations` Wails binding in `internal/app/model.go`
- [x] T016 [P] [US1] Implement `GetActiveModel` / `SetActiveModel` Wails bindings in `internal/app/model.go`
- [x] T017 [US1] Initialize pre-configured models on app startup in `internal/app/app.go` (call RegistryLoader, create ModelConfiguration entries with IsPreconfigured: true)
- [x] T018 [US1] Create `frontend/src/components/chat/ModelSelector.tsx` dropdown component with grouping (Free Remote / Paid Remote / Local)
- [x] T019 [US1] Implement modelStore actions: `loadConfigurations()`, `setActiveModel()`, computed `freeModels` in `frontend/src/stores/modelStore.ts`
- [x] T020 [US1] Update `frontend/src/pages/ChatPage.tsx` to render ModelSelector in top bar next to connection selector
- [x] T021 [US1] Update `internal/service/ai/generator.go` to accept model configuration and route requests to selected endpoint (inject base URL and model identifier)
- [x] T022 [US1] Add visual indicators for free models in ModelSelector (badge/label)

**Checkpoint**: At this point, User Story 1 should be fully functional and testable independently. Users can open the app and chat with pre-configured free models.

---

## Phase 4: User Story 2 - Configure and Use Paid Remote Model (Priority: P2)

**Goal**: Users can add paid remote models with API key authentication and use them in chat

**Independent Test**: Add paid model (base URL + model ID) → enter API key → validate → select model → send message → authenticated response received

### Tests for User Story 2

- [x] T023 [P] [US2] Write unit test for API key encryption/decryption via KeyringService in `internal/repository/keyring_test.go`
- [x] T024 [P] [US2] Write unit test for `Validator.ValidateEndpoint()` in `internal/service/llm/validator_test.go`
- [x] T025 [US2] Write integration test for paid model configuration flow in `tests/integration/llm_paid_model_test.go`

### Implementation for User Story 2

- [x] T026 [P] [US2] Implement `AddModelConfiguration` Wails binding in `internal/app/model.go`
- [x] T027 [P] [US2] Implement `UpdateModelConfiguration` / `DeleteModelConfiguration` Wails bindings in `internal/app/model.go`
- [x] T028 [US2] Implement `SetModelAPIKey` binding in `internal/app/model.go` (encrypt and store via KeyringService with keyring ID format `model_<uuid>_apikey`)
- [x] T029 [US2] Implement `ValidateModelAPIKey` binding in `internal/app/model.go` (test request to endpoint with stored key)
- [x] T030 [US2] Implement `RemoveModelAPIKey` binding in `internal/app/model.go`
- [x] T031 [US2] Implement `Validator` in `internal/service/llm/validator.go` (validate base URL reachability, test API key, validate OpenAI-compatible response format)
- [x] T032 [US2] Create model management modal component in `frontend/src/components/chat/ModelConfigModal.tsx` (add/edit/delete configurations)
- [x] T033 [US2] Add API key input form with secure input (type="password") and validation feedback in `frontend/src/components/chat/ModelConfigModal.tsx`
- [x] T034 [US2] Update `modelStore` with `addConfiguration()`, `updateConfiguration()`, `deleteConfiguration()`, `setApiKey()`, `validateApiKey()` actions in `frontend/src/stores/modelStore.ts`
- [x] T035 [US2] Update `internal/service/llm/client.go` to inject API key from KeyringService for paid model requests
- [x] T036 [US2] Add error handling for auth failures (401/403) with actionable messages in `internal/service/llm/client.go`
- [x] T037 [US2] Add "Requires API Key" indicator and lock icon for paid models in `frontend/src/components/chat/ModelSelector.tsx`

**Checkpoint**: At this point, User Stories 1 AND 2 should both work independently. Free models work without setup; paid models require and validate API keys.

---

## Phase 5: User Story 3 - Use Local Model (Priority: P3)

**Goal**: Users can use locally-installed LLM models (Ollama, etc.) for offline chat

**Independent Test**: Install Ollama → pull model → open app → select local model from dropdown → send message → processed locally without network calls

### Tests for User Story 3

- [x] T038 [P] [US3] Write unit test for `LocalDiscovery.DiscoverOllama()` with mock server in `internal/service/llm/local_test.go`
- [x] T039 [P] [US3] Write unit test for `LocalDiscovery.DiscoverGeneric()` in `internal/service/llm/local_test.go`
- [x] T040 [US3] Write integration test for local model chat flow in `tests/integration/llm_local_model_test.go`

### Implementation for User Story 3

- [x] T041 [P] [US3] Implement `DiscoverLocalModels` in `internal/service/llm/local.go` (Ollama detection via localhost:11434/api/tags, generic local endpoint detection)
- [x] T042 [P] [US3] Implement `ImportLocalModel` Wails binding in `internal/app/model.go`
- [x] T043 [US3] Add local model discovery on app startup in `internal/app/app.go`
- [x] T044 [US3] Update `frontend/src/components/chat/ModelSelector.tsx` with "Local" or "On-Device" section
- [x] T045 [US3] Add empty state message for no local models in `frontend/src/components/chat/ModelSelector.tsx` (with instructions to install Ollama)
- [x] T046 [US3] Update `internal/service/llm/client.go` to route local model requests to local endpoints (localhost, no API key)
- [x] T047 [US3] Implement `SetModelEnabled` / `DisableModelConfiguration` in `internal/app/model.go` for managing disabled local models
- [x] T048 [US3] Add modelStore action `discoverLocalModels()` in `frontend/src/stores/modelStore.ts`
- [x] T049 [US3] Handle offline mode: ensure local models work without internet connectivity in `internal/service/llm/client.go`

**Checkpoint**: All user stories should now be independently functional. Free remote, paid remote, and local models all work.

---

## Phase 6: Cross-Cutting - Model Switching Mid-Conversation

**Goal**: Users can switch models at any point during a conversation with context preservation

**Independent Test**: Start chat with Model A → send messages → switch to Model B → send message → Model B receives full conversation history

### Tests for Model Switching

- [x] T050 [P] [SWITCH] Write unit test for token counting before switch in `internal/service/llm/client_test.go`
- [x] T051 [SWITCH] Write integration test for model switching flow in `tests/integration/llm_model_switch_test.go`

### Implementation for Model Switching

- [x] T052 [P] [SWITCH] Add `ModelConfigID` field to `QuerySession` struct in `internal/model/entity.go`
- [x] T053 [P] [SWITCH] Add `ModelConfigID` to frontend `ChatMessage` interface in `frontend/src/pages/ChatPage.tsx`
- [x] T054 [SWITCH] Implement `SwitchModel` Wails binding in `internal/app/model.go` (retrieve history, count tokens with tiktoken-go, return warning if context exceeded)
- [x] T055 [SWITCH] Create context window warning modal in `frontend/src/components/chat/ContextWarningModal.tsx`
- [x] T056 [SWITCH] Update `ChatPage.tsx` to call `SwitchModel` when user selects different model from dropdown
- [x] T057 [SWITCH] Update `Generator.Generate()` in `internal/service/ai/generator.go` to pass conversation history with model-specific context window limits
- [x] T058 [SWITCH] Add conversation history serialization for OpenAI-compatible format in `internal/service/llm/client.go`

**Checkpoint**: Model switching works seamlessly with context preservation and window warnings.

---

## Phase 7: Polish & Cross-Cutting Concerns

**Purpose**: Improvements that affect multiple user stories

- [x] T059 [P] Implement Wails events in `internal/app/model.go`: `model:config:changed`, `model:local:discovered`, `model:registry:updated`
- [x] T060 [P] Add loading states and spinners for model operations in `frontend/src/components/chat/ModelSelector.tsx`
- [x] T061 [P] Add error toast notifications for model operations in `frontend/src/components/chat/ModelSelector.tsx`
- [x] T062 Update `internal/app/app.go` to wire all new LLM services into App struct
- [x] T063 Run `wails3 generate bindings` to update `frontend/src/lib/bindings/`
- [x] T064 [P] Add structured error handling for all LLM operations (4000-4499 error codes) in `internal/service/llm/`
- [x] T065 [P] Add rate limit detection and user-friendly messages in `internal/service/llm/client.go`
- [x] T066 [P] Add registry refresh capability (`RefreshRegistry`, `GetRegistryVersion`, `ClassifyEndpoint` bindings) in `internal/app/model.go`
- [x] T067 [P] Write mock LLM mode extension for model selection testing in `internal/service/ai/mock_llm.go`
- [x] T068 Update `specs/009-llm-support/quickstart.md` with final testing instructions and troubleshooting
- [x] T069 Run full E2E test suite: free model → paid model → local model → model switching
- [x] T070 Code review: verify no business logic leaked into `internal/app/model.go` binding layer per Constitution Principle III

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies - can start immediately
- **Foundational (Phase 2)**: Depends on Setup completion - BLOCKS all user stories
- **User Stories (Phase 3-5)**: All depend on Foundational phase completion
  - User stories can then proceed in parallel (if staffed)
  - Or sequentially in priority order (P1 → P2 → P3)
- **Model Switching (Phase 6)**: Depends on all user stories having basic model selection working
- **Polish (Phase 7)**: Depends on all desired user stories being complete

### User Story Dependencies

- **User Story 1 (P1)**: Can start after Foundational (Phase 2) - No dependencies on other stories
- **User Story 2 (P2)**: Can start after Foundational (Phase 2) - Integrates with US1 model dropdown but is independently testable
- **User Story 3 (P3)**: Can start after Foundational (Phase 2) - Integrates with US1/US2 dropdown but is independently testable
- **Model Switching**: Depends on US1, US2, US3 having model selection implemented

### Within Each User Story

- Tests (if included) MUST be written and FAIL before implementation
- Models before services
- Services before bindings
- Bindings before frontend integration
- Core implementation before error handling
- Story complete before moving to next priority

### Parallel Opportunities

- All Setup tasks marked [P] can run in parallel
- All Foundational tasks marked [P] can run in parallel (within Phase 2)
- Once Foundational phase completes, all user stories can start in parallel (if team capacity allows)
- All tests for a user story marked [P] can run in parallel
- Models within a story marked [P] can run in parallel
- Frontend and backend tasks within a story can run in parallel (different files)
- Different user stories can be worked on in parallel by different team members

---

## Parallel Example: User Story 1

```bash
# Launch all tests for User Story 1 together:
Task: "Write unit test for RegistryLoader.Load() in internal/service/llm/registry_test.go"
Task: "Write unit test for ModelConfigRepository.ListPreconfigured() in internal/repository/model_test.go"
Task: "Write integration test for free model chat flow in tests/integration/llm_free_model_test.go"

# Launch backend and frontend tasks in parallel:
Task: "Implement ListModelConfigurations Wails binding in internal/app/model.go"
Task: "Create frontend/src/components/chat/ModelSelector.tsx dropdown component"
Task: "Update frontend/src/pages/ChatPage.tsx to render ModelSelector"

# Launch models together:
Task: "Add ModelConfiguration struct to internal/model/entity.go"
Task: "Add RegistryEntry struct to internal/model/entity.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational (CRITICAL - blocks all stories)
3. Complete Phase 3: User Story 1 (Free Remote Models)
4. **STOP and VALIDATE**: Test User Story 1 independently
   - Open app → Chat page → select free model → send message → get response
5. Deploy/demo if ready

### Incremental Delivery

1. Complete Setup + Foundational → Foundation ready
2. Add User Story 1 → Test independently → Deploy/Demo (MVP!)
3. Add User Story 2 → Test independently → Deploy/Demo
4. Add User Story 3 → Test independently → Deploy/Demo
5. Add Model Switching → Test independently → Deploy/Demo
6. Each story adds value without breaking previous stories

### Parallel Team Strategy

With multiple developers:

1. Team completes Setup + Foundational together
2. Once Foundational is done:
   - Developer A: User Story 1 (free models) + Model Switching
   - Developer B: User Story 2 (paid models)
   - Developer C: User Story 3 (local models)
3. Stories complete and integrate independently
4. Final polish phase: team reviews together

---

## Task Summary

| Phase | Tasks | Story |
|-------|-------|-------|
| Phase 1: Setup | 3 | - |
| Phase 2: Foundational | 8 | - |
| Phase 3: User Story 1 (P1) | 11 | Free Remote Models |
| Phase 4: User Story 2 (P2) | 15 | Paid Remote Models |
| Phase 5: User Story 3 (P3) | 12 | Local Models |
| Phase 6: Model Switching | 8 | Cross-Cutting |
| Phase 7: Polish | 12 | Cross-Cutting |
| **Total** | **69** | |

### Task Count per User Story

- User Story 1 (P1): 11 tasks (3 tests + 8 implementation)
- User Story 2 (P2): 15 tasks (3 tests + 12 implementation)
- User Story 3 (P3): 12 tasks (3 tests + 9 implementation)
- Model Switching: 8 tasks (2 tests + 6 implementation)
- Setup + Foundational: 11 tasks
- Polish: 12 tasks

### Parallel Opportunities Identified

- **Phase 2 (Foundational)**: 3 of 8 tasks marked [P] - can run in parallel
- **Phase 3 (US1)**: 5 of 11 tasks marked [P] - frontend and backend can be developed simultaneously
- **Phase 4 (US2)**: 5 of 15 tasks marked [P] - model management UI and API key form can be built in parallel
- **Phase 5 (US3)**: 4 of 12 tasks marked [P] - Ollama and generic discovery can run in parallel
- **Phase 6 (Switching)**: 3 of 8 tasks marked [P] - frontend modal and backend token counting can be built simultaneously
- **Phase 7 (Polish)**: 8 of 12 tasks marked [P] - documentation, error handling, and mock mode can be done in parallel

### Suggested MVP Scope

**User Story 1 Only** (Phases 1-3):
- Pre-configured free remote models
- Model dropdown on chat page
- Basic model selection

This delivers immediate value: users can open the app and start chatting with AI without any setup. All other stories build on this foundation.

---

## Remaining Implementation Tasks (Post-MVP)

The following tasks were deferred from the initial implementation and represent the remaining 20 tasks needed for full feature completion.

### Phase 8: Testing (Deferred from All Stories)

**Purpose**: Add comprehensive test coverage for all implemented functionality

- [x] T071 [P] [US1] Write unit test for `RegistryLoader.Load()` in `internal/service/llm/registry_test.go`
- [x] T072 [P] [US1] Write unit test for `ModelConfigRepository.ListPreconfigured()` in `internal/repository/model_test.go`
- [x] T073 [US1] Write integration test for free model chat flow in `tests/integration/llm_free_model_test.go`
- [x] T074 [P] [US2] Write unit test for API key encryption/decryption via KeyringService in `internal/repository/keyring_test.go`
- [x] T075 [P] [US2] Write unit test for `Validator.ValidateEndpoint()` in `internal/service/llm/validator_test.go`
- [x] T076 [US2] Write integration test for paid model configuration flow in `tests/integration/llm_paid_model_test.go`
- [x] T077 [P] [US3] Write unit test for `LocalDiscovery.DiscoverOllama()` with mock server in `internal/service/llm/local_test.go`
- [x] T078 [P] [US3] Write unit test for `LocalDiscovery.DiscoverGeneric()` in `internal/service/llm/local_test.go`
- [x] T079 [US3] Write integration test for local model chat flow in `tests/integration/llm_local_model_test.go`
- [x] T080 [P] [SWITCH] Write unit test for token counting before switch in `internal/service/llm/client_test.go`
- [x] T081 [SWITCH] Write integration test for model switching flow in `tests/integration/llm_model_switch_test.go`

### Phase 9: Local Model Startup Discovery

**Purpose**: Automatically detect local models on application startup

- [x] T082 [US3] Add `LocalDiscovery` initialization in `internal/app/app.go` SetContext method
- [x] T083 [US3] Import discovered local models as ModelConfiguration entries on startup
- [x] T084 [US3] Add configuration option to enable/disable startup discovery in `internal/app/app.go`

### Phase 10: Model Tracking in Conversations

**Purpose**: Track which model generated each message for analytics and switching

- [x] T085 [SWITCH] Add `ModelConfigID` field to `QuerySession` struct in `internal/model/entity.go`
- [x] T086 [SWITCH] Add `modelConfigId` to frontend `ChatMessage` interface in `frontend/src/pages/ChatPage.tsx`
- [x] T087 [SWITCH] Update message creation in `frontend/src/pages/ChatPage.tsx` to include active model ID
- [x] T088 [SWITCH] Update `internal/repository/query.go` to persist ModelConfigID with query sessions

### Phase 11: Context Window Warning UI

**Purpose**: Warn users when switching to a model with smaller context window

- [x] T089 [SWITCH] Create `ContextWarningModal.tsx` in `frontend/src/components/chat/` with warning text and action buttons
- [x] T090 [SWITCH] Update `ModelSelector.tsx` to call `SwitchModel` binding before switching
- [x] T091 [SWITCH] Display `ContextWarningModal` when `SwitchModelResult.Warning` is non-empty
- [x] T092 [SWITCH] Add "Start new chat" button to context warning modal that resets conversation

### Phase 12: Wails Events & Real-time Updates

**Purpose**: Push real-time updates to frontend when backend state changes

- [x] T093 [P] Emit `model:config:changed` event from `internal/app/model.go` on add/update/delete
- [x] T094 [P] Emit `model:local:discovered` event from `internal/app/app.go` after local discovery
- [x] T095 [P] Emit `model:registry:updated` event from `internal/app/model.go` after registry refresh
- [x] T096 [P] Subscribe to events in `frontend/src/stores/modelStore.ts` and auto-reload configurations

### Phase 13: Final Validation

**Purpose**: Complete feature validation and compliance checks

- [x] T097 [P] Extend `internal/service/ai/mock_llm.go` with model-specific mock responses
- [x] T098 Run full E2E validation: free model → paid model → local model → model switching
- [x] T099 Manual code review: verify no business logic in `internal/app/model.go` binding layer
- [x] T100 Update `specs/009-llm-support/quickstart.md` with testing instructions for remaining features

---

## Notes

- [P] tasks = different files, no dependencies
- [Story] label maps task to specific user story for traceability
- Each user story should be independently completable and testable
- Verify tests fail before implementing
- Commit after each task or logical group
- Stop at any checkpoint to validate story independently
- Avoid: vague tasks, same file conflicts, cross-story dependencies that break independence
