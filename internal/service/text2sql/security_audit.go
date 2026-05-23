package text2sql

import (
	"fmt"
	"strings"
)

// SecurityAudit handles SQL security auditing
type SecurityAudit struct {
	cfg *Config
}

// NewSecurityAudit creates a new security auditor
func NewSecurityAudit(cfg *Config) *SecurityAudit {
	return &SecurityAudit{cfg: cfg}
}

// Result represents the outcome of a security audit
type Result struct {
	Passed      bool   `json:"passed"`
	ModifiedSQL string `json:"modified_sql,omitempty"`
	OriginalSQL string `json:"original_sql"`
	Violation   string `json:"violation,omitempty"`
}

// AuditSamplingQuery validates that a sampling query is safe (SELECT-only, no mutations)
func (sa *SecurityAudit) AuditSamplingQuery(sql string) *Result {
	result := &Result{
		Passed:      true,
		OriginalSQL: sql,
	}

	// Sampling queries must be SELECT-only
	lowerSQL := strings.ToLower(sql)
	if !sa.isSelectOnly(lowerSQL) {
		result.Passed = false
		result.Violation = "Sampling query must be SELECT-only"
		return result
	}

	// Check for forbidden keywords
	for _, keyword := range sa.cfg.Security.ForbiddenKeywords {
		if sa.containsWord(lowerSQL, strings.ToLower(keyword)) {
			result.Passed = false
			result.Violation = fmt.Sprintf("Forbidden keyword in sampling query: %s", keyword)
			return result
		}
	}

	return result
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
		if sa.containsWord(lowerSQL, strings.ToLower(keyword)) {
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

// containsWord checks if keyword appears as a whole word in sql (not as a substring of another word)
func (sa *SecurityAudit) containsWord(sql, keyword string) bool {
	idx := strings.Index(sql, keyword)
	for idx != -1 {
		// Check character before match
		before := idx == 0 || !isLetter(sql[idx-1])
		// Check character after match
		after := idx+len(keyword) == len(sql) || !isLetter(sql[idx+len(keyword)])

		if before && after {
			return true
		}
		// Search for next occurrence
		nextIdx := strings.Index(sql[idx+1:], keyword)
		if nextIdx == -1 {
			break
		}
		idx += 1 + nextIdx
	}
	return false
}

func isLetter(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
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

	// Strip trailing semicolon to avoid creating invalid SQL like "SELECT ...; LIMIT 100"
	sql = strings.TrimSpace(sql)
	sql = strings.TrimSuffix(sql, ";")
	sql = strings.TrimSpace(sql)

	// Append LIMIT
	return fmt.Sprintf("%s LIMIT %d", sql, sa.cfg.Security.MaxRows)
}
