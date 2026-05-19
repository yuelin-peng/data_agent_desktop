package model

import (
	"fmt"
	"time"
)

// AppError represents a structured application error
type AppError struct {
	Code    int
	Message string
	Detail  string
}

func (e *AppError) Error() string {
	return fmt.Sprintf("[%d] %s: %s", e.Code, e.Message, e.Detail)
}

// ToDTO converts AppError to ErrorDTO
func (e *AppError) ToDTO() ErrorDTO {
	return ErrorDTO{
		Code:      e.Code,
		Message:   e.Message,
		Detail:    e.Detail,
		Timestamp: time.Now(),
		Severity:  "error",
	}
}

// Common error codes
const (
	ErrCodeBadRequest     = 400
	ErrCodeUnauthorized   = 401
	ErrCodeForbidden      = 403
	ErrCodeNotFound       = 404
	ErrCodeBadGateway     = 502
	ErrCodeServiceUnavailable = 503
)

// NewError creates a new AppError
func NewError(code int, message, detail string) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Detail:  detail,
	}
}

// Common errors
var (
	ErrLLMUnavailable = NewError(ErrCodeServiceUnavailable,
		"AI service is currently unavailable. Please try again later.",
		"cloud LLM service unreachable")

	ErrSafetyBlocked = NewError(ErrCodeForbidden,
		"This query was blocked for security reasons.",
		"SQL auditor blocked potentially dangerous query")

	ErrConnectionLost = NewError(ErrCodeBadGateway,
		"Database connection was lost. Please check your connection.",
		"database connection interrupted")

	ErrSchemaMismatch = NewError(ErrCodeBadRequest,
		"We couldn't understand that question for this database. Try rephrasing it.",
		"natural language could not be mapped to database schema")

	ErrNotFound = NewError(ErrCodeNotFound,
		"The requested resource was not found.",
		"")
)
