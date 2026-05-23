# Research: LLM Support Integration

**Feature**: LLM Support  
**Date**: 2026-05-23  
**Spec**: [spec.md](spec.md)

## Decision: Universal Provider Configuration with OpenAI-Compatible Protocol

**Decision**: Use a universal configuration approach where users specify base URL + model name, with OpenAI-compatible API format as the default protocol.

**Rationale**:
- OpenAI's API format (/chat/completions endpoint) has become the de facto standard in the industry
- Most providers (Anthropic, Google Gemini, local models via Ollama/lm-studio) offer OpenAI-compatible endpoints
- Single client implementation covers 90%+ of use cases
- LangChain Go (already in project dependencies) supports OpenAI-compatible clients

**Alternatives considered**:
- Provider-specific SDKs (anthropic-go, google-genai-go): Rejected because it would require N different client implementations and N dependency additions
- Custom abstraction layer: Rejected as over-engineering; OpenAI compatibility is sufficiently universal
- MCP-only protocol: Rejected because MCP is more for context protocol than direct chat API; we still need a chat completion protocol

## Decision: Reuse Existing KeyringService for API Key Storage

**Decision**: Store API keys using the existing `KeyringService` (AES-GCM encrypted files in `~/.dataagent/secrets/`).

**Rationale**:
- KeyringService already exists and is proven in the codebase (used for database connection passwords)
- Uses AES-256-GCM encryption with unique nonces
- File permissions are restricted (0600 for secret files, 0700 for directory)
- No additional dependencies required
- Aligns with Constitution Principle V (Security & Defense) for local-only credential storage

**Alternatives considered**:
- OS-native keychain (macOS Keychain, Windows Credential Manager, Linux Secret Service): Rejected to avoid platform-specific dependencies and complexity; file-based encryption is sufficient for a desktop app
- Browser localStorage: Rejected - inadequate security for API keys
- In-memory only: Rejected - would require re-entry on every app restart, poor UX

## Decision: langchaingo for Local Model Integration

**Decision**: Use `github.com/tmc/langchaingo` (already in go.mod) for local model detection and communication.

**Rationale**:
- Already a project dependency (v0.1.14)
- Provides Ollama client out of the box
- Supports OpenAI-compatible local servers
- Abstracts model-specific details

**Implementation approach**:
- Ollama: Use langchaingo's `ollama` package to list models via `http://localhost:11434/api/tags`
- Generic local: Treat as OpenAI-compatible with base URL pointing to local server (e.g., `http://localhost:1234/v1`)

## Decision: JSON FileDB for Model Configuration Persistence

**Decision**: Use the existing `FileDB` (JSON file-based storage) for persisting model configurations.

**Rationale**:
- FileDB is already used for all other application data (connections, queries, dashboards)
- Simple, no additional dependencies
- Human-readable for debugging
- Aligns with existing architecture patterns

**Storage layout**:
```
~/.dataagent/
├── models/
│   ├── model-<uuid>.json      # Model configurations
│   └── registry.json          # Cached registry of free endpoints
├── secrets/
│   ├── model_<uuid>_apikey.enc  # Encrypted API keys
│   └── ...
```

## Decision: Registry as Static JSON Bundle

**Decision**: Ship the free endpoint registry as a static JSON file embedded in the application binary, with periodic update capability.

**Rationale**:
- Simple to implement and maintain
- No network dependency at runtime for basic classification
- Can be updated via app updates or manual refresh
- Avoids privacy concerns of phoning home to check registry

**Registry format**:
```json
{
  "version": "2024-05-23",
  "endpoints": [
    {
      "base_url": "https://api.openai.com/v1",
      "model_name": "gpt-3.5-turbo",
      "classification": "free",
      "notes": "Free tier available with rate limits"
    }
  ]
}
```

## Decision: Model Switching with Context Preservation

**Decision**: When switching models mid-conversation, serialize the conversation history as a standard messages array and send it to the new model.

**Rationale**:
- OpenAI-compatible format uses standard `messages` array with `role` and `content`
- All models in our supported format understand this structure
- Simplest implementation: just re-send history to new endpoint

**Context window handling**:
- Store `context_window` size in ModelConfiguration
- Before switch, calculate token count of current history (using tiktoken-go, already in dependencies)
- If history exceeds new model's context window, warn user and offer to truncate or start new chat

## Decision: Wails Service Methods for Frontend Binding

**Decision**: Add new methods to the `App` struct in `internal/app/` following existing patterns, with corresponding frontend stores.

**Rationale**:
- Consistent with existing architecture (ConnectionList, Text2SqlExecute, etc.)
- Wails v3 auto-binds exported methods
- Frontend already uses `../lib/bindings` pattern

## Decision: React Component Structure

**Decision**: Create a `ModelSelector` component mounted in the ChatPage header, with a `modelStore` for state management.

**Rationale**:
- ChatPage already has a top bar with connection selector
- Model selector fits naturally alongside it
- Separate store follows existing frontend patterns (connectionStore, queryStore, etc.)

## Key Dependencies Verified

| Dependency | Version | Purpose | Status |
|------------|---------|---------|--------|
| github.com/wailsapp/wails/v3 | v3.0.0-alpha.92 | Desktop framework | Already in project |
| github.com/tmc/langchaingo | v0.1.14 | LLM client abstraction | Already in project |
| github.com/pkoukk/tiktoken-go | v0.1.6 | Token counting | Already in project |
| modernc.org/sqlite | v1.44.3 | Local database | Already in project |
| github.com/google/uuid | v1.6.0 | UUID generation | Already in project |

**No new Go dependencies required** for core functionality.

## Performance Considerations

- **Model list loading**: Cache in frontend store; refresh on app startup or manual refresh only
- **Local model detection**: Detect on app startup with async refresh capability; cache results
- **API key validation**: Validate asynchronously during configuration; don't block UI
- **Context switching**: Token counting with tiktoken-go is fast (<10ms for typical conversations)

## Security Considerations

- API keys encrypted at rest using AES-256-GCM
- Keys never transmitted to frontend (only configuration metadata)
- API keys sent only to configured endpoints via HTTPS
- No API key logging or exposure in error messages
- Registry updates fetched over HTTPS only
