package llm

import (
	"testing"
)

func TestErrorClassifier_HTTPStatusCodes(t *testing.T) {
	classifier := NewErrorClassifier()

	tests := []struct {
		statusCode  int
		expected    AuthErrorClassification
		description string
	}{
		{401, InvalidCredentials, "HTTP 401 should be InvalidCredentials"},
		{403, InvalidCredentials, "HTTP 403 should be InvalidCredentials"},
		{429, RateLimited, "HTTP 429 should be RateLimited"},
		{500, ProviderError, "HTTP 500 should be ProviderError"},
		{502, ProviderError, "HTTP 502 should be ProviderError"},
		{503, ProviderError, "HTTP 503 should be ProviderError"},
		{504, ProviderError, "HTTP 504 should be ProviderError"},
		{400, InvalidCredentials, "HTTP 400 should be InvalidCredentials"},
		{404, InvalidCredentials, "HTTP 404 should be InvalidCredentials"},
		{418, InvalidCredentials, "HTTP 418 should be InvalidCredentials"},
		{200, ProviderError, "HTTP 200 (non-error) should default to ProviderError"},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			result := classifier.Classify(tt.statusCode, "")
			if result != tt.expected {
				t.Fatalf("Expected %v, got %v for status %d", tt.expected, result, tt.statusCode)
			}
		})
	}
}

func TestErrorClassifier_ProviderPatterns(t *testing.T) {
	classifier := NewErrorClassifier()

	tests := []struct {
		body        string
		expected    AuthErrorClassification
		description string
	}{
		{"Authentication Fails (governor)", InvalidCredentials, "DeepSeek auth failure"},
		{"invalid_api_key", InvalidCredentials, "Generic invalid API key"},
		{"insufficient_quota", RateLimited, "Generic insufficient quota"},
		{"rate_limit_exceeded", RateLimited, "Generic rate limit exceeded"},
		{"Rate limit hit", RateLimited, "Generic rate limit phrase"},
		{"quota exceeded", RateLimited, "Generic quota exceeded"},
		{"some random error", ProviderError, "Unknown error pattern"},
		{"", ProviderError, "Empty error body"},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			result := classifier.Classify(0, tt.body)
			if result != tt.expected {
				t.Fatalf("Expected %v, got %v for body '%s'", tt.expected, result, tt.body)
			}
		})
	}
}

func TestErrorClassifier_StatusCodePrecedence(t *testing.T) {
	classifier := NewErrorClassifier()

	// Status code should take precedence over body text
	result := classifier.Classify(401, "rate_limit_exceeded")
	if result != InvalidCredentials {
		t.Fatalf("Expected InvalidCredentials (status code precedence), got %v", result)
	}

	result = classifier.Classify(429, "invalid_api_key")
	if result != RateLimited {
		t.Fatalf("Expected RateLimited (status code precedence), got %v", result)
	}
}

func TestErrorClassifier_CaseInsensitive(t *testing.T) {
	classifier := NewErrorClassifier()

	tests := []struct {
		body     string
		expected AuthErrorClassification
	}{
		{"AUTHENTICATION FAILS (GOVERNOR)", InvalidCredentials},
		{"Invalid_API_Key", InvalidCredentials},
		{"INSUFFICIENT_QUOTA", RateLimited},
		{"Rate_Limit_Exceeded", RateLimited},
	}

	for _, tt := range tests {
		result := classifier.Classify(0, tt.body)
		if result != tt.expected {
			t.Fatalf("Expected %v, got %v for body '%s'", tt.expected, result, tt.body)
		}
	}
}

func TestErrorClassifier_RegisterMapping(t *testing.T) {
	classifier := NewErrorClassifier()

	// Register a custom pattern
	classifier.RegisterMapping("custom_auth_error", InvalidCredentials, "CustomProvider")

	result := classifier.Classify(0, "custom_auth_error")
	if result != InvalidCredentials {
		t.Fatalf("Expected InvalidCredentials for custom pattern, got %v", result)
	}

	// Original patterns should still work
	result = classifier.Classify(0, "invalid_api_key")
	if result != InvalidCredentials {
		t.Fatalf("Expected InvalidCredentials for original pattern, got %v", result)
	}
}

func TestErrorClassifier_ClassifyError(t *testing.T) {
	classifier := NewErrorClassifier()

	// Test with nil error
	result := classifier.ClassifyError(nil)
	if result != ProviderError {
		t.Fatalf("Expected ProviderError for nil error, got %v", result)
	}

	// Test with error containing known pattern
	err := &LLMAuthError{Message: "invalid_api_key"}
	result = classifier.ClassifyError(err)
	if result != InvalidCredentials {
		t.Fatalf("Expected InvalidCredentials, got %v", result)
	}

	// Test with error containing rate limit pattern
	err = &LLMAuthError{Message: "rate limit exceeded"}
	result = classifier.ClassifyError(err)
	if result != RateLimited {
		t.Fatalf("Expected RateLimited, got %v", result)
	}
}
