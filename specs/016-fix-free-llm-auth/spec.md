# Feature Specification: Fix Free LLM Authentication Error Handling

**Feature Branch**: `016-fix-free-llm-auth`  
**Created**: 2026-05-31  
**Status**: Draft  
**Input**: User description: "Why do I get an error when using a free LLM, e.g., Deepseek, in a chat session? It says: 'LLM.Generate failed: LLM generation failed: API returned status 401: Authentication Fails (governor).'"

## Clarifications

### Session 2026-05-31

- **Q**: Should the pre-flight credential check only verify keyring presence, or also validate the key with a provider ping? → **A**: Validate presence with a lightweight provider ping (Option B). The pre-flight check makes a lightweight validation request to the provider to catch invalid/expired keys before the user sends a chat message.
- **Q**: Should the auth error handling apply only to chat or all LLM-powered features? → **A**: Apply globally to all LLM-powered features (chat, text2sql, dashboards) through the shared LLM client (Option A).
- **Q**: How should a network timeout during the pre-flight validation be handled? → **A**: Skip the ping validation on timeout, but still enforce the keyring presence check (Option C). Transient network issues should not block users; the actual LLM call will catch any auth errors if they occur.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Prevent LLM Calls with Missing API Keys (Priority: P1)

As a user who has selected a free LLM provider (e.g., DeepSeek) in settings, when I use any LLM-powered feature (chat, text2sql query generation, dashboard chart generation) without having configured an API key, the app should detect the missing credential before making the HTTP request and show me a clear, actionable message explaining that free tiers still require an API key and how to obtain one.

**Why this priority**: This addresses the root cause of the reported bug. Users see "free" classification and assume no setup is needed, leading to opaque 401 errors during chat and other LLM-powered operations.

**Independent Test**: Can be fully tested by selecting a pre-configured free model, clearing its API key, and attempting to chat. The app should block the request and display a helpful message instead of calling the LLM endpoint.

**Acceptance Scenarios**:

1. **Given** a free LLM model (e.g., DeepSeek) is selected as active and no API key is stored, **When** the user sends a chat message or triggers any LLM-powered operation, **Then** the app displays a user-friendly error: "This model requires an API key. Visit the provider's website to get a free API key." and does not make an HTTP request.
2. **Given** a free LLM model is selected and an API key is stored, **When** the user uses any LLM-powered feature, **Then** the operation proceeds normally.

---

### User Story 2 - Actionable Error Messages for Auth Failures (Priority: P2)

As a user whose API key is rejected by the LLM provider, when an authentication or rate-limit error occurs in any LLM-powered feature, I should see a specific, actionable error message that tells me exactly what went wrong (invalid key, expired key, rate limited) and what steps to take next, instead of a raw technical error like "LLM.Generate failed: LLM generation failed: API returned status 401: Authentication Fails (governor)."

**Why this priority**: Improves the user experience for users who have configured an API key but made a mistake (typo, expired key, wrong key format) or hit provider limits.

**Independent Test**: Can be fully tested by configuring an intentionally incorrect API key and attempting to chat. The app should show a specific auth-failure message rather than a generic stack trace.

**Acceptance Scenarios**:

1. **Given** an invalid API key is configured for a free LLM provider, **When** the user uses any LLM-powered feature, **Then** the app displays "Authentication failed. Please check that your API key is correct and has not expired."
2. **Given** a valid API key is configured but the provider returns a 429 rate-limit response, **When** the user uses any LLM-powered feature, **Then** the app displays "Rate limit exceeded. The free tier has usage limits. Please wait a moment and try again, or consider upgrading your plan."
3. **Given** the provider returns any other 4xx/5xx error, **When** the user uses any LLM-powered feature, **Then** the app displays a user-friendly summary of the error with the HTTP status code and a suggestion to retry.

---

### User Story 3 - Provider-Specific Guidance in Settings (Priority: P3)

As a user configuring a free LLM provider in the settings panel, I should see contextual help text or a link explaining that free-tier models still require API key registration, along with a direct link to the provider's API key page, so I can set up authentication before attempting to chat.

**Why this priority**: Reduces the likelihood of users encountering auth errors in the first place by setting correct expectations during configuration.

**Independent Test**: Can be fully tested by opening the LLM settings panel and verifying that free models show contextual help about API key requirements.

**Acceptance Scenarios**:

1. **Given** the user is viewing the LLM settings panel, **When** a free-tier model (e.g., DeepSeek) is selected or visible, **Then** a note is displayed: "Free tier models require an API key. Get your key at [provider URL]."
2. **Given** the user is viewing the LLM settings panel, **When** a paid-tier model is selected, **Then** no special free-tier note is shown (or a different message about billing is shown if applicable).

---

### Edge Cases

- What happens when the provider's auth endpoint is temporarily unreachable (network timeout) during the pre-flight ping? The app skips the ping validation but still enforces the keyring presence check. The actual LLM call will catch any auth errors if they occur.
- How does the system handle providers that return non-standard auth error codes (e.g., 403 instead of 401)? All 4xx responses related to authentication or authorization should be mapped to the auth-failure message.
- What if the user switches models mid-conversation? The pre-flight check should run against the newly selected model.
- What happens when a pre-configured free model changes its API requirements (e.g., starts requiring a new header)? The error message should still be generic enough to guide the user to check provider docs.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST perform a pre-flight credential check before sending any LLM request (chat, text2sql, dashboard generation). This check MUST verify (a) that an API key is present in the keyring, and (b) that the key is valid by making a lightweight test request to the provider. If either check fails, the request MUST be blocked and a user-friendly error MUST be displayed.
- **FR-002**: System MUST classify LLM HTTP errors into at least three categories: (a) missing credentials, (b) invalid/expired credentials, (c) rate limited. Each category MUST have a distinct, actionable user-facing message.
- **FR-003**: System MUST map provider-specific error strings (e.g., "Authentication Fails (governor)") into the appropriate classification from FR-002 rather than surfacing raw error text to users.
- **FR-004**: System MUST display provider-specific guidance in the LLM settings panel for free-tier models, including a link to the provider's API key registration page.
- **FR-005**: System MUST gracefully handle non-standard HTTP status codes (403, 429, 5xx) from LLM providers and display appropriate fallback messages when classification is ambiguous.

### Key Entities *(include if feature involves data)*

- **ModelConfiguration**: Represents a configured LLM endpoint. Key attributes: `BaseURL`, `ModelIdentifier`, `Classification` (free/paid/local), `RequiresAuth`, `APIKeyKeyringID`.
- **LLM Error Response**: The raw HTTP response from the provider, including status code and error body. Classified into user-facing error categories.
- **Credential Store**: OS keyring or AES-256-GCM file fallback. Stores API keys referenced by `APIKeyKeyringID`.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 100% of LLM requests (chat, text2sql, dashboards) with missing API keys for free-tier models are blocked before the HTTP request and show a clear instructional message.
- **SC-002**: 100% of 401/403/429 responses from LLM providers are surfaced to users as actionable messages, not raw technical errors.
- **SC-003**: Users can resolve authentication issues without reading backend logs or technical error traces.
- **SC-004**: The LLM settings panel displays contextual API-key guidance for all free-tier pre-configured models.

## Assumptions

- Free-tier LLM providers (DeepSeek, Groq, etc.) continue to require API key registration even for no-cost usage.
- The app communicates with remote LLMs using the OpenAI-compatible API format; provider-specific custom protocols are out of scope.
- Users have internet access to visit provider websites and obtain API keys.
- The existing keyring-based credential storage meets security requirements and does not need redesign.
