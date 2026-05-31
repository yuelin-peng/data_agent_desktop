# Contract: Provider Registry

## Overview
Defines the provider type configuration schema and registry interface for discovering database and LLM providers from external JSON configuration files.

## Provider Config File Schema

```json
{
  "$schema": "http://json-schema.org/draft-07/schema#",
  "type": "object",
  "required": ["id", "category", "display_name", "strategy_impl"],
  "properties": {
    "id": {
      "type": "string",
      "description": "Unique provider type identifier (e.g., mysql, openai-compatible)"
    },
    "category": {
      "type": "string",
      "enum": ["db", "llm"],
      "description": "Provider category"
    },
    "display_name": {
      "type": "string",
      "description": "Human-readable name shown in UI"
    },
    "description": {
      "type": "string",
      "description": "Optional help text"
    },
    "schema": {
      "type": "object",
      "description": "JSON Schema for instance-level configuration fields"
    },
    "default_config": {
      "type": "object",
      "description": "Default values for configuration fields"
    },
    "strategy_impl": {
      "type": "string",
      "description": "Identifier mapping to Go strategy implementation"
    },
    "is_builtin": {
      "type": "boolean",
      "default": false,
      "description": "True for providers shipped with the application"
    },
    "is_enabled": {
      "type": "boolean",
      "default": true,
      "description": "Whether this provider can be selected by users"
    }
  },
  "additionalProperties": false
}
```

## Example: DB Provider Config

```json
{
  "id": "postgres",
  "category": "db",
  "display_name": "PostgreSQL",
  "description": "Open-source relational database",
  "schema": {
    "type": "object",
    "properties": {
      "host": { "type": "string" },
      "port": { "type": "integer", "default": 5432 },
      "database": { "type": "string" },
      "username": { "type": "string" },
      "ssl_mode": { "type": "string", "enum": ["disable", "prefer", "require"], "default": "prefer" }
    },
    "required": ["host", "database"]
  },
  "default_config": {
    "port": 5432,
    "ssl_mode": "prefer"
  },
  "strategy_impl": "postgres",
  "is_builtin": true,
  "is_enabled": true
}
```

## Example: LLM Provider Config

```json
{
  "id": "openai-compatible",
  "category": "llm",
  "display_name": "OpenAI Compatible",
  "description": "Any provider using the OpenAI API format",
  "schema": {
    "type": "object",
    "properties": {
      "base_url": { "type": "string", "format": "uri" },
      "model_identifier": { "type": "string" },
      "temperature": { "type": "number", "minimum": 0, "maximum": 2, "default": 0.7 },
      "max_tokens": { "type": "integer", "default": 2048 }
    },
    "required": ["base_url", "model_identifier"]
  },
  "default_config": {
    "temperature": 0.7,
    "max_tokens": 2048
  },
  "strategy_impl": "openai-compatible",
  "is_builtin": true,
  "is_enabled": true
}
```

## Registry Interface

```go
package provider

type Registry interface {
    LoadFromDirectory(dir string) error
    LoadFromFile(path string) error
    GetProvider(id string) (*ProviderTypeConfig, error)
    ListProviders(category string) []*ProviderTypeConfig
    ListEnabled(category string) []*ProviderTypeConfig
    RegisterProvider(config *ProviderTypeConfig) error
    UnregisterProvider(id string) error
}
```

## Error Codes

- `ErrProviderNotFound`: Provider ID does not exist in registry
- `ErrProviderConfigInvalid`: Config file fails schema validation
- `ErrProviderDuplicate`: Provider ID already registered
- `ErrProviderCategoryMismatch`: Requested category does not match provider category
