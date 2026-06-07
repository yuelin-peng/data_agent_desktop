# Quickstart: Fix Free LLM Authentication Error Handling

**Feature**: Fix Free LLM Authentication Error Handling  
**Date**: 2026-05-31

## Running the Feature Locally

### Prerequisites

- Go 1.26+
- Node.js 18+
- npm
- Wails v3 CLI (`go install github.com/wailsapp/wails/v3/cmd/wails@latest`)

### Start the Application

```bash
# From repo root
bash scripts/start.sh dev
```

This builds the frontend and launches the Wails app in development mode.

---

## Testing the Feature

### Test 1: Missing API Key (P1)

1. Open the app and navigate to **Settings → LLM**
2. Select **DeepSeek Chat** (or any free-tier model)
3. If an API key is configured, click **Remove API Key**
4. Navigate to **Chat** and send a message
5. **Expected**: A user-friendly error appears: "This model requires an API key. Visit the provider's website to get a free API key."
6. **Expected**: No HTTP request is sent to the LLM provider

### Test 2: Invalid API Key (P2)

1. In **Settings → LLM**, select a free model
2. Enter an intentionally wrong API key (e.g., `sk-invalid-test-key`)
3. Navigate to **Chat** and send a message
4. **Expected**: Error appears: "Authentication failed. Please check that your API key is correct and has not expired."
5. **Expected**: The raw error "Authentication Fails (governor)" is NOT shown to the user

### Test 3: Rate Limit (P2)

1. Configure a valid API key for a free model
2. Rapidly send multiple chat messages until rate-limited
3. **Expected**: Error appears: "Rate limit exceeded. The free tier has usage limits..."

### Test 4: Settings Panel Guidance (P3)

1. Open **Settings → LLM**
2. Select any model with classification "free"
3. **Expected**: A note appears below the model selector with a link to the provider's API key page
4. Select a "paid" model
5. **Expected**: No free-tier note is shown

### Test 5: text2sql Integration

1. Configure a free model with a missing API key
2. Navigate to **Chat** and ask a database question (triggers text2sql)
3. **Expected**: The same auth error appears in the query results panel

---

## Development Notes

### Mock Mode Testing

Use the Mock LLM mode to test error classification without making real API calls:

```bash
# Set environment variable before starting
export DATAAGENT_MOCK_LLM=true
bash scripts/start.sh dev
```

In mock mode, the auth validator will simulate provider responses based on the configured API key:
- Empty key → MissingCredentials
- Key containing "invalid" → InvalidCredentials
- Key containing "rate limited" → RateLimited

### Adding a New Provider Error Mapping

To map a new provider-specific error string:

1. Edit `internal/service/llm/error_classifier.go`
2. Add a new entry to the `defaultMappings` slice:

```go
{Pattern: "your_error_string", Classification: InvalidCredentials, ProviderHint: "YourProvider"},
```

3. Restart the app

### Adding API Key URLs to Registry

1. Edit `internal/service/llm/registry_data.json`
2. Add `"api_key_url": "https://your-provider.com/api-keys"` to the provider entry
3. Restart the app (registry syncs on startup)

---

## Troubleshooting

### "Export function not available" when testing

Ensure you are running via `bash scripts/start.sh dev` or `wails dev`, not `vite` directly. The Wails runtime must be available for backend bindings to work.

### Changes to registry_data.json not reflecting

The registry syncs on app startup. Restart the app after editing `registry_data.json`.

### Keyring access denied on Linux

Install `libsecret` or `gnome-keyring` for OS keyring support. The app falls back to AES-256-GCM file-based storage if the OS keyring is unavailable.
