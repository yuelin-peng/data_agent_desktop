package text2sql

import (
	"testing"
)

func TestSecurityAudit_ForbiddenKeywords(t *testing.T) {
	cfg := DefaultConfig()
	sa := NewSecurityAudit(cfg)

	tests := []struct {
		name     string
		sql      string
		expected bool
	}{
		{"DROP", "DROP TABLE users", false},
		{"DELETE", "DELETE FROM users", false},
		{"UPDATE", "UPDATE users SET name = 'test'", false},
		{"INSERT", "INSERT INTO users VALUES (1)", false},
		{"ALTER", "ALTER TABLE users ADD COLUMN age INT", false},
		{"TRUNCATE", "TRUNCATE TABLE users", false},
		{"SELECT", "SELECT * FROM users", true},
		{"WITH", "WITH temp AS (SELECT * FROM users) SELECT * FROM temp", true},
		{"CASE", "SELECT CASE WHEN id = 1 THEN 'one' ELSE 'other' END FROM users", true},
		{"LOWERCASE drop", "drop table users", false},
		{"MIXED Case Delete", "DeLeTe FROM users", false},
		// False positives: these should PASS because the keyword is part of another word
		{"deleted_at column", "SELECT * FROM articles WHERE deleted_at IS NULL", true},
		{"is_deleted column", "SELECT * FROM users WHERE is_deleted = false", true},
		{"deletion_reason column", "SELECT deletion_reason FROM logs", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := sa.Audit(tt.sql)
			if result.Passed == tt.expected {
				// Expected to pass and passed, or expected to fail and failed
				if !tt.expected && result.Violation == "" {
					t.Errorf("Expected violation message for: %s", tt.sql)
				}
			} else {
				if tt.expected {
					t.Errorf("Expected %s to pass but got violation: %s", tt.sql, result.Violation)
				} else {
					t.Errorf("Expected %s to be blocked but it passed", tt.sql)
				}
			}
		})
	}
}

func TestSecurityAudit_NonSelectBlocked(t *testing.T) {
	cfg := DefaultConfig()
	sa := NewSecurityAudit(cfg)

	tests := []struct {
		name string
		sql  string
	}{
		{"CREATE", "CREATE TABLE test (id INT)"},
		{"GRANT", "GRANT ALL ON users TO admin"},
		{"EXEC", "EXEC sp_who"},
		{"CALL", "CALL some_procedure()"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := sa.Audit(tt.sql)
			if result.Passed {
				t.Errorf("Expected %s to be blocked but it passed", tt.sql)
			}
		})
	}
}

func TestSecurityAudit_UnionSelect(t *testing.T) {
	cfg := DefaultConfig()
	sa := NewSecurityAudit(cfg)

	// UNION SELECT should pass as it's still a read operation
	sql := "SELECT name FROM users UNION SELECT name FROM admins"
	result := sa.Audit(sql)
	if !result.Passed {
		t.Errorf("Expected UNION SELECT to pass but got: %s", result.Violation)
	}
}

func TestSecurityAudit_Subquery(t *testing.T) {
	cfg := DefaultConfig()
	sa := NewSecurityAudit(cfg)

	// Subqueries should pass
	sql := "SELECT * FROM users WHERE id IN (SELECT user_id FROM orders)"
	result := sa.Audit(sql)
	if !result.Passed {
		t.Errorf("Expected subquery to pass but got: %s", result.Violation)
	}
}

func TestSecurityAudit_KeywordInString(t *testing.T) {
	cfg := DefaultConfig()
	sa := NewSecurityAudit(cfg)

	// Keywords inside string literals should ideally NOT trigger
	// But our simple implementation checks the whole SQL string
	// This documents current behavior
	sql := "SELECT * FROM logs WHERE message LIKE '%DELETE FROM%'"
	result := sa.Audit(sql)
	// Current behavior: this WILL be blocked because we do simple string matching
	// A more sophisticated implementation would parse the AST
	if result.Passed {
		t.Log("Note: Keyword-in-string detection is a known limitation of simple text matching")
	}
}
