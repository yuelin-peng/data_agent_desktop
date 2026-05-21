package core

import (
	"fmt"
	"strings"

	"github.com/dataagent/desktop/go-text2sql/config"
)

// SecurityAudit handles SQL security auditing
type SecurityAudit struct {
	cfg *config.Config
}

// NewSecurityAudit creates a new security auditor
func NewSecurityAudit(cfg *config.Config) *SecurityAudit {
	return &SecurityAudit{cfg: cfg}
}

// Result represents the outcome of a security audit
type Result struct {
	Passed      bool   `json:"passed"`
	ModifiedSQL string `json:"modified_sql,omitempty"`
	OriginalSQL string `json:"original_sql"`
	Violation   string `json:"violation,omitempty"`
}

// Audit checks SQL for security violations and injects LIMIT
func (sa *SecurityAudit) Audit(sql string) *Result {
	original := sql
	result := &Result{
		Passed:      true,
		OriginalSQL: original,
	}

	// Parse and validate statements
	parser := NewSimpleParser()
	statements, err := parser.ParseStatements(sql)
	if err != nil {
		result.Passed = false
		result.Violation = fmt.Sprintf("SQL parsing failed: %v", err)
		return result
	}

	// Check for multiple statements (potential injection)
	if len(statements) > 1 {
		result.Passed = false
		result.Violation = "Multiple SQL statements detected - only single statements are allowed"
		return result
	}

	// Validate all statements are SELECT/CTE
	if ok, msg := parser.ValidateSelectOnly(statements); !ok {
		result.Passed = false
		result.Violation = msg
		return result
	}

	// Check for forbidden keywords (additional safety layer)
	lowerSQL := strings.ToLower(sql)
	for _, keyword := range sa.cfg.Security.ForbiddenKeywords {
		if strings.Contains(lowerSQL, strings.ToLower(keyword)) {
			result.Passed = false
			result.Violation = fmt.Sprintf("Forbidden keyword detected: %s", keyword)
			return result
		}
	}

	// Check for non-SELECT operations
	if !sa.isSelectOnly(lowerSQL) {
		result.Passed = false
		result.Violation = "Only SELECT operations are allowed"
		return result
	}

	// Inject LIMIT if not present
	modified := sa.injectLimit(sql)
	if modified != sql {
		result.ModifiedSQL = modified
	}

	return result
}

func (sa *SecurityAudit) isSelectOnly(sql string) bool {
	sql = strings.TrimSpace(sql)
	upper := strings.ToUpper(sql)

	// Must start with SELECT, WITH (CTEs), or EXPLAIN
	if strings.HasPrefix(upper, "SELECT") ||
		strings.HasPrefix(upper, "WITH") ||
		strings.HasPrefix(upper, "EXPLAIN") {
		return true
	}

	return false
}

func (sa *SecurityAudit) injectLimit(sql string) string {
	// Check if LIMIT already exists
	upper := strings.ToUpper(sql)
	if strings.Contains(upper, "LIMIT") {
		return sql
	}

	// Append LIMIT
	return fmt.Sprintf("%s LIMIT %d", strings.TrimSpace(sql), sa.cfg.Security.MaxRows)
}
