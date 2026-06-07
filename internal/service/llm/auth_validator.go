package llm

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// AuthValidator defines the contract for credential validation
type AuthValidator interface {
	Validate(baseURL, apiKeyKeyringID string, headers map[string]string) *ValidateResult
}

// defaultAuthValidator checks whether a model's credentials are valid before making LLM requests
type defaultAuthValidator struct {
	keyring KeyringGetter
	client  *http.Client
}

// KeyringGetter abstracts keyring access for testing
type KeyringGetter interface {
	Get(key string) (string, error)
}

// NewAuthValidator creates a new auth validator
func NewAuthValidator(keyring KeyringGetter) AuthValidator {
	return &defaultAuthValidator{
		keyring: keyring,
		client: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

// ValidateResult holds the outcome of credential validation
type ValidateResult struct {
	Valid   bool
	Error   *LLMAuthError
	Skipped bool // true if ping was skipped due to timeout
}

// Validate checks credentials for a model configuration.
// It verifies (a) API key presence in keyring, and (b) key validity via lightweight ping.
// If the ping times out, it returns Skipped=true with no error (non-blocking).
func (v *defaultAuthValidator) Validate(baseURL, apiKeyKeyringID string, headers map[string]string) *ValidateResult {
	// Check 1: Keyring presence
	if apiKeyKeyringID == "" {
		return &ValidateResult{
			Valid: false,
			Error: NewLLMAuthError(
				4601,
				ErrMissingAPIKey.Message,
				"No API key keyring ID configured",
				MissingCredentials,
			),
		}
	}

	apiKey, err := v.keyring.Get(apiKeyKeyringID)
	if err != nil || apiKey == "" {
		return &ValidateResult{
			Valid: false,
			Error: NewLLMAuthError(
				4601,
				ErrMissingAPIKey.Message,
				"API key not found in keyring",
				MissingCredentials,
			),
		}
	}

	// Check 2: Lightweight provider ping
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	url := baseURL + "/models"
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		// Invalid URL - skip ping, let actual call fail with better context
		return &ValidateResult{Valid: true, Skipped: true}
	}

	req.Header.Set("Authorization", "Bearer "+apiKey)
	for k, val := range headers {
		req.Header.Set(k, val)
	}

	resp, err := v.client.Do(req)
	if err != nil {
		// Network timeout or other error - skip ping, let actual call handle it
		return &ValidateResult{Valid: true, Skipped: true}
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		return &ValidateResult{
			Valid: false,
			Error: NewLLMAuthError(
				4602,
				ErrInvalidAPIKey.Message,
				fmt.Sprintf("Provider returned %d during pre-flight ping", resp.StatusCode),
				InvalidCredentials,
			),
		}
	}

	// Any other status is acceptable for the ping (we're just checking auth)
	return &ValidateResult{Valid: true}
}
