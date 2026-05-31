# Implementation Plan: Pluggable Database and AI Provider Architecture

**Feature**: specs/014-db-llm-config-strategy/spec.md  
**Created**: 2026-05-30  
**Status**: Draft  
**Author**: Implementation Planning Agent  
**Target Completion**: TBD (see phases below)

## 1. Plan Summary

Refactor the database connection and LLM provider subsystems to use a configuration-driven strategy pattern. This enables runtime provider discovery, hot-pluggable provider support, and user-driven provider selection without code changes.

**Scope**: Backend strategy interfaces, provider registries, configuration file loading, settings UI updates, and runtime switching.

## 2. Architecture Overview

### Current State
- **Database**: `Connector` interface exists (`internal/service/db/connector.go`) with 4 hardcoded implementations (MySQL, PostgreSQL, SQLServer, SQLite). `ConnectorFactory` uses a hardcoded `switch` statement.
- **LLM**: Single universal OpenAI-compatible HTTP client (`internal/service/llm/client.go`). Model configurations stored in FileDB. Endpoint registry is embedded read-only JSON.
- **Configuration**: JSON config file (`config.json`) with atomic writes, checksums, and backups. LLM settings exist but DB provider settings do not.

### Target State
- **Provider Registry**: A unified registry system loads provider type definitions from external JSON configuration files at startup.
- **DB Strategy**: `ConnectorFactory` becomes registry-driven. New database types can be added by dropping a provider config file.
- **LLM Strategy**: New `LLMStrategy` interface abstracts different provider implementations. Current client becomes `OpenAICompatibleStrategy`.
- **Runtime Switching**: Active provider selections are persisted in the JSON config and reloaded without application restart.
- **Settings UI**: Both database and LLM provider selections are surfaced in the settings panel, populated dynamically from the registry.

```
┌─────────────────────────────────────────────────────────────┐
│                        Frontend (React)                      │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────────┐  │
│  │ DB Settings  │  │ LLM Settings │  │ Provider Registry │  │
│  └──────┬───────┘  └──────┬───────┘  └────────┬─────────┘  │
└─────────┼─────────────────┼───────────────────┼────────────┘
          │                 │                   │
          ▼                 ▼                   ▼
┌─────────────────────────────────────────────────────────────┐
│                    Wails Bindings (Go)                       │
│  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────┐ │
│  │ DBProviderBindings│  │ LLMProviderBindings│  │ Settings   │ │
│  └────────┬────────┘  └────────┬────────┘  └──────┬──────┘ │
└───────────┼────────────────────┼──────────────────┼──────────┘
            │                    │                  │
            ▼                    ▼                  ▼
┌─────────────────────────────────────────────────────────────┐
│                      Service Layer                           │
│  ┌──────────────────────┐  ┌──────────────────────┐        │
│  │ DBProviderRegistry   │  │ LLMProviderRegistry  │        │
│  │ (config-driven)      │  │ (config-driven)      │        │
│  └──────────┬───────────┘  └──────────┬───────────┘        │
│             │                         │                     │
│  ┌──────────▼──────────┐  ┌───────────▼──────────┐        │
│  │ Connector Interface │  │ LLMStrategy Interface │        │
│  │  - MySQLConnector   │  │  - OpenAICompatible   │        │
│  │  - PostgresConnector│  │  - LocalStrategy      │        │
│  │  - SQLServerConnector│  │  - (future: Anthropic)│        │
│  │  - SQLiteConnector  │  │                       │        │
│  └─────────────────────┘  └──────────────────────┘        │
└─────────────────────────────────────────────────────────────┘
            │                         │
            ▼                         ▼
┌─────────────────────┐   ┌─────────────────────┐
│  Config Files       │   │  SQLite / FileDB    │
│  (providers/*.json) │   │  (user instances)   │
└─────────────────────┘   └─────────────────────┘
```

## 3. Research Findings

### Existing DB Strategy Pattern
The `Connector` interface in `internal/service/db/connector.go` already implements the strategy pattern:
```go
type Connector interface {
    Connect(host string, port int, database, username, password string) (*sql.DB, error)
    Dialect() string
}
```
However, `ConnectorFactory` hardcodes the mapping from `db_type` string to implementation:
```go
func ConnectorFactory(dbType string) (Connector, error) {
    switch dbType {
    case "mysql": return &MySQLConnector{}, nil
    case "postgres": return &PostgresConnector{}, nil
    // ...
    }
}
```
**Finding**: The refactoring effort for DB is primarily factory/registry extraction, not interface creation.

### Existing LLM Architecture
The LLM subsystem (`internal/service/llm/`) consists of:
- `client.go`: Universal OpenAI-compatible HTTP client
- `registry.go`: Embedded read-only endpoint classification registry
- `validator.go`: Endpoint and API key validation
- `local.go`: Local model discovery (Ollama, etc.)

**Finding**: No strategy interface exists for LLM. All providers currently use the same OpenAI-compatible HTTP client. A new `LLMStrategy` interface must be created.

### Configuration System
`internal/repository/config_file.go` provides:
- Atomic writes with temp files and rename
- SHA-256 checksum validation
- Automatic backup (last 10)
- Owner-only permissions (0600)
- File watching via `fsnotify`

**Finding**: The existing config infrastructure can be extended or reused for provider configuration files.

### Model Configuration Storage
Model configs are stored in FileDB (`internal/repository/model.go`) with fields: `ID`, `Name`, `Provider`, `BaseURL`, `ModelIdentifier`, `Classification`, `ContextWindow`, `IsPreconfigured`, `IsEnabled`, `RequiresAuth`, `CustomHeaders`, `APIKeyKeyringID`.

**Finding**: The existing `ModelConfiguration` entity can be extended with a `ProviderType` reference to link with the strategy registry.

## 4. Technology Selections

| Component | Selection | Rationale |
|-----------|-----------|-----------|
| Strategy Interface | Go interfaces (native) | Already used for DB; zero dependency; idiomatic Go |
| Provider Config Format | JSON | Consistent with existing `config.json`; human-readable; schema-validatable |
| Config Storage | Filesystem (`providers/*.json`) | Matches user requirement for "configuration files"; allows hot-reload |
| Registry | In-memory map + file watcher | Simple, fast lookups; `fsnotify` already imported for config watching |
| Connection Metadata | Existing SQLite (`connection_profiles`) | No migration needed; credentials already in keyring |
| Model Metadata | Extend existing FileDB/SQLite | Minimize migration scope; add `provider_type_id` field |
| Frontend State | Zustand stores | Already used (`modelStore`, `settingsStore`); minimal changes |
| UI Framework | React + existing component library | Consistent with `LLMSettings.tsx` and `SettingsPanel.tsx` |

### Alternatives Considered
- **YAML for provider configs**: Rejected. Project already standardizes on JSON for all configuration.
- **Plugin/DLL system for strategies**: Rejected. Over-engineered for current scope; Go interfaces + config-driven registration satisfies the requirement.
- **Database-stored provider definitions**: Rejected. User explicitly requested configuration files; file-based approach also enables version control and easier debugging.

## 5. Data Model / Schema Changes

### New Entities

```mermaid
erDiagram
    PROVIDER_TYPE_CONFIG {
        string id PK "provider type identifier (e.g., mysql, openai)"
        string category "db | llm"
        string display_name "Human-readable name"
        string description "Optional help text"
        json schema "JSON Schema for provider config fields"
        json default_config "Default values"
        string strategy_impl "Strategy implementation identifier"
        bool is_builtin "true for built-in providers"
        bool is_enabled "Can be disabled by user"
    }

    ACTIVE_PROVIDER_STATE {
        string id PK "singleton record"
        string active_db_provider_type "Currently selected DB provider"
        string active_llm_provider_type "Currently selected LLM provider"
        timestamp updated_at
    }

    CONNECTION_PROFILE {
        string id PK
        string name
        string db_type FK "-> PROVIDER_TYPE_CONFIG.id"
        string host
        int port
        string database_name
        string username
        string keyring_key
        string sampling_config
        timestamp created_at
        timestamp updated_at
    }

    MODEL_CONFIGURATION {
        string id PK
        string name
        string provider_type FK "-> PROVIDER_TYPE_CONFIG.id"
        string base_url
        string model_identifier
        string classification
        int context_window
        bool is_preconfigured
        bool is_enabled
        bool requires_auth
        string custom_headers
        string api_key_keyring_id
        timestamp created_at
        timestamp updated_at
    }

    PROVIDER_TYPE_CONFIG ||--o{ CONNECTION_PROFILE : "db_type"
    PROVIDER_TYPE_CONFIG ||--o{ MODEL_CONFIGURATION : "provider_type"
```

### Schema Changes Required

#### SQLite (`connection_profiles` table)
**No structural changes** — `db_type` already exists and will reference `PROVIDER_TYPE_CONFIG.id` logically (no FK constraint needed for SQLite compatibility).

#### FileDB / SQLite (model configurations)
Add `ProviderType` field to `model.ModelConfiguration` to link with the strategy registry. Update repository methods to support filtering by provider type.

#### JSON Config (`config.json`)
Extend `AppConfigFile` with:
```json
{
  "active_providers": {
    "db": "postgres",
    "llm": "openai-compatible"
  }
}
```

## 6. API / Interface Design

### Backend Interfaces (Go)

#### DB Strategy Interface (Existing — No Changes)
```go
// internal/service/db/connector.go
package db

type Connector interface {
    Connect(host string, port int, database, username, password string) (*sql.DB, error)
    Dialect() string
}
```

#### LLM Strategy Interface (New)
```go
// internal/service/llm/strategy.go
package llm

type LLMStrategy interface {
    // Provider identification
    ProviderType() string
    DisplayName() string
    
    // Chat completion
    SendChat(config ProviderConfig, messages []ChatMessage, temperature float64, maxTokens int) (*ChatResponse, error)
    
    // Validation
    TestEndpoint(config ProviderConfig) error
    TestEndpointWithAuth(config ProviderConfig) error
    
    // Capabilities
    SupportsStreaming() bool
    SupportsFunctionCalling() bool
}

type ProviderConfig struct {
    BaseURL         string
    ModelIdentifier string
    APIKey          string
    CustomHeaders   map[string]string
    ExtraParams     map[string]interface{}
}
```

#### Provider Registry Interface (New)
```go
// internal/service/provider/registry.go
package provider

type Registry interface {
    // Loading
    LoadFromDirectory(dir string) error
    LoadFromFile(path string) error
    
    // Querying
    GetProvider(id string) (*ProviderTypeConfig, error)
    ListProviders(category string) []*ProviderTypeConfig
    ListEnabled(category string) []*ProviderTypeConfig
    
    // Runtime
    RegisterProvider(config *ProviderTypeConfig) error
    UnregisterProvider(id string) error
}

type ProviderTypeConfig struct {
    ID             string                 `json:"id"`
    Category       string                 `json:"category"` // "db" | "llm"
    DisplayName    string                 `json:"display_name"`
    Description    string                 `json:"description"`
    Schema         map[string]interface{} `json:"schema"`
    DefaultConfig  map[string]interface{} `json:"default_config"`
    StrategyImpl   string                 `json:"strategy_impl"`
    IsBuiltin      bool                   `json:"is_builtin"`
    IsEnabled      bool                   `json:"is_enabled"`
}
```

### Wails Bindings (New)

```go
// internal/app/provider.go

// ListAvailableDBProviders returns all enabled database provider types
func (a *App) ListAvailableDBProviders() ([]ProviderTypeDTO, error)

// ListAvailableLLMProviders returns all enabled LLM provider types
func (a *App) ListAvailableLLMProviders() ([]ProviderTypeDTO, error)

// GetActiveProviders returns the currently active DB and LLM provider types
func (a *App) GetActiveProviders() (*ActiveProvidersDTO, error)

// SetActiveDBProvider sets the active database provider type
func (a *App) SetActiveDBProvider(providerType string) error

// SetActiveLLMProvider sets the active LLM provider type
func (a *App) SetActiveLLMProvider(providerType string) error

// ValidateProviderConfig validates a provider configuration against its schema
func (a *App) ValidateProviderConfig(providerType string, config map[string]interface{}) error

// ReloadProviderRegistry forces a reload of provider configurations from disk
func (a *App) ReloadProviderRegistry() error
```

### Frontend Bindings (TypeScript)

```typescript
// frontend/src/lib/bindings.ts (generated by Wails)

export interface ProviderTypeDTO {
  id: string;
  displayName: string;
  description: string;
  category: 'db' | 'llm';
  schema: Record<string, unknown>;
  defaultConfig: Record<string, unknown>;
  isBuiltin: boolean;
  isEnabled: boolean;
}

export interface ActiveProvidersDTO {
  dbProvider: string;
  llmProvider: string;
}

export function ListAvailableDBProviders(): Promise<ProviderTypeDTO[]>;
export function ListAvailableLLMProviders(): Promise<ProviderTypeDTO[]>;
export function GetActiveProviders(): Promise<ActiveProvidersDTO>;
export function SetActiveDBProvider(providerType: string): Promise<void>;
export function SetActiveLLMProvider(providerType: string): Promise<void>;
export function ValidateProviderConfig(providerType: string, config: Record<string, unknown>): Promise<void>;
export function ReloadProviderRegistry(): Promise<void>;
```

## 7. Component Breakdown

### Backend Components

| Component | File(s) | Responsibility |
|-----------|---------|----------------|
| `ProviderTypeConfig` | `internal/model/provider.go` | DTO/entity for provider type metadata |
| `ProviderRegistry` | `internal/service/provider/registry.go` | Loads, caches, and queries provider configs from files |
| `DBProviderRegistry` | `internal/service/db/registry.go` | DB-specific registry wrapper; filters by category |
| `ConnectorFactory` (refactored) | `internal/service/db/connector.go` | Registry-driven connector instantiation |
| `LLMStrategy` | `internal/service/llm/strategy.go` | New interface for LLM provider abstraction |
| `OpenAICompatibleStrategy` | `internal/service/llm/openai_strategy.go` | Extracted from current `client.go` |
| `LLMProviderRegistry` | `internal/service/llm/registry.go` (refactored) | LLM-specific registry; merges embedded + external configs |
| `ProviderBindings` | `internal/app/provider.go` | Wails bindings for provider management |
| `ConfigFileRepository` (extended) | `internal/repository/config_file.go` | Add `active_providers` section validation |

### Frontend Components

| Component | File(s) | Responsibility |
|-----------|---------|----------------|
| `useProviderStore` | `frontend/src/stores/providerStore.ts` (new) | Zustand store for provider registry state |
| `ProviderSettings` | `frontend/src/components/settings/ProviderSettings.tsx` (new) | Master provider configuration panel |
| `DBProviderSelector` | `frontend/src/components/settings/DBProviderSelector.tsx` (new) | Database provider selection UI |
| `LLMSettings` (refactored) | `frontend/src/components/settings/LLMSettings.tsx` | Integrate with provider registry; show strategy-specific fields |
| `ProviderConfigForm` | `frontend/src/components/settings/ProviderConfigForm.tsx` (new) | Dynamic form rendered from JSON Schema |
| `SettingsPanel` (refactored) | `frontend/src/components/settings/SettingsPanel.tsx` | Add provider settings tab |

## 8. Development Phases / Milestones

### Phase 1: Foundation & Provider Registry (Priority: P0)
**Goal**: Create the shared provider registry infrastructure.
**Duration**: 2-3 days

Tasks:
1. Define `ProviderTypeConfig` and `ProviderRegistry` models (`internal/model/provider.go`)
2. Implement filesystem-based provider registry with JSON loading (`internal/service/provider/registry.go`)
3. Add JSON Schema validation for provider config files
4. Create default provider config files:
   - `providers/db/mysql.json`
   - `providers/db/postgres.json`
   - `providers/db/sqlserver.json`
   - `providers/db/sqlite.json`
5. Integrate registry loading into `App` initialization (`internal/app/app.go`)
6. Add `ReloadProviderRegistry` binding for manual refresh
7. Unit tests for registry loading, validation, and querying

**Deliverable**: Provider registry loads at startup; built-in DB providers available via bindings.

### Phase 2: Database Strategy Refactoring (Priority: P1)
**Goal**: Make DB connector factory registry-driven.
**Duration**: 2-3 days

Tasks:
1. Refactor `ConnectorFactory` to query `DBProviderRegistry` instead of hardcoded switch (`internal/service/db/connector.go`)
2. Ensure each connector implementation self-registers or is discoverable via config
3. Update connection validation (`internal/app/connection.go`) to use registry for valid type checking
4. Update `ConnectionCreate`, `ConnectionTest`, `ConnectionGetSchema` to work with dynamic providers
5. Add DB provider settings UI (`DBProviderSelector` component)
6. Add `active_db_provider` to `AppConfigFile` and persist via `SettingsBindings`
7. Integration tests: create connections for all provider types via registry

**Deliverable**: DB providers are fully config-driven; users can select DB type from dynamically populated list.

### Phase 3: LLM Strategy Refactoring (Priority: P1)
**Goal**: Create LLM strategy interface and make it config-driven.
**Duration**: 3-4 days

Tasks:
1. Define `LLMStrategy` interface (`internal/service/llm/strategy.go`)
2. Extract current `llm.Client` into `OpenAICompatibleStrategy` (`internal/service/llm/openai_strategy.go`)
3. Create `LocalStrategy` wrapper for local model endpoints
4. Implement `LLMProviderRegistry` that merges embedded registry + external config files
5. Create default LLM provider configs:
   - `providers/llm/openai-compatible.json`
   - `providers/llm/local.json`
6. Refactor `AppModelBindings` to use strategy registry instead of direct `llm.Client`
7. Update `Generator` to route through strategy interface
8. Refactor `LLMSettings.tsx` to display providers from registry with dynamic config forms
9. Add `active_llm_provider` to `AppConfigFile`
10. Unit tests for each strategy; integration tests for model switching

**Deliverable**: LLM providers use strategy pattern; settings UI shows dynamic provider list.

### Phase 4: Runtime Switching & Polish (Priority: P2)
**Goal**: Enable runtime provider switching without restart.
**Duration**: 2 days

Tasks:
1. Implement hot-reload for provider configs using existing `fsnotify` watcher
2. Ensure active strategy instances are recreated when provider switches
3. Handle in-flight operations gracefully (complete with old provider or cancel with notification)
4. Add frontend toast/notification for provider switch success/failure
5. Implement provider config validation in UI with real-time feedback
6. Add "Test Connection" / "Test Endpoint" buttons for DB and LLM providers
7. Accessibility: keyboard navigation, screen reader announcements for provider changes

**Deliverable**: Users can switch providers at runtime; changes take effect within 5 seconds.

### Phase 5: Testing & Validation (Priority: P1)
**Goal**: Comprehensive test coverage and regression validation.
**Duration**: 2-3 days

Tasks:
1. Unit tests for all new components (>80% coverage target)
2. Integration tests for provider registration → discovery → selection → execution flow
3. Backward compatibility tests: existing connections and model configs continue to work
4. Performance benchmarks: registry loading, provider switching latency
5. Security audit: ensure credentials never leak through provider configs
6. Manual QA: test all 4 DB connectors + OpenAI/local LLM via settings UI

**Deliverable**: All tests pass; zero data loss; performance meets success criteria.

## 9. Testing Strategy

### Unit Tests
- **Provider Registry**: Load valid/invalid configs, handle missing files, duplicate IDs, schema validation
- **DB Connector Factory**: Verify all registered connectors are instantiable, unknown types return error
- **LLM Strategies**: Mock HTTP responses for each strategy type; test error handling
- **Config Validation**: Active provider fields pass/fail validation

### Integration Tests
- **End-to-end flow**: Drop a new provider config → reload registry → select in UI → execute query/chat
- **Migration**: Verify existing `connection_profiles` and `ModelConfiguration` records work after refactoring
- **Hot-reload**: Modify provider config file externally → verify frontend receives update

### Regression Tests
- Execute existing test suites for:
  - `internal/service/db/*`
  - `internal/service/llm/*`
  - `internal/app/connection.go`
  - `internal/app/model.go`
- Verify all existing Wails bindings remain functional

### Performance Tests
- Registry load time: must complete in <100ms for ≤20 provider configs
- Provider switch latency: must complete in <5 seconds (per SC-006)
- Memory overhead: registry must not increase baseline memory by >5MB

## 10. Deployment & Rollout

### Migration Strategy
1. **Zero-downtime**: This is a desktop application; rollout is via new binary release.
2. **Auto-migration on first run**:
   - Create `providers/` directory with built-in config files
   - Existing `connection_profiles` and model configs remain untouched
   - Set default active providers based on existing `LLMConfig.Provider` and most-used `db_type`
3. **Backward compatibility**: If provider config files are missing, fall back to hardcoded built-ins with warning log.

### Rollback Plan
- If critical issues are found, users can downgrade to previous binary
- Data (SQLite, FileDB, keyring) is preserved across versions
- Provider config files are additive; removing them simply reduces available options

## 11. Risk Assessment & Mitigation

| Risk | Likelihood | Impact | Mitigation |
|------|------------|--------|------------|
| Breaking existing DB connections during refactor | Medium | High | Maintain hardcoded fallback in `ConnectorFactory` for built-in types; extensive integration testing |
| LLM strategy abstraction adds latency | Low | Medium | Strategy instances are cached; benchmark before/after; optimize hot paths |
| JSON Schema too restrictive for future providers | Medium | Medium | Use permissive schema with `additionalProperties: true`; version provider config format |
| Frontend dynamic forms complex to maintain | Medium | Low | Use established form libraries (React Hook Form + JSON Schema); keep schema simple |
| Credential leakage in provider configs | Low | Critical | Schema explicitly rejects credential fields; validate no secrets in config; audit logs for config changes |
| File permissions on provider configs | Low | High | Apply same 0600 permissions as `config.json`; validate on load |

## 12. Open Questions / Out of Scope

### Open Questions
1. Should custom provider configs be user-editable via the UI, or only via filesystem?
   - *Recommendation*: Filesystem-only for v1; UI editing adds significant complexity.
2. Should provider configs support remote URLs (downloaded from a central registry)?
   - *Recommendation*: Out of scope for v1; future enhancement.
3. How should we handle DB driver dependencies (e.g., `lib/pq`, `go-mssqldb`) for dynamically loaded providers?
   - *Recommendation*: Built-in drivers remain compiled-in; custom providers must use available drivers or document dependency requirements.

### Out of Scope
- Plugin/DLL system for truly external provider implementations
- Remote provider registry download/update mechanism
- UI-based provider config editor (filesystem only)
- Multi-tenant or per-user provider configurations
- Provider usage analytics or metering
- Automatic provider discovery from network (e.g., mDNS for local models)

## 13. Effort Estimation

| Phase | Estimated Effort |
|-------|-----------------|
| Phase 1: Foundation & Registry | 2-3 dev-days |
| Phase 2: DB Refactoring | 2-3 dev-days |
| Phase 3: LLM Refactoring | 3-4 dev-days |
| Phase 4: Runtime Switching | 2 dev-days |
| Phase 5: Testing & Validation | 2-3 dev-days |
| **Total** | **11-15 dev-days** |

## 14. Contracts

See `contracts/` directory for detailed interface specifications:
- `contracts/provider-registry.md` — Provider registry interface and config schema
- `contracts/llm-strategy.md` — LLM strategy interface specification
- `contracts/wails-bindings.md` — Frontend-backend binding contracts
