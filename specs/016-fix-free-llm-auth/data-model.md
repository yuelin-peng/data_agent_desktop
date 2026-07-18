# Data Model: Fix Free LLM Authentication Error Handling

**Feature**: Fix Free LLM Authentication Error Handling  
**Date**: 2026-05-31

## Updated Entities

### ModelConfiguration

Represents a configured LLM endpoint. Extended with `APIKeyURL` to support provider-specific guidance in settings.

| Field | Type | Description | Nullable |
|-------|------|-------------|----------|
| ID | string | UUID primary key | No |
| Name | string | Display name (e.g., "DeepSeek Chat") | No |
| Provider | string | "remote", "local" | No |
| BaseURL | string | API base URL (e.g., "https://api.deepseek.com/v1") | Yes |
| ModelIdentifier | string | Model name passed to API (e.g., "deepseek-chat") | No |
| Classification | string | "free", "paid", "local" | No |
| ContextWindow | int | Max tokens supported | Yes |
| IsPreconfigured | bool | true if shipped with app | No |
| IsEnabled | bool | Whether user has activated it | No |
| RequiresAuth | bool | Whether an API key is needed | No |
| APIKeyKeyringID | string | Keyring reference for credentials | Yes |
| **APIKeyURL** | **string** | **Link to provider's API key page (NEW)** | **Yes** |
| CustomHeaders | string | JSON-encoded custom headers | Yes |
| CreatedAt | time.Time | Record creation timestamp | No |
| UpdatedAt | time.Time | Last update timestamp | No |

**Validation Rules**:
- `APIKeyURL` must be a valid HTTPS URL when present
- `Classification` must be one of: "free", "paid", "local"
- `RequiresAuth` must be true for all "free" and "paid" classifications

**Relationships**:
- References Credential Store via `APIKeyKeyringID`
- Referenced by ChatSession (indirectly, through active model selection)

---

### PreconfiguredModelRegistryEntry

Represents a single entry in the embedded `registry_data.json`. Updated with `api_key_url` field.

| Field | Type | Description |
|-------|------|-------------|
| BaseURL | string | API base URL |
| ModelName | string | Model identifier |
| Classification | string | "free", "paid", "local" |
| ProviderName | string | Human-readable provider name |
| **APIKeyURL** | **string** | **Link to provider's API key page (NEW)** |
| Notes | string | Optional provider-specific notes |

**Migration Note**: On app startup, existing `ModelConfiguration` records are synchronized from the registry. Records with `IsPreconfigured = true` will have their `APIKeyURL` updated to match the registry value.

---

## New Entities

### AuthErrorClassification

Internal enumeration used by the error classifier. Not persisted to storage.

| Value | Description |
|-------|-------------|
| MissingCredentials | API key is not configured in keyring |
| InvalidCredentials | API key is present but rejected by provider |
| RateLimited | Provider rejected request due to quota/rate limits |
| ProviderError | Unclassified provider error (5xx, network failure) |
| NetworkTimeout | Pre-flight ping timed out (non-blocking) |

---

### ProviderErrorMapping

Maps provider-specific error strings to `AuthErrorClassification`. Stored as an in-memory lookup table, not in database.

| Field | Type | Description |
|-------|------|-------------|
| Pattern | string | Substring or regex pattern to match in error response |
| Classification | AuthErrorClassification | Target classification |
| ProviderHint | string | Optional provider name for context |

**Initial mappings**:

| Pattern | Classification | ProviderHint |
|---------|----------------|--------------|
| "Authentication Fails (governor)" | InvalidCredentials | DeepSeek |
| "invalid_api_key" | InvalidCredentials | Generic |
| "insufficient_quota" | RateLimited | Generic |
| "rate_limit_exceeded" | RateLimited | Generic |
| "401" | InvalidCredentials | Generic (HTTP status fallback) |
| "403" | InvalidCredentials | Generic (HTTP status fallback) |
| "429" | RateLimited | Generic (HTTP status fallback) |

---

### LLMAuthError

Structured error returned by the backend. Transported via Wails bindings to the frontend.

| Field | Type | Description |
|-------|------|-------------|
| Code | int | Error code (4601-4604 range) |
| Message | string | User-friendly error message |
| Detail | string | Optional technical detail for debugging |
| Classification | AuthErrorClassification | Internal classification |

**Error code mapping**:

| Code | Classification | Default Message |
|------|----------------|-----------------|
| 4601 | MissingCredentials | "This model requires an API key. Visit the provider's website to get a free API key." |
| 4602 | InvalidCredentials | "Authentication failed. Please check that your API key is correct and has not expired." |
| 4603 | RateLimited | "Rate limit exceeded. The free tier has usage limits. Please wait a moment and try again, or consider upgrading your plan." |
| 4604 | ProviderError | "The LLM provider is experiencing issues. Please try again in a moment." |

---

## Entity Relationship Diagram

```
┌──────────────────────┐         ┌─────────────────────┐
│  ModelConfiguration  │────────▶│   Credential Store  │
│  (SQLite)            │  1:1    │   (OS Keyring)      │
└──────────────────────┘         └─────────────────────┘
         │
         │ references
         ▼
┌──────────────────────┐
│ PreconfiguredModel   │
│ RegistryEntry        │
│ (registry_data.json) │
└──────────────────────┘

┌──────────────────────┐
│ AuthErrorClassification │
│ (in-memory enum)     │
└──────────────────────┘
         ▲
         │ produces
┌──────────────────────┐
│ ProviderErrorMapping │
│ (in-memory lookup)   │
└──────────────────────┘
         │
         ▼
┌──────────────────────┐
│ LLMAuthError         │
│ (transport DTO)      │
└──────────────────────┘
```

## State Transitions

### LLM Request Lifecycle

```
[User triggers LLM feature]
    ↓
[AuthValidator.validate()]
    ↓
    ├─ Keyring empty? ──▶ [LLMAuthError: MissingCredentials] ──▶ [Block request]
    ↓
    ├─ Ping timeout? ───▶ [Skip ping, proceed]
    ↓
    ├─ Ping rejected? ──▶ [LLMAuthError: InvalidCredentials] ──▶ [Block request]
    ↓
[Client.SendChat()]
    ↓
    ├─ HTTP 401/403? ───▶ [LLMAuthError: InvalidCredentials] ──▶ [Show error]
    ↓
    ├─ HTTP 429? ───────▶ [LLMAuthError: RateLimited] ────────▶ [Show error]
    ↓
    ├─ HTTP 5xx? ───────▶ [LLMAuthError: ProviderError] ─────▶ [Show error]
    ↓
[Return LLM response]
```

## Data Migration

On app startup, the existing `initializePreconfiguredModels` function in `internal/app/app.go` must be updated to:

1. Read `api_key_url` from `registry_data.json`
2. Update existing `ModelConfiguration` records where `IsPreconfigured = true` and `APIKeyURL` is empty or differs from the registry

No user data migration is required; this is an additive change.
