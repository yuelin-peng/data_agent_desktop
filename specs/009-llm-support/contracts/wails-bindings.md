# Contracts: LLM Support Wails Bindings

**Feature**: LLM Support  
**Date**: 2026-05-23

## Overview

This document defines the Wails binding contracts between the Go backend (`internal/app/`) and the React frontend (`frontend/src/`).

All methods are exported on the `App` struct in `internal/app/` and automatically bound by Wails v3.

## Backend → Frontend Contracts

### Model Configuration Management

```go
// ModelConfigDTO represents a model configuration for frontend consumption
// Sensitive fields (API keys) are NEVER included
type ModelConfigDTO struct {
    ID              string `json:"id"`
    Name            string `json:"name"`
    Provider        string `json:"provider"`        // "remote" | "local"
    BaseURL         string `json:"baseUrl,omitempty"`
    ModelIdentifier string `json:"modelIdentifier"`
    Classification  string `json:"classification"`  // "free" | "paid" | "local"
    ContextWindow   int    `json:"contextWindow"`
    IsPreconfigured bool   `json:"isPreconfigured"`
    IsEnabled       bool   `json:"isEnabled"`
    RequiresAuth    bool   `json:"requiresAuth"`
}

// AddModelConfiguration creates a new model configuration
// Returns the created configuration without API key
func (a *App) AddModelConfiguration(name, provider, baseUrl, modelIdentifier, classification string, contextWindow int) (*ModelConfigDTO, error)

// UpdateModelConfiguration updates an existing configuration
func (a *App) UpdateModelConfiguration(id, name, baseUrl, modelIdentifier string, contextWindow int) (*ModelConfigDTO, error)

// DeleteModelConfiguration removes a configuration and its API key
func (a *App) DeleteModelConfiguration(id string) error

// ListModelConfigurations returns all configurations
func (a *App) ListModelConfigurations() ([]*ModelConfigDTO, error)

// GetModelConfiguration returns a single configuration by ID
func (a *App) GetModelConfiguration(id string) (*ModelConfigDTO, error)

// SetModelEnabled enables or disables a configuration
func (a *App) SetModelEnabled(id string, enabled bool) error
```

### API Key Management

```go
// SetModelAPIKey stores an API key for a paid model configuration
// The key is encrypted and never returned to the frontend
func (a *App) SetModelAPIKey(modelConfigID, apiKey string) error

// ValidateModelAPIKey tests an API key against the configured endpoint
// Returns nil if valid, error with details if invalid
func (a *App) ValidateModelAPIKey(modelConfigID string) error

// RemoveModelAPIKey deletes the stored API key for a configuration
func (a *App) RemoveModelAPIKey(modelConfigID string) error
```

### Local Model Discovery

```go
// LocalModelInfo represents a detected local model
type LocalModelInfo struct {
    Name       string `json:"name"`
    Provider   string `json:"provider"`   // "ollama" | "generic"
    BaseURL    string `json:"baseUrl"`
    Size       string `json:"size,omitempty"`
    IsRunning  bool   `json:"isRunning"`
}

// DiscoverLocalModels scans for available local models
func (a *App) DiscoverLocalModels() ([]*LocalModelInfo, error)

// ImportLocalModel creates a ModelConfiguration from a detected local model
func (a *App) ImportLocalModel(name, provider, baseUrl string) (*ModelConfigDTO, error)
```

### Model Selection & Chat Integration

```go
// SetActiveModel sets the currently selected model for chat
func (a *App) SetActiveModel(modelConfigID string) error

// GetActiveModel returns the currently selected model
func (a *App) GetActiveModel() (*ModelConfigDTO, error)

// SwitchModel mid-conversation with context preservation
// Returns warning if context window would be exceeded
func (a *App) SwitchModel(sessionID, newModelConfigID string) (*SwitchModelResult, error)

type SwitchModelResult struct {
    Success      bool   `json:"success"`
    Warning      string `json:"warning,omitempty"`
    NewModel     *ModelConfigDTO `json:"newModel"`
    ContextTokens int   `json:"contextTokens"`
    MaxTokens    int    `json:"maxTokens"`
}
```

### Registry Management

```go
// RefreshRegistry updates the local cache of the free endpoint registry
func (a *App) RefreshRegistry() error

// GetRegistryVersion returns the current registry version
func (a *App) GetRegistryVersion() (string, error)

// ClassifyEndpoint checks the registry for a known classification
// Returns "free", "paid", or "unknown"
func (a *App) ClassifyEndpoint(baseUrl, modelIdentifier string) (string, error)
```

## Frontend Store Interface

```typescript
// frontend/src/stores/modelStore.ts

interface ModelState {
  configurations: ModelConfigDTO[]
  activeModelId: string | null
  localModels: LocalModelInfo[]
  isLoading: boolean
  error: string | null
  registryVersion: string | null
}

interface ModelStore {
  // State
  configurations: ModelConfigDTO[]
  activeModelId: string | null
  localModels: LocalModelInfo[]
  isLoading: boolean
  error: string | null
  
  // Actions
  loadConfigurations(): Promise<void>
  addConfiguration(config: NewModelConfig): Promise<ModelConfigDTO>
  updateConfiguration(id: string, updates: Partial<ModelConfigDTO>): Promise<ModelConfigDTO>
  deleteConfiguration(id: string): Promise<void>
  setActiveModel(id: string): Promise<void>
  setApiKey(modelId: string, apiKey: string): Promise<void>
  validateApiKey(modelId: string): Promise<boolean>
  discoverLocalModels(): Promise<LocalModelInfo[]>
  importLocalModel(model: LocalModelInfo): Promise<ModelConfigDTO>
  refreshRegistry(): Promise<void>
  
  // Computed
  freeModels: ModelConfigDTO[]
  paidModels: ModelConfigDTO[]
  localModelConfigs: ModelConfigDTO[]
  activeModel: ModelConfigDTO | null
}
```

## Event Contracts

Wails Events (backend → frontend push):

```
Event: "model:local:discovered"
Payload: { models: LocalModelInfo[] }
Description: Fired when local models are detected on startup

Event: "model:registry:updated"
Payload: { version: string }
Description: Fired when registry is successfully refreshed

Event: "model:config:changed"
Payload: { id: string, action: "created" | "updated" | "deleted" | "enabled" | "disabled" }
Description: Fired when any model configuration changes
```

## Error Response Format

All errors follow the existing structured JSON format:

```json
{
  "code": 4001,
  "message": "Model configuration invalid",
  "detail": "Base URL must be a valid HTTP(S) URL"
}
```

Error Code Ranges:
- `4000-4099`: Model configuration errors
- `4100-4199`: API key errors
- `4200-4299`: Local model discovery errors
- `4300-4399`: Registry errors
- `4400-4499`: Model switching errors
