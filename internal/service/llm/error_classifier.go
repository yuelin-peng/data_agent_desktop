package llm

import "strings"

// ProviderErrorMapping maps provider-specific error strings to classifications
type ProviderErrorMapping struct {
	Pattern        string
	Classification AuthErrorClassification
	ProviderHint   string
}

// defaultMappings is the built-in set of provider error patterns.
// These are checked in order; the first match wins.
var defaultMappings = []ProviderErrorMapping{
	{Pattern: "Authentication Fails (governor)", Classification: InvalidCredentials, ProviderHint: "DeepSeek"},
	{Pattern: "invalid_api_key", Classification: InvalidCredentials, ProviderHint: "Generic"},
	{Pattern: "insufficient_quota", Classification: RateLimited, ProviderHint: "Generic"},
	{Pattern: "rate_limit_exceeded", Classification: RateLimited, ProviderHint: "Generic"},
	{Pattern: "Rate limit", Classification: RateLimited, ProviderHint: "Generic"},
	{Pattern: "quota exceeded", Classification: RateLimited, ProviderHint: "Generic"},
}

// ErrorClassifier maps HTTP responses and error strings to AuthErrorClassification
type ErrorClassifier interface {
	Classify(statusCode int, errorBody string) AuthErrorClassification
	RegisterMapping(pattern string, classification AuthErrorClassification, providerHint string)
	ClassifyError(err error) AuthErrorClassification
}

// defaultErrorClassifier is the standard implementation of ErrorClassifier
type defaultErrorClassifier struct {
	mappings []ProviderErrorMapping
}

// NewErrorClassifier creates a new classifier with the default mappings
func NewErrorClassifier() ErrorClassifier {
	return &defaultErrorClassifier{
		mappings: defaultMappings,
	}
}

// RegisterMapping adds a custom provider error pattern
func (c *defaultErrorClassifier) RegisterMapping(pattern string, classification AuthErrorClassification, providerHint string) {
	c.mappings = append(c.mappings, ProviderErrorMapping{
		Pattern:        pattern,
		Classification: classification,
		ProviderHint:   providerHint,
	})
}

// Classify maps an HTTP status code and error body to an AuthErrorClassification.
// Status code takes precedence over string matching.
func (c *defaultErrorClassifier) Classify(statusCode int, errorBody string) AuthErrorClassification {
	switch statusCode {
	case 401, 403:
		return InvalidCredentials
	case 429:
		return RateLimited
	case 500, 502, 503, 504:
		return ProviderError
	}

	// For other status codes, try to match provider-specific strings
	lowerBody := strings.ToLower(errorBody)
	for _, mapping := range c.mappings {
		if strings.Contains(lowerBody, strings.ToLower(mapping.Pattern)) {
			return mapping.Classification
		}
	}

	// Default: if it's any 4xx, treat as invalid credentials; otherwise provider error
	if statusCode >= 400 && statusCode < 500 {
		return InvalidCredentials
	}
	return ProviderError
}

// ClassifyError classifies a raw error string without HTTP status code
func (c *defaultErrorClassifier) ClassifyError(err error) AuthErrorClassification {
	if err == nil {
		return ProviderError
	}
	return c.Classify(0, err.Error())
}
