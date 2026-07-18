# Research: Free LLM Authentication Error Handling

**Feature**: Fix Free LLM Authentication Error Handling  
**Date**: 2026-05-31

## Research Questions

1. Where should pre-flight validation live in the existing architecture?
2. How should auth errors be classified and mapped to user-facing messages?
3. What data model changes are needed to support provider-specific guidance?

---

## Decision 1: Pre-Flight Validation Lives in the LLM Service Layer

**Decision**: Implement a dedicated `AuthValidator` in `internal/service/llm/` that wraps the existing `Client.SendChat` call.

**Rationale**:
- The existing `internal/service/llm/client.go` is already the universal entry point for all LLM HTTP traffic
- Adding validation here ensures all features (chat, text2sql, dashboards) benefit without per-feature code changes
- The `LLMStrategy` interface already has `TestEndpointWithAuth(config StrategyConfig) error` — we can reuse this method for the lightweight ping
- Keeping validation in the service layer (not `internal/app/`) preserves Dual-Core Isolation per Constitution Principle III

**Alternatives considered**:
- Per-feature validation in chat/text2sql/dashboard services — **rejected**: violates DRY, harder to maintain
- Frontend-only validation — **rejected**: frontend cannot access the OS keyring to verify key presence
- Middleware pattern in the HTTP client — **rejected**: over-engineered for a single validation concern

**Integration approach**:
```
ChatPage / Text2SQL / Dashboards
    ↓
App Binding (internal/app/)
    ↓
LLM Service (internal/service/llm/)
    ↓
AuthValidator.validate() → checks keyring + optional ping
    ↓
Client.SendChat() (if validation passes)
```

---

## Decision 2: Three-Tier Error Classification with Provider-Specific Mapping

**Decision**: Classify errors into three tiers — (a) Missing Credentials, (b) Invalid Credentials, (c) Rate Limited — with a provider-specific string-mapping layer for known error messages.

**Rationale**:
- Three categories cover 95%+ of user-reported auth issues based on the bug report
- Provider-specific mappings (e.g., "Authentication Fails (governor)" → Invalid Credentials) prevent raw technical text from leaking to users
- The classification is extensible: new providers can be added to the mapping without structural changes
- Non-standard status codes (403, 429, 5xx) are handled by falling back to the most appropriate category

**Classification rules**:

| Condition | Category | User Message |
|-----------|----------|--------------|
| Keyring empty / APIKeyKeyringID not set | Missing Credentials | "This model requires an API key. Visit the provider's website to get a free API key." |
| HTTP 401 OR provider error string matches known auth patterns | Invalid Credentials | "Authentication failed. Please check that your API key is correct and has not expired." |
| HTTP 429 OR error string mentions rate/governor/limit | Rate Limited | "Rate limit exceeded. The free tier has usage limits. Please wait a moment and try again, or consider upgrading your plan." |
| HTTP 403 | Invalid Credentials (fallback) | Same as 401 |
| HTTP 5xx or network timeout during actual call | Generic Error | "The LLM provider is experiencing issues (status {code}). Please try again in a moment." |
| Network timeout during pre-flight ping | (skip ping, proceed to actual call) | — |

**Provider-specific string mappings** (initial set):
- `Authentication Fails (governor)` → Invalid Credentials
- `invalid_api_key` → Invalid Credentials
- `insufficient_quota` → Rate Limited
- `rate_limit_exceeded` → Rate Limited

---

## Decision 3: Extend Pre-Configured Model Registry with `api_key_url`

**Decision**: Add an `api_key_url` field to `internal/service/llm/registry_data.json` and the corresponding `ModelConfiguration` entity.

**Rationale**:
- The pre-configured model registry is the authoritative source for free/paid model metadata
- Adding the URL there keeps provider guidance data-driven — new providers can be added without frontend code changes
- The `ModelConfigDTO` already transports model metadata to the frontend; adding one more string field is minimal overhead

**Data model change**:
```go
type ModelConfiguration struct {
    // ... existing fields ...
    APIKeyURL       string  // e.g., "https://platform.deepseek.com/api_keys"
}
```

**Registry update**:
```json
{
  "base_url": "https://api.deepseek.com/v1",
  "model_name": "deepseek-chat",
  "classification": "free",
  "provider_name": "DeepSeek",
  "api_key_url": "https://platform.deepseek.com/api_keys",
  "notes": "New users receive trial credits"
}
```

**Alternatives considered**:
- Hardcode URLs in frontend — **rejected**: requires code changes for every new provider
- Derive URL from `base_url` — **rejected**: provider dashboards and API endpoints often have different domains

---

## Decision 4: Structured Error Transport via Wails Bindings

**Decision**: Reuse the existing structured error format `{code, message, detail}` defined in Constitution Principle III. Add new error codes in the 4600-4699 range for LLM auth errors.

**Rationale**:
- The project already standardizes on `{code: int, message: string, detail: string}` for all backend errors
- A dedicated error code range makes frontend error handling explicit and testable
- The frontend can switch on `code` to display appropriate UI (alert banner, inline message, modal) without parsing strings

**Error code allocation**:
- `4601` — Missing LLM API key
- `4602` — Invalid LLM API key
- `4603` — LLM rate limit exceeded
- `4604` — LLM provider error (generic 5xx / unclassified)

---

## Decision 5: Frontend Error Display via Existing Toast/Alert Mechanism

**Decision**: Use the existing UI alert/toast mechanism (if any) or inline error display within the active feature panel. No new global error modal is needed.

**Rationale**:
- The feature scope is focused on auth errors, not a general error-handling redesign
- Chat already has message display; text2sql and dashboards have result panels
- Displaying errors inline in the feature that triggered them provides the most context
- If no existing toast system exists, a simple inline alert component in each feature panel is sufficient

**Display locations by feature**:
- **Chat**: Inline error message above the message input or as a system message in the chat thread
- **Text2SQL**: Inline error in the query results panel
- **Dashboards**: Inline error in the chart/widget that triggered the LLM call
- **Settings**: Inline note below the model selector (for P3 guidance)

---

## Open Questions Deferred to Implementation

1. Exact timeout value for the pre-flight ping (suggested: 3-5 seconds)
2. Whether to cache pre-flight results for a short duration to avoid repeated pings (suggested: no caching for v1, add if latency becomes an issue)
3. Specific UI component library for inline alerts (depends on existing frontend patterns)
