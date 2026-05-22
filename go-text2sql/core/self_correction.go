package core

import (
	"fmt"
	"strings"

	"github.com/dataagent/desktop/go-text2sql/config"
)

// SelfCorrection handles error feedback and retry logic
type SelfCorrection struct {
	cfg *config.Config
}

// NewSelfCorrection creates a new self-correction handler
func NewSelfCorrection(cfg *config.Config) *SelfCorrection {
	return &SelfCorrection{cfg: cfg}
}

// CanRetry checks if another retry attempt is allowed
func (sc *SelfCorrection) CanRetry(attempt int) bool {
	return attempt <= sc.cfg.Execution.MaxRetries
}

// ErrorCategory classifies database errors
type ErrorCategory string

const (
	ErrorTableNotFound   ErrorCategory = "table_not_found"
	ErrorColumnNotFound  ErrorCategory = "column_not_found"
	ErrorSyntax          ErrorCategory = "syntax_error"
	ErrorPermission      ErrorCategory = "permission_error"
	ErrorUnknown         ErrorCategory = "unknown"
)

// ErrorInfo holds structured error information
type ErrorInfo struct {
	Category    ErrorCategory
	RawError    string
	UserMessage string
	Suggestion  string
}

// BuildCorrectionPrompt creates a prompt for fixing SQL errors
func (sc *SelfCorrection) BuildCorrectionPrompt(originalSQL string, dbError string) string {
	info := sc.ClassifyError(dbError)

	var b strings.Builder

	b.WriteString("You are a SQL debugging expert. The following SQL query failed.\n\n")
	b.WriteString(fmt.Sprintf("Original SQL:\n%s\n\n", originalSQL))
	b.WriteString(fmt.Sprintf("Error Type: %s\n", info.Category))
	b.WriteString(fmt.Sprintf("Error Details: %s\n\n", info.RawError))

	if info.Suggestion != "" {
		b.WriteString(fmt.Sprintf("Hint: %s\n\n", info.Suggestion))
	}

	b.WriteString("Instructions:\n")
	b.WriteString("- Fix the SQL error while preserving the original intent\n")
	b.WriteString("- Generate ONLY SELECT queries (no DELETE, DROP, UPDATE, INSERT, ALTER, TRUNCATE)\n")
	b.WriteString("- Return raw SQL only, no markdown, no explanations\n")
	b.WriteString("- Ensure all table and column names exist in the schema\n\n")
	b.WriteString("Corrected SQL:")

	return b.String()
}

// ClassifyError categorizes a database error
func (sc *SelfCorrection) ClassifyError(dbError string) ErrorInfo {
	lowerErr := strings.ToLower(dbError)

	// Table not found patterns
	if strings.Contains(lowerErr, "doesn't exist") ||
		strings.Contains(lowerErr, "does not exist") ||
		strings.Contains(lowerErr, "error 1146") ||
		strings.Contains(lowerErr, "unknown table") ||
		strings.Contains(lowerErr, "relation") && strings.Contains(lowerErr, "does not exist") {
		return ErrorInfo{
			Category:    ErrorTableNotFound,
			RawError:    dbError,
			UserMessage: "A table referenced in the query doesn't exist",
			Suggestion:  "Check that all table names are spelled correctly and exist in the database schema",
		}
	}

	// Column not found patterns
	if strings.Contains(lowerErr, "unknown column") ||
		strings.Contains(lowerErr, "error 1054") ||
		strings.Contains(lowerErr, "column not found") ||
		strings.Contains(lowerErr, "no such column") {
		return ErrorInfo{
			Category:    ErrorColumnNotFound,
			RawError:    dbError,
			UserMessage: "A column referenced in the query doesn't exist",
			Suggestion:  "Check that all column names are spelled correctly and belong to the referenced tables",
		}
	}

	// Syntax error patterns
	if strings.Contains(lowerErr, "syntax error") ||
		strings.Contains(lowerErr, "syntax") && strings.Contains(lowerErr, "error") ||
		strings.Contains(lowerErr, "near") && strings.Contains(lowerErr, "unexpected") {
		return ErrorInfo{
			Category:    ErrorSyntax,
			RawError:    dbError,
			UserMessage: "The SQL syntax is incorrect",
			Suggestion:  "Review SQL syntax for the specific database dialect",
		}
	}

	// Permission errors
	if strings.Contains(lowerErr, "permission") ||
		strings.Contains(lowerErr, "access denied") ||
		strings.Contains(lowerErr, "not authorized") {
		return ErrorInfo{
			Category:    ErrorPermission,
			RawError:    dbError,
			UserMessage: "Insufficient permissions to execute this query",
			Suggestion:  "Ensure the database user has SELECT privileges on the required tables",
		}
	}

	return ErrorInfo{
		Category:    ErrorUnknown,
		RawError:    dbError,
		UserMessage: "An unexpected database error occurred",
		Suggestion:  "Review the error details and verify the query logic",
	}
}

// ExtractErrorMessage extracts a user-friendly error from a database error
func (sc *SelfCorrection) ExtractErrorMessage(err error) string {
	if err == nil {
		return ""
	}

	msg := err.Error()

	// Common error patterns
	if strings.Contains(msg, "Error 1146") || strings.Contains(msg, "doesn't exist") {
		return "Table not found"
	}

	if strings.Contains(msg, "Error 1054") || strings.Contains(msg, "Unknown column") {
		return "Column not found"
	}

	if strings.Contains(msg, "syntax error") {
		return "SQL syntax error"
	}

	// Return sanitized message (truncate if too long)
	if len(msg) > 200 {
		msg = msg[:200] + "..."
	}

	return msg
}
