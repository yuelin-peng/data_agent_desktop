# Wails Binding Contracts

**Feature**: Fix Free LLM Authentication Error Handling  
**Date**: 2026-05-31

## Updated Bindings

### AppModelBindings (`internal/app/model.go`)

#### ListModelConfigurations

**Existing binding** — returns `[]model.ModelConfigDTO`.

**Change**: The returned DTO now includes the `apiKeyUrl` field for pre-configured models.

**Response DTO**:
```typescript
interface ModelConfigDTO {
  id: string
  name: string
  provider: string
  baseUrl?: string
  modelIdentifier: string
  classification: 'free' | 'paid' | 'local'
  contextWindow?: number
  isPreconfigured: boolean
  isEnabled: boolean
  requiresAuth: boolean
  apiKeyUrl?: string        // NEW
  customHeaders?: string
}
```

---

### AppBindings (`internal/app/app.go`) — NEW Methods

#### ValidateLLMCredentials

Pre-flight validation that checks keyring presence and optionally pings the provider.

```go
// ValidateLLMCredentials checks if the active model's credentials are valid
// Returns nil on success, or an LLMAuthError on failure
func (a *App) ValidateLLMCredentials(modelConfigID string) error
```

**Frontend signature**:
```typescript
function ValidateLLMCredentials(modelConfigID: string): Promise<void>
```

**Error responses** (structured JSON):
- `4601` — Missing API key
- `4602` — Invalid API key  
- `4603` — Rate limit exceeded
- `4604` — Provider error

**Example error response**:
```json
{
  "code": 4601,
  "message": "This model requires an API key. Visit the provider's website to get a free API key.",
  "detail": "No API key found in keyring for model_config_abc123"
}
```

---

### AppChatBindings (`internal/app/chat.go`) — Updated Error Handling

All chat methods that trigger LLM calls (e.g., `SendMessage`, `StreamMessage`) now return the new 4600-range error codes instead of raw HTTP errors.

**Before**:
```
LLM.Generate failed: LLM generation failed: API returned status 401: Authentication Fails (governor).
```

**After**:
```json
{
  "code": 4602,
  "message": "Authentication failed. Please check that your API key is correct and has not expired.",
  "detail": "DeepSeek returned 401: Authentication Fails (governor)"
}
```

---

## Internal Service Contracts

### LLM Service (`internal/service/llm/`)

#### AuthValidator

```go
type AuthValidator interface {
    // Validate checks credentials for the given model configuration.
    // Returns an AuthErrorClassification and optional error.
    // If the ping times out, returns NetworkTimeout with nil error (non-blocking).
    Validate(configID string) (AuthErrorClassification, error)
}
```

#### ErrorClassifier

```go
type ErrorClassifier interface {
    // Classify maps an HTTP response or error string to an AuthErrorClassification.
    Classify(statusCode int, errorBody string) AuthErrorClassification
    
    // RegisterMapping adds a provider-specific error pattern.
    RegisterMapping(pattern string, classification AuthErrorClassification, providerHint string)
}
```

#### Client.SendChat (updated behavior)

```go
func (c *Client) SendChat(
    baseURL, modelIdentifier, apiKey string,
    messages []ChatMessage,
    temperature float64, maxTokens int,
    headers map[string]string,
) (*ChatResponse, error)
```

**Updated behavior**: Before executing the HTTP request, `SendChat` now calls `AuthValidator.Validate` if the caller has not already done so. This ensures the pre-flight check is enforced even when callers bypass the validator.

---

## Frontend Contracts

### Error Handling Convention

All LLM auth errors share the same structured shape. The frontend SHOULD:

1. Check `error.code` against the 4600-4699 range
2. Display `error.message` to the user
3. Log `error.detail` to the console for debugging
4. Never display raw `error.detail` to end users

**React example**:
```typescript
try {
  await SendMessage(sessionId, content)
} catch (err: any) {
  if (err.code >= 4601 && err.code <= 4604) {
    showAuthError(err.message)  // User-friendly
    console.error(err.detail)   // Technical
  } else {
    showGenericError(err.message)
  }
}
```

### Settings Panel Contract

The LLM settings component (`LLMSettings.tsx`) receives `ModelConfigDTO` objects and MUST:

1. Render `apiKeyUrl` as a clickable link when `classification === 'free'`
2. Show the link text: "Get your free API key at [provider name]"
3. Hide the link when `apiKeyUrl` is empty or `classification !== 'free'`
