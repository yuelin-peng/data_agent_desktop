# Implementation Plan: Fix Free LLM Authentication Error Handling

**Branch**: `016-fix-free-llm-auth` | **Date**: 2026-05-31 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `specs/016-fix-free-llm-auth/spec.md`

## Summary

Implement pre-flight credential validation and user-friendly auth error classification for all LLM-powered features (chat, text2sql, dashboards). The feature intercepts missing or invalid API keys before HTTP requests are sent, classifies provider error responses into actionable categories, and displays contextual guidance in the LLM settings panel.

## Technical Context

**Language/Version**: Go 1.26+ (backend), TypeScript/React 18 (frontend)  
**Primary Dependencies**: Wails v3, Zustand, TailwindCSS v4, OpenAI-compatible HTTP client  
**Storage**: SQLite (model configs), OS keyring / AES-256-GCM fallback (credentials), JSON config file  
**Testing**: Go test, Vitest, Playwright E2E, testcontainers-go  
**Target Platform**: Desktop (Windows, macOS, Linux) via Wails v3  
**Project Type**: desktop-app  
**Performance Goals**: Pre-flight ping latency < 1 second; error classification < 10ms  
**Constraints**: Must tolerate offline/network-timeout scenarios; must not transmit API keys to frontend  
**Scale/Scope**: Single-user desktop app; supports 3+ pre-configured free LLM providers

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Notes |
|-----------|--------|-------|
| I. Data Sovereignty | N/A | No business data transmission in this feature |
| II. Business-Centric Design | PASS | Core goal is translating technical auth errors into business-friendly messages |
| III. Dual-Core Isolation | PASS | Auth validation logic lives in `internal/service/llm/`; bindings only transport structured errors |
| IV. Integration Testing | PASS | Mock LLM mode will be used to test error classification paths |
| V. Security & Defense | PASS | Credentials remain in keyring; no credential logic in binding layer |
| VI. Technical Evolution | PASS | Uses existing OpenAI-compatible client and Wails v3 bindings |
| VII. Combinatorial Priority | PASS | All 3 user stories are independently implementable and testable |

## Project Structure

### Documentation (this feature)

```text
specs/016-fix-free-llm-auth/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/           # Phase 1 output
└── tasks.md             # Phase 2 output
```

### Source Code (repository root)

```text
internal/
├── service/
│   └── llm/
│       ├── client.go              # Existing universal client
│       ├── auth_validator.go      # NEW: Pre-flight credential check
│       ├── error_classifier.go    # NEW: HTTP error classification
│       └── registry_data.json     # ADD: api_key_url fields
├── app/
│   └── model.go                   # UPDATE: Expose auth errors via bindings
└── model/
    └── entity.go                  # UPDATE: ModelConfiguration fields

frontend/src/
├── components/
│   └── settings/
│       └── LLMSettings.tsx        # UPDATE: Provider guidance UI
└── lib/
    └── bindings.ts                # EXISTING
```

**Structure Decision**: Single desktop app with Go backend and React frontend. Auth validation is added to the existing `internal/service/llm/` layer. Frontend changes are localized to the settings panel and a lightweight error display mechanism.

## Complexity Tracking

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| testcontainers-go integration tests | Constitution mandates integration tests with testcontainers-go for all new features | This feature has no database interaction; LLM auth testing requires mock HTTP provider, not DB containers. Mock LLM mode + HTTP test server is the correct substitute. |

## Phase Overview

- **Phase 0**: Research pre-flight validation patterns and error classification strategies
- **Phase 1**: Design auth validator, error classifier, data model updates, and Wails binding contracts
- **Phase 2**: Task decomposition (handled by `/speckit.tasks`)
