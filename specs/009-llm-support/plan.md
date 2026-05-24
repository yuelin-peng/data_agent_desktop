# Implementation Plan: LLM Support

**Branch**: `010-llm-support` | **Date**: 2026-05-23 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `/specs/009-llm-support/spec.md`

## Summary

Add comprehensive LLM support to DataAgent Desktop with a universal provider configuration system. Users can chat using pre-configured free remote models, add custom remote models (free or paid with API key auth), and use locally-installed models via Ollama or OpenAI-compatible local servers. A model selection dropdown on the chat page allows switching models mid-conversation with context preservation.

**Technical approach**: Extend the existing Wails architecture with a new `internal/service/llm/` package providing a universal OpenAI-compatible client, local model discovery, and encrypted API key storage via the existing KeyringService. Frontend adds a `ModelSelector` component and `modelStore` following existing patterns.

## Technical Context

**Language/Version**: Go 1.26, TypeScript/React (Vite)  
**Primary Dependencies**: Wails v3 (alpha.92), langchaingo (v0.1.14), tiktoken-go (v0.1.6)  
**Storage**: FileDB (JSON files) for configurations, KeyringService (AES-256-GCM encrypted files) for API keys  
**Testing**: go test, vitest, playwright (E2E)  
**Target Platform**: Desktop (Windows .exe, macOS .dmg) via Wails  
**Project Type**: Desktop application (Wails + React)  
**Performance Goals**: Model list loading <100ms; API key validation <5s; Model switch <50ms  
**Constraints**: All data stays local (Data Sovereignty); API keys encrypted at rest; OpenAI-compatible protocol as default  
**Scale/Scope**: Single-user desktop app; supports 10-20 model configurations; conversations with up to 100 messages

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Notes |
|-----------|--------|-------|
| I. Data Sovereignty | PASS | Raw data never leaves local network. Only schema metadata sent to LLMs (existing behavior). API keys stored locally and encrypted. |
| II. Business-Centric Design | PASS | Model dropdown is intuitive; free models work without setup; error messages are user-friendly. |
| III. Dual-Core Isolation | PASS | All LLM logic in `internal/service/llm/` (service layer); Wails bindings in `internal/app/model.go` (binding layer). |
| IV. Integration Testing | PASS | Mock LLM mode extended for testing; containerized tests for local model detection. |
| V. Security & Defense | PASS | API keys encrypted with AES-256-GCM; read-only by default; audit logging for model usage. |
| VI. Technical Evolution | PASS | Uses existing Go stack; OpenAI-compatible protocol ensures future compatibility; MCP still used for SQL generation context. |
| VII. Combinatorial Priority | PASS | Stories are independently implementable: P1 (free models) works without P2 (paid) or P3 (local). |

## Project Structure

### Documentation (this feature)

```text
specs/009-llm-support/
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
│   └── model.go              # Wails bindings for model management
├── service/llm/
│   ├── client.go             # Universal LLM client (OpenAI-compatible)
│   ├── local.go              # Local model discovery (Ollama, etc.)
│   ├── registry.go           # Free endpoint registry loader
│   ├── validator.go          # Config & API key validation
│   └── registry_data.json    # Embedded registry of free endpoints
├── repository/
│   └── model.go              # ModelConfigRepository (FileDB wrapper)
└── model/
    └── entity.go             # Updated: ModelConfiguration, ConversationMessage

frontend/src/
├── components/chat/
│   └── ModelSelector.tsx     # Model dropdown component
├── stores/
│   └── modelStore.ts         # Frontend state management
└── pages/
    └── ChatPage.tsx          # Updated: add ModelSelector to header
```

**Structure Decision**: Single project with existing Wails architecture. New `internal/service/llm/` package follows the established `internal/service/` pattern (parallel to `internal/service/ai/`, `internal/service/db/`, etc.). Frontend follows existing component + store pattern.

## Complexity Tracking

> No constitution violations required.

## Phase 0: Research Summary

Research completed and documented in [research.md](research.md). Key decisions:

1. **Universal Provider Configuration**: OpenAI-compatible API format as default protocol
2. **API Key Storage**: Reuse existing KeyringService (AES-256-GCM file encryption)
3. **Local Models**: Use langchaingo (existing dependency) for Ollama integration
4. **Persistence**: Use existing FileDB for configurations
5. **Registry**: Static JSON bundle embedded in binary
6. **Model Switching**: Standard messages array passed to new model

All research questions resolved. No blocking clarifications remain.

## Phase 1: Design

### Data Model

See [data-model.md](data-model.md) for full entity definitions.

Key entities:
- **ModelConfiguration**: User-defined or pre-configured LLM endpoint
- **APIKey**: Encrypted credentials stored in KeyringService
- **ConversationMessage**: Extended with `ModelConfigID` to track which model generated each message
- **RegistryEntry**: Known free endpoint classification

### Contracts

See [contracts/wails-bindings.md](contracts/wails-bindings.md) for full API specification.

Key bindings:
- `AddModelConfiguration` / `UpdateModelConfiguration` / `DeleteModelConfiguration`
- `SetModelAPIKey` / `ValidateModelAPIKey` / `RemoveModelAPIKey`
- `DiscoverLocalModels` / `ImportLocalModel`
- `SetActiveModel` / `GetActiveModel` / `SwitchModel`
- `RefreshRegistry` / `ClassifyEndpoint`

### Implementation Strategy

#### Story 1: Pre-configured Free Remote Models (P1)

1. Create `internal/service/llm/registry_data.json` with 2-3 reliable free endpoints
2. Implement `RegistryLoader` to read embedded JSON
3. On app startup, create `ModelConfiguration` entries from registry with `IsPreconfigured: true`
4. Add `ModelSelector` component to ChatPage header
5. Display pre-configured models in dropdown under "Free" section
6. Update `Generator` to use selected model configuration when calling LLM

#### Story 2: Paid Remote Models with API Key (P2)

1. Extend `ModelConfigRepository` with CRUD operations
2. Implement `Validator` to test endpoints and API keys
3. Add API key storage via `KeyringService` with keyring ID format: `model_<uuid>_apikey`
4. Create model management UI (settings page or modal)
5. Add form for base URL, model ID, classification
6. Implement async API key validation
7. Update `Generator` to inject API key from keyring for paid models

#### Story 3: Local Model Discovery (P3)

1. Implement `LocalDiscovery` service:
   - Ollama: HTTP GET `localhost:11434/api/tags`
   - Generic: Check configured local endpoints
2. Create `ModelConfiguration` entries for detected local models
3. Add "Local" section to model dropdown
4. Update `Generator` to route local model requests to local endpoints
5. Handle offline mode (local models work without internet)

#### Cross-Cutting: Model Switching

1. Add `ModelConfigID` to `ConversationMessage` / `QuerySession`
2. Implement token counting with tiktoken-go before switch
3. Show warning modal if context window exceeded
4. Pass conversation history to new model on next message

#### Cross-Cutting: Error Handling

All errors follow existing structured format: `{code, message, detail}`

Error scenarios handled:
- Invalid base URL (validation error)
- Unreachable endpoint (network error)
- Invalid API key (authentication error)
- Rate limiting (429 error with retry suggestion)
- Local model disconnected (connection error)
- Context window exceeded (warning with options)

## Phase 2: Task Breakdown (High Level)

### Backend Tasks

1. **Create `internal/service/llm/` package structure**
2. **Implement registry loader** (`registry.go`) - load embedded JSON
3. **Implement universal client** (`client.go`) - OpenAI-compatible HTTP client
4. **Implement local discovery** (`local.go`) - Ollama detection
5. **Implement validator** (`validator.go`) - endpoint and key validation
6. **Create `ModelConfigRepository`** (`internal/repository/model.go`)
7. **Add Wails bindings** (`internal/app/model.go`)
8. **Update `Generator`** to use selected model from configuration
9. **Extend `model.Entity`** with LLM-related structs
10. **Add API key encryption/decryption** integration with KeyringService

### Frontend Tasks

11. **Create `modelStore.ts`** - state management
12. **Create `ModelSelector.tsx`** - dropdown component
13. **Update `ChatPage.tsx`** - integrate ModelSelector in header
14. **Create model management modal/page** - add/edit/delete configurations
15. **Add API key input form** - secure input with validation feedback
16. **Add context window warning modal** - shown on model switch
17. **Update message types** - add ModelConfigID tracking
18. **Add loading/error states** - for model operations

### Integration Tasks

19. **Wire up backend → frontend** - ensure Wails bindings generate correctly
20. **Test end-to-end flows** - free model, paid model, local model, switching
21. **Add mock mode support** - extend MockLLM for model selection testing
22. **Write integration tests** - testcontainers for validation testing

## Risk Assessment

| Risk | Impact | Mitigation |
|------|--------|------------|
| Wails v3 alpha instability | Medium | Wails v3 already in use; bindings API is stable |
| Free endpoint reliability | Medium | Pre-configured endpoints are well-known; users can add custom ones |
| API key security concerns | Low | Existing KeyringService proven; AES-256-GCM encryption |
| Local model detection complexity | Low | Ollama has simple REST API; fallback to generic OpenAI-compatible |
| Context window math accuracy | Low | tiktoken-go is reliable; warning modal gives user control |

## Success Criteria Verification

| Criterion | How Verified |
|-----------|-------------|
| SC-001: Free model in 30s | E2E test: open app → select free model → send message |
| SC-002: Paid model in 2min | E2E test: add model → enter key → validate → send message |
| SC-003: 3 local providers | Unit test: mock Ollama + generic + lm-studio endpoints |
| SC-004: 95% identify free/paid | User test: 5 users, observe first interaction |
| SC-005: Dropdown in 2 clicks | UI test: verify visibility and accessibility |
| SC-006: Actionable auth errors | Unit test: verify error messages contain resolution steps |

## Next Steps

1. Run `/speckit.tasks` to generate detailed task breakdown
2. Implement P1 (free remote models) first
3. Implement P2 (paid models) second
4. Implement P3 (local models) third
5. Run full integration test suite
