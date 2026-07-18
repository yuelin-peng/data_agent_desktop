package llm

import "fmt"

// AuthErrorClassification categorizes LLM authentication errors
type AuthErrorClassification int

const (
	MissingCredentials AuthErrorClassification = iota
	InvalidCredentials
	RateLimited
	ProviderError
	NetworkTimeout
)

// LLMAuthError is a structured error returned when LLM authentication fails
type LLMAuthError struct {
	Code           int
	Message        string
	Detail         string
	Classification AuthErrorClassification
}

func (e *LLMAuthError) Error() string {
	return fmt.Sprintf("[%d] %s: %s", e.Code, e.Message, e.Detail)
}

// NewLLMAuthError creates a new structured auth error
func NewLLMAuthError(code int, message, detail string, classification AuthErrorClassification) *LLMAuthError {
	return &LLMAuthError{
		Code:           code,
		Message:        message,
		Detail:         detail,
		Classification: classification,
	}
}

// Pre-defined auth errors
var (
	ErrMissingAPIKey = NewLLMAuthError(
		4601,
		"This model requires an API key. Visit the provider's website to get a free API key.",
		"",
		MissingCredentials,
	)
	ErrInvalidAPIKey = NewLLMAuthError(
		4602,
		"Authentication failed. Please check that your API key is correct and has not expired.",
		"",
		InvalidCredentials,
	)
	ErrRateLimited = NewLLMAuthError(
		4603,
		"Rate limit exceeded. The free tier has usage limits. Please wait a moment and try again, or consider upgrading your plan.",
		"",
		RateLimited,
	)
	ErrProviderError = NewLLMAuthError(
		4604,
		"The LLM provider is experiencing issues. Please try again in a moment.",
		"",
		ProviderError,
	)
)
