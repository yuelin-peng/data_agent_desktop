package llm

import (
	"fmt"
)

// Validator provides validation for model configurations and API keys
type Validator struct {
	client *Client
}

// NewValidator creates a new validator
func NewValidator(client *Client) *Validator {
	return &Validator{client: client}
}

// ValidateEndpoint checks if a base URL is reachable and supports OpenAI-compatible API
func (v *Validator) ValidateEndpoint(baseURL string, headers map[string]string) error {
	if baseURL == "" {
		return fmt.Errorf("base URL cannot be empty")
	}

	return v.client.TestEndpoint(baseURL, headers)
}

// ValidateAPIKey checks if an API key is valid for the given endpoint
func (v *Validator) ValidateAPIKey(baseURL, apiKey string, headers map[string]string) error {
	if apiKey == "" {
		return fmt.Errorf("API key cannot be empty")
	}

	return v.client.TestEndpointWithAuth(baseURL, apiKey, headers)
}

// ValidateConfiguration performs full validation of a model configuration
func (v *Validator) ValidateConfiguration(baseURL, apiKey string, requiresAuth bool, headers map[string]string) error {
	// Always validate endpoint reachability
	if err := v.ValidateEndpoint(baseURL, headers); err != nil {
		return fmt.Errorf("endpoint validation failed: %w", err)
	}

	// Validate API key if authentication is required
	if requiresAuth {
		if err := v.ValidateAPIKey(baseURL, apiKey, headers); err != nil {
			return fmt.Errorf("API key validation failed: %w", err)
		}
	}

	return nil
}
