# Contract: LLM Strategy Interface

## Overview
Defines the strategy interface that all LLM provider implementations must satisfy. This enables pluggable LLM backends without modifying core application logic.

## Interface Definition

```go
package llm

// LLMStrategy defines the contract for all LLM provider implementations
type LLMStrategy interface {
    // Provider identification
    ProviderType() string
    DisplayName() string
    
    // Chat completion sends messages and returns response
    // Implementation must handle HTTP transport, auth, retries, and timeouts
    SendChat(
        config ProviderConfig,
        messages []ChatMessage,
        temperature float64,
        maxTokens int,
    ) (*ChatResponse, error)
    
    // Validation methods
    TestEndpoint(config ProviderConfig) error
    TestEndpointWithAuth(config ProviderConfig) error
    
    // Capability queries
    SupportsStreaming() bool
    SupportsFunctionCalling() bool
}

// ProviderConfig contains instance-level configuration for an LLM provider
type ProviderConfig struct {
    BaseURL         string
    ModelIdentifier string
    APIKey          string
    CustomHeaders   map[string]string
    ExtraParams     map[string]interface{}
}

// ChatMessage and ChatResponse reuse existing types from client.go
```

## Strategy Implementations

### 1. OpenAICompatibleStrategy

**File**: `internal/service/llm/openai_strategy.go`

**Behavior**:
- Sends HTTP POST to `{base_url}/chat/completions`
- Request body follows OpenAI chat completion schema
- Supports custom headers and API key authentication
- Response parsing follows OpenAI chat completion response schema

**Configuration Fields**:
- `base_url` (required): Provider endpoint URL
- `model_identifier` (required): Model name/ID
- `temperature` (optional): 0.0 - 2.0
- `max_tokens` (optional): Max completion tokens

### 2. LocalStrategy

**File**: `internal/service/llm/local_strategy.go`

**Behavior**:
- Wraps OpenAI-compatible local endpoints (Ollama, LM Studio, etc.)
- No API key required by default
- May support custom headers for local auth

**Configuration Fields**:
- `base_url` (required): Local endpoint (e.g., `http://localhost:11434`)
- `model_identifier` (required): Local model name

### 3. Future: AnthropicStrategy

**File**: `internal/service/llm/anthropic_strategy.go` (future)

**Behavior**:
- Sends HTTP POST to Anthropic Messages API
- Different request/response schema from OpenAI
- Requires `x-api-key` header

## Error Handling

All strategies must return structured errors:
- `ErrEndpointUnreachable`: Connection failed
- `ErrAuthFailed`: Invalid API key or credentials
- `ErrRateLimited`: Rate limit exceeded (if detectable)
- `ErrInvalidResponse`: Response parsing failed
- `ErrModelNotFound`: Model identifier not found at endpoint

## Performance Requirements

- `SendChat` must complete within 60 seconds (matching current client timeout)
- `TestEndpoint` must complete within 10 seconds
- Strategy instances must be reusable and thread-safe
