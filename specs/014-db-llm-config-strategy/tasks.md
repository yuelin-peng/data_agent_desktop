# Tasks: Pluggable Database and AI Provider Architecture

**Feature**: specs/014-db-llm-config-strategy  
**Generated**: 2026-05-30  
**Status**: Ready for implementation

---

## Phase 1: Foundation & Provider Registry (Priority: P0)

- [ ] **Task 1.1** — Define `ProviderTypeConfig` model in `internal/model/provider.go`
  - Fields: ID, Category, DisplayName, Description, Schema, DefaultConfig, StrategyImpl, IsBuiltin, IsEnabled
  - Add JSON tags and validation methods

- [ ] **Task 1.2** — Implement `ProviderRegistry` in `internal/service/provider/registry.go`
  - In-memory map storage
  - `LoadFromDirectory(dir string)` — scan directory for `*.json` files
  - `LoadFromFile(path string)` — load and validate single config
  - `GetProvider(id string)` — lookup by ID
  - `ListProviders(category string)` — filter by category (db/llm)
  - `ListEnabled(category string)` — filter by category + is_enabled
  - `RegisterProvider(config)` / `UnregisterProvider(id)` — runtime mutation

- [ ] **Task 1.3** — Add JSON Schema validation for provider config files
  - Validate required fields: id, category, display_name, strategy_impl
  - Validate category enum: db | llm
  - Reject configs containing credential fields (password, api_key, secret)

- [ ] **Task 1.4** — Create built-in DB provider config files
  - `providers/db/mysql.json`
  - `providers/db/postgres.json`
  - `providers/db/sqlserver.json`
  - `providers/db/sqlite.json`
  - Each with appropriate schema and default_config

- [ ] **Task 1.5** — Integrate provider registry into `App` initialization
  - Create `providers/` directory on first run if missing
  - Copy built-in configs to data directory
  - Load registry during `NewApp()`
  - Set file permissions to 0600 on provider config files

- [ ] **Task 1.6** — Add `ReloadProviderRegistry` Wails binding
  - File: `internal/app/provider.go`
  - Force reload from filesystem
  - Return aggregate validation errors if any configs fail

- [ ] **Task 1.7** — Unit tests for provider registry
  - Test load valid config from directory
  - Test load invalid config (missing required field)
  - Test duplicate ID handling
  - Test category filtering
  - Test credential field rejection
  - Target: >80% coverage

---

## Phase 2: Database Strategy Refactoring (Priority: P1)

- [ ] **Task 2.1** — Create `DBProviderRegistry` wrapper in `internal/service/db/registry.go`
  - Wraps shared `ProviderRegistry` with DB-specific helpers
  - `GetConnectorType(dbType string)` — returns strategy_impl for db_type
  - `ListAvailableDBTypes()` — returns enabled DB provider IDs

- [ ] **Task 2.2** — Refactor `ConnectorFactory` to use registry
  - File: `internal/service/db/connector.go`
  - Query `DBProviderRegistry` for strategy_impl mapping
  - Maintain hardcoded fallback for built-in types (backward compatibility)
  - Return clear error for unregistered db_type

- [ ] **Task 2.3** — Update connection validation to use registry
  - File: `internal/app/connection.go`
  - Replace hardcoded `validTypes` map in `validateConnectionProfile`
  - Query registry for valid DB types dynamically
  - Ensure error messages reference provider display names

- [ ] **Task 2.4** — Update `ConnectionCreate`, `ConnectionTest`, `ConnectionGetSchema`
  - Ensure all connection flows work with dynamically resolved connectors
  - Verify connector instantiation uses registry-driven factory
  - Test with all 4 built-in DB types

- [ ] **Task 2.5** — Add DB provider settings to JSON config
  - Extend `AppConfigFile` with `active_providers.db` field
  - Update `internal/model/config.go`
  - Update `ConfigFileRepository` validation

- [ ] **Task 2.6** — Create `DBProviderSelector` React component
  - File: `frontend/src/components/settings/DBProviderSelector.tsx`
  - Fetch available DB providers from `ListAvailableDBProviders()`
  - Display provider cards with name, description, and selection state
  - Call `SetActiveDBProvider()` on selection

- [ ] **Task 2.7** — Integration tests for DB provider flow
  - End-to-end: create connection with each built-in DB type via registry
  - Verify factory returns correct connector instance
  - Verify unknown db_type returns proper error

---

## Phase 3: LLM Strategy Refactoring (Priority: P1)

- [ ] **Task 3.1** — Define `LLMStrategy` interface
  - File: `internal/service/llm/strategy.go`
  - Methods: ProviderType, DisplayName, SendChat, TestEndpoint, TestEndpointWithAuth, SupportsStreaming, SupportsFunctionCalling
  - Define `ProviderConfig` struct for instance configuration

- [ ] **Task 3.2** — Extract `OpenAICompatibleStrategy` from `llm.Client`
  - File: `internal/service/llm/openai_strategy.go`
  - Move SendChat, TestEndpoint, TestEndpointWithAuth logic from `client.go`
  - Maintain existing HTTP transport, headers, and logging

- [ ] **Task 3.3** — Create `LocalStrategy` wrapper
  - File: `internal/service/llm/local_strategy.go`
  - Wraps OpenAI-compatible local endpoints
  - No API key required by default
  - Reuses `OpenAICompatibleStrategy` internally where possible

- [ ] **Task 3.4** — Implement `LLMProviderRegistry`
  - File: `internal/service/llm/registry.go` (refactor existing)
  - Merge embedded registry data + external config files
  - Load from `providers/llm/*.json`
  - Support built-in configs: openai-compatible, local

- [ ] **Task 3.5** — Create built-in LLM provider config files
  - `providers/llm/openai-compatible.json`
  - `providers/llm/local.json`
  - Include appropriate schema for each provider type

- [ ] **Task 3.6** — Refactor `AppModelBindings` to use strategy registry
  - File: `internal/app/model.go`
  - Replace direct `llm.Client` usage with strategy selection
  - Route `SendChat`, validation, and testing through active strategy
  - Maintain active model ID tracking

- [ ] **Task 3.7** — Update `Generator` to route through strategy interface
  - File: `internal/service/ai/generator.go`
  - Accept strategy instance instead of hardcoded adapter
  - Ensure mock mode still works

- [ ] **Task 3.8** — Add LLM provider settings to JSON config
  - Extend `AppConfigFile` with `active_providers.llm` field
  - Update `internal/model/config.go`
  - Update `ConfigFileRepository` validation

- [ ] **Task 3.9** — Refactor `LLMSettings.tsx` to use provider registry
  - Fetch providers from `ListAvailableLLMProviders()`
  - Display provider cards with dynamic config forms
  - Integrate `ProviderConfigForm` component for strategy-specific fields
  - Call `SetActiveLLMProvider()` on selection

- [ ] **Task 3.10** — Unit tests for LLM strategies
  - Mock HTTP server for `OpenAICompatibleStrategy`
  - Test SendChat with valid/invalid responses
  - Test TestEndpoint and TestEndpointWithAuth
  - Test `LocalStrategy` endpoint validation
  - Target: >80% coverage

---

## Phase 4: Runtime Switching & Polish (Priority: P2)

- [ ] **Task 4.1** — Implement provider config hot-reload
  - Extend existing `fsnotify` watcher in `ConfigFileRepository`
  - Watch `providers/` directory for changes
  - Debounce reload (100ms delay)
  - Emit `provider:registry:changed` event to frontend

- [ ] **Task 4.2** — Implement runtime strategy instance recreation
  - On active provider change: recreate strategy instance
  - Clear cached connections/models for old provider
  - Ensure new provider config is validated before activation

- [ ] **Task 4.3** — Handle in-flight operations during provider switch
  - Complete current DB queries with old connector
  - Complete/cancel current LLM requests with old strategy
  - Show toast notification: "Provider switch pending: waiting for current operation"

- [ ] **Task 4.4** — Add frontend toast notifications for provider changes
  - Success: "Switched to {provider_name}"
  - Error: "Failed to switch provider: {reason}"
  - Use existing notification system or create simple toast store

- [ ] **Task 4.5** — Implement real-time provider config validation in UI
  - Call `ValidateProviderConfig()` on input change
  - Show field-level error messages
  - Disable save button until validation passes

- [ ] **Task 4.6** — Add "Test Connection" / "Test Endpoint" buttons
  - DB: Reuse existing `ConnectionTest` flow
  - LLM: Reuse existing `ValidateModelAPIKey` flow
  - Show loading spinner and result status

- [ ] **Task 4.7** — Accessibility polish for provider settings
  - Keyboard navigation for provider cards (arrow keys, Enter to select)
  - Screen reader announcements for provider changes
  - Focus indicators on all interactive elements
  - Test with keyboard-only navigation

---

## Phase 5: Testing & Validation (Priority: P1)

- [ ] **Task 5.1** — Unit test suite for all new backend components
  - Provider registry (load, query, validation)
  - DB connector factory (registry-driven instantiation)
  - LLM strategies (SendChat, validation, error handling)
  - Config validation (active_providers schema)
  - Target: >80% coverage for all new files

- [ ] **Task 5.2** — Integration tests for full provider lifecycle
  - Drop new provider config → reload → discover → select → execute
  - Test both DB and LLM flows
  - Verify provider appears in UI after reload

- [ ] **Task 5.3** — Backward compatibility tests
  - Existing `connection_profiles` work without migration
  - Existing `ModelConfiguration` records work without migration
  - Existing `config.json` without `active_providers` loads defaults
  - Fallback to hardcoded factory when registry config missing

- [ ] **Task 5.4** — Performance benchmarks
  - Registry load time for 20 provider configs: target <100ms
  - Provider switch latency: target <5 seconds
  - Memory overhead: target <5MB baseline increase
  - Run benchmarks before and after refactoring

- [ ] **Task 5.5** — Security audit
  - Verify no credentials in provider config files
  - Verify credential fields rejected by schema validator
  - Verify file permissions (0600) on provider configs
  - Verify audit logs capture provider changes

- [ ] **Task 5.6** — Manual QA checklist
  - [ ] Create MySQL connection via registry-driven factory
  - [ ] Create PostgreSQL connection via registry-driven factory
  - [ ] Create SQLServer connection via registry-driven factory
  - [ ] Create SQLite connection via registry-driven factory
  - [ ] Switch active DB provider in settings
  - [ ] Add OpenAI-compatible LLM provider
  - [ ] Add local LLM provider
  - [ ] Switch active LLM provider in settings
  - [ ] Verify chat uses selected LLM provider
  - [ ] Verify SQL generation uses selected LLM provider
  - [ ] Test provider config hot-reload
  - [ ] Test keyboard navigation in provider settings
  - [ ] Test screen reader announcements

---

## Task Statistics

| Phase | Tasks | Est. Effort |
|-------|-------|-------------|
| Phase 1: Foundation & Registry | 7 | 2–3 days |
| Phase 2: DB Refactoring | 7 | 2–3 days |
| Phase 3: LLM Refactoring | 10 | 3–4 days |
| Phase 4: Runtime Switching | 7 | 2 days |
| Phase 5: Testing & Validation | 6 | 2–3 days |
| **Total** | **37** | **11–15 days** |

## Dependencies

- Phase 2 depends on Phase 1 (registry must exist)
- Phase 3 depends on Phase 1 (registry must exist)
- Phase 4 depends on Phase 2 and Phase 3 (strategies must exist)
- Phase 5 depends on all previous phases

## Notes

- Tasks within each phase can be worked on in parallel where dependencies allow
- Frontend tasks (2.6, 3.9, 4.4–4.7) can proceed in parallel with backend once bindings are defined
- Consider pairing Task 1.6 (bindings) with contract development in `contracts/wails-bindings.md`
