# Data Model: LLM Support

**Feature**: LLM Support  
**Date**: 2026-05-23  
**Spec**: [spec.md](spec.md)

## Entity Overview

```
ModelConfiguration 1--* ConversationMessage
ModelConfiguration 1--1 APIKey (optional, for paid models)
ModelConfiguration *--1 RegistryEntry (optional, for classification)
```

## Entity Definitions

### ModelConfiguration

Represents a user-defined or pre-configured LLM endpoint.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| ID | string (UUID) | Yes | Unique identifier |
| Name | string | Yes | Display name in dropdown (e.g., "GPT-4", "Local Llama 3") |
| Provider | string | Yes | Provider type: `remote`, `local` |
| BaseURL | string | Conditional | API base URL for remote models (e.g., `https://api.openai.com/v1`) |
| ModelIdentifier | string | Yes | Model identifier sent to API (e.g., `gpt-4`, `llama3:8b`) |
| Classification | string | Yes | `free`, `paid`, or `local` |
| ContextWindow | int | No | Maximum context window in tokens (default: 4096) |
| IsPreconfigured | bool | Yes | Whether this is a built-in default (true) or user-added (false) |
| IsEnabled | bool | Yes | Whether the configuration is active |
| RequiresAuth | bool | Yes | Whether API key is required |
| APIKeyKeyringID | string | Conditional | Reference to keyring entry for API key (null for free/local) |
| CreatedAt | timestamp | Yes | Creation time |
| UpdatedAt | timestamp | Yes | Last update time |

**Validation Rules**:
- If `Provider` == `remote`, `BaseURL` must be a valid HTTP(S) URL
- If `Classification` == `paid`, `RequiresAuth` must be true and `APIKeyKeyringID` must be non-empty when active
- `ModelIdentifier` must be non-empty and unique within the same `BaseURL`
- `Name` must be unique across all configurations

**State Transitions**:
```
[created] → [enabled]  (after validation passes)
[enabled] → [disabled] (user action or endpoint failure)
[disabled] → [enabled] (user action)
[enabled] → [error]    (endpoint unreachable or auth failure)
[error] → [enabled]    (user fixes configuration)
```

### APIKey

Represents an encrypted API key stored in the keyring.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| KeyringID | string | Yes | Unique identifier in keyring (format: `model_<uuid>_apikey`) |
| ModelConfigID | string | Yes | Reference to ModelConfiguration.ID |
| CreatedAt | timestamp | Yes | Creation time |
| UpdatedAt | timestamp | Yes | Last update time |

**Storage**: Encrypted via KeyringService (AES-256-GCM file encryption in `~/.dataagent/secrets/`)

**Access Pattern**:
- Backend only - never exposed to frontend
- Retrieved by `KeyringService.Get(keyringID)` when making API calls
- Deleted when ModelConfiguration is deleted

### ConversationMessage

Represents a single message in a chat conversation, tagged with the generating model.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| ID | string (UUID) | Yes | Unique identifier |
| SessionID | string | Yes | Conversation session identifier |
| Role | string | Yes | `user`, `assistant`, or `system` |
| Content | string | Yes | Message content |
| ModelConfigID | string | Yes | Reference to ModelConfiguration that generated this message |
| SQL | string | No | Generated SQL (for assistant messages in text2sql mode) |
| ResultSnapshot | []byte | No | Serialized query result |
| PipelineSteps | JSON | No | Processing pipeline steps |
| CreatedAt | timestamp | Yes | Creation time |

**Notes**:
- This extends the existing `ChatMessage` frontend type and `QuerySession` backend model
- `ModelConfigID` is the new field added by this feature
- Existing messages without `ModelConfigID` default to the system's default model

### RegistryEntry

Represents a known free endpoint in the built-in registry.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| BaseURL | string | Yes | API base URL pattern |
| ModelIdentifier | string | Yes | Model identifier |
| Classification | string | Yes | `free` or `paid` |
| ProviderName | string | No | Human-readable provider name |
| Notes | string | No | Additional information |
| LastVerified | timestamp | No | When this entry was last confirmed |

**Storage**: Static JSON file embedded in application binary, cached in `~/.dataagent/models/registry.json`

**Update Strategy**:
- Shipped with application releases
- Can be refreshed manually by user (download latest from project repository)
- Not blocking - if unavailable, user can manually classify models

## Storage Implementation

### Backend (Go)

**ModelConfiguration Repository**:
```go
type ModelConfigRepository struct {
    db *FileDB
}

func (r *ModelConfigRepository) Save(config *model.ModelConfiguration) error
func (r *ModelConfigRepository) Get(id string) (*model.ModelConfiguration, error)
func (r *ModelConfigRepository) List() ([]*model.ModelConfiguration, error)
func (r *ModelConfigRepository) Delete(id string) error
func (r *ModelConfigRepository) ListPreconfigured() ([]*model.ModelConfiguration, error)
```

**Storage Path**: `~/.dataagent/models/model-<id>.json`

### Frontend (TypeScript)

**ModelStore**:
```typescript
interface ModelState {
  configurations: ModelConfiguration[]
  activeModelId: string | null
  isLoading: boolean
  error: string | null
  localModels: LocalModelInfo[]
}

interface ModelConfiguration {
  id: string
  name: string
  provider: 'remote' | 'local'
  baseUrl?: string
  modelIdentifier: string
  classification: 'free' | 'paid' | 'local'
  contextWindow: number
  isPreconfigured: boolean
  isEnabled: boolean
  requiresAuth: boolean
}
```

## Data Flow

### Adding a Paid Remote Model

1. User fills form: Name, Base URL, Model Identifier, marks as Paid
2. Frontend sends to backend via `AddModelConfiguration`
3. Backend creates `ModelConfiguration` with `RequiresAuth: true`
4. Backend prompts for API key
5. User enters API key
6. Backend validates: test request to `BaseURL` with API key
7. Backend stores API key via `KeyringService.Set("model_<id>_apikey", key)`
8. Backend updates `ModelConfiguration.APIKeyKeyringID`
9. Backend returns saved configuration to frontend

### Switching Models Mid-Conversation

1. User selects different model from dropdown
2. Frontend calls `SetActiveModel(modelId)`
3. Backend retrieves conversation history for current session
4. Backend calculates token count of history using tiktoken-go
5. If token count > new model's context window:
   - Return warning to frontend
   - Frontend shows warning modal
6. Backend updates active model for session
7. Frontend updates `activeModelId` in store
8. Next message sent uses new model with full conversation history

### Local Model Detection

1. On app startup, backend scans for local models:
   - Ollama: GET `http://localhost:11434/api/tags`
   - Other: Check configured local endpoints
2. For each detected model, create `ModelConfiguration` with:
   - `Provider: "local"`
   - `Classification: "local"`
   - `IsPreconfigured: false`
   - `BaseURL: "http://localhost:11434"` (for Ollama)
3. Save to FileDB
4. Frontend receives list via `ListModelConfigurations`
