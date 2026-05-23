# Feature Specification: LLM Support

**Feature Branch**: `010-llm-support`  
**Created**: 2026-05-23  
**Status**: Draft  
**Input**: User description: "LLM Support. Common (local) models. Remote models. Authorization. API-key based authorization required for non-free (paid) models. No authorization required for free models. User Experience (UX). Model selection dropdown available on the chat page"

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Use Free Remote Model (Priority: P1)

As a user, I want to use a free remote LLM model immediately without setup, and optionally add custom free models by providing a base URL and model name, so I can start using AI assistance right away.

**Why this priority**: This is the fastest path to value for new users and removes friction from onboarding. Free models provide core functionality without barriers to entry.

**Independent Test**: Can be fully tested by opening the chat page, selecting one of the pre-configured free models from the dropdown, and sending a chat message without any setup.

**Acceptance Scenarios**:

1. **Given** a first-time user opens the chat page, **When** they open the model selection dropdown, **Then** they see pre-configured free remote models ready to use, clearly labeled as "Free"
2. **Given** the user has selected a pre-configured free remote model, **When** they send a chat message, **Then** the system processes the request and returns a response without requesting any API key or authentication
3. **Given** the user wants to add a custom free model, **When** they provide a base URL and model name, **Then** the new model appears in the dropdown labeled as "Free" and is usable without an API key
4. **Given** the user has no custom configurations or API keys, **When** they view the model dropdown, **Then** pre-configured free models are visible and selectable while paid or custom models show appropriate indicators

---

### User Story 2 - Configure and Use Paid Remote Model (Priority: P2)

As a user, I want to add a paid remote LLM model by providing its base URL, model name, and API key, then use it in chat, so I can access higher-quality or specialized models when needed.

**Why this priority**: Paid models often provide better performance and capabilities. This story enables power users and professional use cases while keeping free models as the default.

**Independent Test**: Can be fully tested by adding a paid model configuration (base URL + model name + API key), selecting that model, and verifying successful chat responses.

**Acceptance Scenarios**:

1. **Given** the user wants to add a paid model, **When** they provide a base URL and model name and mark it as requiring authentication, **Then** they are prompted to enter an API key before the first use
2. **Given** the user has entered a valid API key for a paid model configuration, **When** they send a chat message with that model selected, **Then** the system authenticates using the API key and returns a response
3. **Given** the user has configured an API key for a paid model, **When** they return to the chat page later, **Then** the API key is persisted and the model remains available without re-entering credentials
4. **Given** the user has entered an invalid API key, **When** they attempt to chat with a paid model, **Then** they receive a clear error message explaining the authentication failure

---

### User Story 3 - Use Local Model (Priority: P3)

As a user, I want to use a locally installed LLM model for chat, so I can process data locally without sending it to remote servers and without internet dependency.

**Why this priority**: Local models provide privacy, offline capability, and no API costs. This is valuable for sensitive data and users with poor connectivity.

**Independent Test**: Can be fully tested by selecting a detected local model from the dropdown and sending a chat message that processes entirely on the local machine.

**Acceptance Scenarios**:

1. **Given** the user has a compatible local model installed (e.g., via Ollama, llama.cpp, or similar), **When** they open the model selection dropdown, **Then** the local model appears in the list under a "Local" or "On-Device" section
2. **Given** the user has selected a local model, **When** they send a chat message, **Then** the request is processed locally without any network calls to remote APIs
3. **Given** no local models are installed, **When** the user opens the model dropdown, **Then** the local section shows a helpful message with instructions for installing local models

---

### Edge Cases

- What happens when a user configures an invalid or unreachable base URL? The system should validate the endpoint during configuration and display a clear error if the URL is unreachable or does not support the expected API format.
- What happens when a known free endpoint in the registry changes to require payment? The system should detect authentication failures on previously-free configurations, flag them for user review, and update the registry classification.
- What happens when the registry is unavailable or outdated? The system should allow users to manually override the free/paid classification for any configuration and not block setup due to registry unavailability.
- How does the system handle a local model that becomes unavailable during a chat session? The system should detect the disconnection, inform the user, and allow them to select an alternative model.
- What happens when a user's API key for a paid model expires or is revoked? The system should detect authentication failures, mark the configuration as needing attention, and prompt the user to re-enter credentials.
- How does the system handle rate limits on free models? The system should display user-friendly rate limit messages and suggest alternatives (other free models or local models).
- What happens when the user has both local and remote models with the same name? The system should clearly distinguish them in the dropdown with labels like "GPT-4 (Remote)" vs "GPT-4 (Local)".
- What happens when a user misconfigures a paid model as free (no API key)? The system should detect the authentication error on first use and guide the user to update the configuration to require an API key.
- What happens when a user switches to a model with a smaller context window than the current conversation length? The system should warn the user that earlier context may not be available to the new model and allow them to proceed or start a new conversation.
- What happens when a pre-configured free endpoint becomes unavailable or changes its terms? The system should detect the issue, notify the user, and guide them to add a custom configuration or select an alternative model.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The system MUST support integration with common local LLM providers (e.g., Ollama, llama.cpp, local AI APIs) and detect available local models automatically
- **FR-002**: The system MUST ship with pre-configured free remote model endpoints that work out of the box without any user setup
- **FR-002a**: The system MUST allow users to add custom remote LLM models by specifying a base URL and model name, and display all configured models in the model selection dropdown
- **FR-002b**: The system MUST maintain a built-in or community-curated registry of known free remote endpoints to assist in classifying models as free or paid
- **FR-003**: The system MUST clearly distinguish between free and paid remote models in the model selection dropdown using visual indicators or labels
- **FR-004**: The system MUST allow users to send chat messages using a selected free remote model configuration without requiring any API key or authentication
- **FR-005**: The system MUST require API key-based authorization before allowing use of any paid remote model configuration
- **FR-006**: The system MUST provide a secure input mechanism for users to enter and store API keys for paid model configurations
- **FR-007**: The system MUST persist configured remote model definitions and associated API keys across sessions so users do not need to re-enter them
- **FR-008**: The system MUST display a model selection dropdown on the chat page that is accessible and clearly visible
- **FR-009**: The system MUST group or categorize models in the dropdown (e.g., Local, Free Remote, Paid Remote) for easy navigation
- **FR-010**: The system MUST validate that configured base URLs are reachable and that API keys are valid before accepting a new paid model configuration
- **FR-011**: The system MUST allow users to remove, update, or disable remote model configurations and their associated API keys
- **FR-012**: The system MUST gracefully handle authentication errors, unreachable endpoints, and invalid responses from remote model configurations and display user-friendly error messages
- **FR-013**: The system MUST support OpenAI-compatible API format as the default protocol for remote model configurations
- **FR-014**: The system MUST allow users to switch the active model at any point during a conversation, passing the existing conversation context to the newly selected model
- **FR-015**: The system MUST record which model generated each message in a conversation history

### Key Entities *(include if feature involves data)*

- **Model Configuration**: Represents a user-defined LLM configuration (local or remote) with attributes including display name, base URL (for remote), model identifier, type (free/paid/local), context window size, and authentication requirements
- **API Key**: Represents user-provided authentication credentials for paid remote model configurations, associated with a specific configuration and stored securely
- **User Model Preference**: Represents the user's currently selected model configuration for chat sessions, persisted across sessions
- **Conversation Message**: Represents a single message in a chat with attributes including content, sender role, timestamp, and the model configuration used to generate it

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Users can select and start using a free remote model within 30 seconds of opening the chat page (no setup required)
- **SC-002**: Users can configure API key authentication for a paid model and begin using it within 2 minutes
- **SC-003**: At least 3 common local model providers are supported for automatic detection
- **SC-004**: 95% of users successfully identify whether a model is free or paid on first interaction with the dropdown
- **SC-005**: The model selection dropdown is accessible within 2 clicks from the chat page
- **SC-006**: Authentication errors for paid models display helpful, actionable messages that enable users to resolve the issue without support

## Clarifications

### Session 2026-05-23

- **Q**: Which specific remote LLM providers should be supported in v1? → **A**: Any provider the user manually configures via base URL + model name (universal configuration approach). The system does not ship with hardcoded provider integrations; users add remote models by specifying the API base URL and model identifier.
- **Q**: How does the system determine whether a user-configured remote model is "free" (no API key) vs "paid" (requires API key)? → **A**: The system uses a community-curated or built-in registry of known free endpoints. For known providers in the registry, the system can automatically classify models as free. For custom or unknown providers, the user must explicitly mark the configuration as free or paid during setup.
- **Q**: Should the system support switching models mid-conversation, or is the model selection fixed per conversation thread? → **A**: Users can switch models at any time during a conversation, and the system continues the conversation context with the new model. Each message in the conversation history is tagged with the model that generated it.
- **Q**: Since the system uses universal provider configuration (no pre-built integrations), how should first-time users add their first model? → **A**: The system ships with a few pre-configured free model endpoints ready to use out of the box. Users can start chatting immediately with these defaults and add custom configurations later.

## Assumptions

- Users have internet connectivity when using remote models (local models work offline)
- "Common local models" refers to widely-used local inference servers like Ollama, llama.cpp, or similar standards
- "Free models" are genuinely free at the point of use (no credit card required), though they may have rate limits
- API keys are stored locally on the user's device and are not shared across users or devices
- The chat page already exists as a core feature; this specification adds model selection capabilities to it
- Mobile support is out of scope for v1; the model dropdown is optimized for desktop/web usage
- The system supports universal remote provider configuration via base URL + model name, but ships with a small set of pre-configured free endpoints for immediate out-of-box use
- Local model detection assumes standard installation paths and ports for common local inference tools
- Pre-configured free endpoints are selected based on reliability and availability at the time of release; users are not locked into these defaults
