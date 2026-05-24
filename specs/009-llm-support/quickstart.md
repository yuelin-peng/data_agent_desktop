# Quickstart: LLM Support Feature

**Feature**: LLM Support  
**Date**: 2026-05-23  
**Plan**: [plan.md](plan.md)

## Prerequisites

- Go 1.26+
- Node.js 20+ with npm
- Wails v3 CLI (`go install github.com/wailsapp/wails/v3/cmd/wails@latest`)
- Ollama installed (for local model testing)

## Development Setup

### 1. Clone and Install Dependencies

```bash
cd /Users/pengyuelin/llm/data_agent_desktop
go mod download
cd frontend && npm install
```

### 2. Generate Wails Bindings

```bash
wails3 generate bindings
```

This updates `frontend/src/lib/bindings/` with new Go method signatures.

### 3. Run in Dev Mode

```bash
# Terminal 1: Backend with hot reload
wails3 dev

# Terminal 2: Frontend dev server (optional, wails3 dev handles both)
cd frontend && npm run dev
```

## Testing Model Configurations

### Test Free Remote Model

1. Open the app and navigate to Chat page
2. Click the model dropdown (top bar, next to connection selector)
3. Select a pre-configured free model (e.g., "OpenAI GPT-3.5 (Free)")
4. Send a message - should respond without API key prompt

### Test Paid Remote Model

1. Open Settings → Model Management
2. Click "Add Model"
3. Fill in:
   - Name: "My OpenAI GPT-4"
   - Base URL: `https://api.openai.com/v1`
   - Model ID: `gpt-4`
   - Classification: Paid
4. Enter your API key when prompted
5. Save and select from dropdown
6. Send a message - should authenticate and respond

### Test Local Model (Ollama)

1. Install Ollama: `brew install ollama` (macOS) or visit ollama.com
2. Pull a model: `ollama pull llama3`
3. Start Ollama: `ollama serve`
4. In the app, the model should appear automatically in dropdown under "Local"
5. Select "Local: llama3" and send a message

## API Key Storage

API keys are encrypted using AES-256-GCM and stored in:
```
~/.dataagent/secrets/model_<uuid>_apikey.enc
```

To verify encryption:
```bash
# Should show encrypted binary data, not plaintext
xxd ~/.dataagent/secrets/model_*_apikey.enc | head
```

## Architecture Overview

```
frontend/src/
├── components/chat/ModelSelector.tsx    # Model dropdown UI
├── stores/modelStore.ts                 # Frontend state management
└── pages/ChatPage.tsx                   # Updated with model selector

internal/
├── app/
│   └── model.go                         # Wails bindings for model management
├── service/llm/
│   ├── client.go                        # Universal LLM client (OpenAI-compatible)
│   ├── local.go                         # Local model discovery (Ollama, etc.)
│   ├── registry.go                      # Free endpoint registry
│   └── validator.go                     # Config & API key validation
├── repository/
│   └── model.go                         # Model configuration persistence
└── model/
    └── entity.go                        # Updated with LLM entities
```

## Common Tasks

### Add a New Pre-configured Free Endpoint

1. Edit `internal/service/llm/registry_data.json`
2. Add entry:
```json
{
  "base_url": "https://api.newprovider.com/v1",
  "model_name": "new-model",
  "classification": "free",
  "provider_name": "NewProvider",
  "notes": "Free tier with rate limits"
}
```
3. Rebuild: `wails3 build`

### Debug Local Model Detection

```bash
# Test Ollama API directly
curl http://localhost:11434/api/tags

# Test with custom base URL
curl http://localhost:1234/v1/models
```

### Mock Mode for Testing

The existing `MockLLM` in `internal/service/ai/mock_llm.go` can be extended to simulate different model responses for UI testing without real API calls.

## Troubleshooting

| Issue | Solution |
|-------|----------|
| Model dropdown empty | Check `~/.dataagent/models/` for config files; verify registry loaded |
| API key not persisting | Check `~/.dataagent/secrets/` permissions (should be 0700) |
| Local models not detected | Verify Ollama running: `curl http://localhost:11434/api/tags` |
| "Invalid API key" error | Use `ValidateModelAPIKey` binding to test; check network connectivity |
| Frontend bindings missing | Run `wails3 generate bindings` after adding Go methods |

## Running Tests

```bash
# Backend tests
go test ./internal/service/llm/... -v

# Frontend tests
cd frontend && npm test

# Integration tests (requires testcontainers)
go test ./tests/integration/... -v -tags=integration
```
