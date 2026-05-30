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
	ErrCodeBadRequest         = 400
	ErrCodeUnauthorized       = 401
	ErrCodeForbidden          = 403
	ErrCodeNotFound           = 404
	ErrCodeBadGateway         = 502
	ErrCodeServiceUnavailable = 503
)

// Model configuration error codes (4000-4099)
const (
	ErrCodeModelConfigInvalid   = 4000
	ErrCodeModelConfigNotFound  = 4001
	ErrCodeModelConfigDuplicate = 4002
	ErrCodeModelEndpointInvalid = 4003
)

// API key error codes (4100-4199)
const (
	ErrCodeAPIKeyInvalid          = 4100
	ErrCodeAPIKeyMissing          = 4101
	ErrCodeAPIKeyValidationFailed = 4102
)

// Local model discovery error codes (4200-4299)
const (
	ErrCodeLocalModelDiscoveryFailed = 4200
	ErrCodeLocalModelNotFound        = 4201
)

// Registry error codes (4300-4399)
const (
	ErrCodeRegistryLoadFailed = 4300
	ErrCodeRegistryOutdated   = 4301
)

// Model switching error codes (4400-4499)
const (
	ErrCodeModelSwitchFailed     = 4400
	ErrCodeContextWindowExceeded = 4401
)

// Chat/Storage error codes (4500-4599)
const (
	ErrCodeSessionNotFound       = 4500
	ErrCodeSessionCreateFailed   = 4501
	ErrCodeMessageSaveFailed     = 4502
	ErrCodeInvalidConnection     = 4503
	ErrCodeExportFailed          = 4504
	ErrCodeImportFailed          = 4505
	ErrCodeConfigInvalid         = 4506
	ErrCodeStorageCorrupted      = 4507
	ErrCodeDiskFull              = 4508
	ErrCodeDashboardNotFound     = 4510
	ErrCodeDashboardCreateFailed = 4511
	ErrCodeDashboardUpdateFailed = 4512
	ErrCodeChartPinFailed        = 4513
	ErrCodeChartUnpinFailed      = 4514
	ErrCodeChartNotFound         = 4515
	ErrCodeInvalidLayout         = 4516
	ErrCodeInputSaveFailed       = 4517
	ErrCodeQueryExecutionFailed  = 4518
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
