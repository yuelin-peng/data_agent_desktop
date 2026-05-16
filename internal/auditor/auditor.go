package auditor

import (
	"fmt"
	"regexp"
	"strings"
)

// Auditor performs SQL safety checks
type Auditor struct {
	denyList  []*regexp.Regexp
	whitelist []string
}

// NewAuditor creates a new SQL auditor
func NewAuditor() *Auditor {
	a := &Auditor{
		whitelist: []string{"SELECT", "WITH", "CTE", "UNION", "INTERSECT", "EXCEPT"},
	}
	
	// Initialize deny list patterns
	patterns := []string{
		`(?i)\b(INSERT|UPDATE|DELETE|DROP|TRUNCATE|ALTER|CREATE|GRANT|REVOKE|EXEC|EXECUTE|SP_|XP_)\b`,
		`(?i);\s*(DROP|DELETE|TRUNCATE|UPDATE|INSERT|ALTER|CREATE)`,
		`(?i)INTO\s+OUTFILE`,
		`(?i)LOAD_FILE\s*\(`,
		`(?i)UNION\s+SELECT`,
		`(?i)SLEEP\s*\(`,
		`(?i)BENCHMARK\s*\(`,
	}
	
	for _, pattern := range patterns {
		if re, err := regexp.Compile(pattern); err == nil {
			a.denyList = append(a.denyList, re)
		}
	}
	
	return a
}

// AuditResult represents the result of a safety audit
type AuditResult struct {
	Passed         bool
	BlockedReason  string
	RiskLevel      string
	DetectedIssues []string
}

// Audit checks SQL for dangerous patterns
func (a *Auditor) Audit(sql string) *AuditResult {
	result := &AuditResult{
		Passed:         true,
		RiskLevel:      "low",
		DetectedIssues: []string{},
	}
	
	// Check deny list patterns
	for _, re := range a.denyList {
		if matches := re.FindAllString(sql, -1); len(matches) > 0 {
			result.Passed = false
			result.RiskLevel = "high"
			result.DetectedIssues = append(result.DetectedIssues, 
				fmt.Sprintf("Dangerous pattern detected: %s", strings.Join(matches, ", ")))
		}
	}
	
	// Check statement type whitelist
	if !a.isAllowedStatement(sql) {
		result.Passed = false
		result.RiskLevel = "high"
		result.DetectedIssues = append(result.DetectedIssues, 
			"Statement type not in allowed whitelist")
	}
	
	if !result.Passed {
		result.BlockedReason = strings.Join(result.DetectedIssues, "; ")
	}
	
	return result
}

// isAllowedStatement checks if the SQL starts with an allowed statement type
func (a *Auditor) isAllowedStatement(sql string) bool {
	trimmed := strings.TrimSpace(strings.ToUpper(sql))
	for _, allowed := range a.whitelist {
		if strings.HasPrefix(trimmed, allowed) {
			return true
		}
	}
	return false
}

// IsReadOnly checks if the query is read-only (heuristic)
func (a *Auditor) IsReadOnly(sql string) bool {
	upper := strings.ToUpper(sql)
	writeOps := []string{"INSERT", "UPDATE", "DELETE", "DROP", "TRUNCATE", "ALTER", "CREATE", "GRANT", "REVOKE"}
	for _, op := range writeOps {
		if strings.Contains(upper, op) {
			return false
		}
	}
	return true
}
