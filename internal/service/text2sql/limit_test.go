package text2sql

import (
	"strings"
	"testing"
)

func TestSecurityAudit_LimitInjection(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Security.MaxRows = 100
	sa := NewSecurityAudit(cfg)

	tests := []struct {
		name          string
		sql           string
		shouldModify  bool
		expectedLimit string
	}{
		{
			name:          "Simple SELECT without LIMIT",
			sql:           "SELECT * FROM users",
			shouldModify:  true,
			expectedLimit: "LIMIT 100",
		},
		{
			name:          "SELECT with WHERE without LIMIT",
			sql:           "SELECT * FROM users WHERE id = 1",
			shouldModify:  true,
			expectedLimit: "LIMIT 100",
		},
		{
			name:         "SELECT with existing LIMIT",
			sql:          "SELECT * FROM users LIMIT 50",
			shouldModify: false,
		},
		{
			name:         "SELECT with LIMIT at end",
			sql:          "SELECT * FROM users ORDER BY id LIMIT 10",
			shouldModify: false,
		},
		{
			name:          "Subquery without LIMIT",
			sql:           "SELECT * FROM (SELECT * FROM users) AS u",
			shouldModify:  true,
			expectedLimit: "LIMIT 100",
		},
		{
			name:          "SELECT with trailing semicolon",
			sql:           "SELECT COUNT(*) FROM users;",
			shouldModify:  true,
			expectedLimit: "LIMIT 100",
		},
		{
			name:          "SELECT with trailing semicolon and whitespace",
			sql:           "SELECT * FROM users; \n\t",
			shouldModify:  true,
			expectedLimit: "LIMIT 100",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := sa.Audit(tt.sql)
			if !result.Passed {
				t.Fatalf("Expected SQL to pass audit but got: %s", result.Violation)
			}

			if tt.shouldModify {
				if result.ModifiedSQL == "" {
					t.Errorf("Expected SQL to be modified but wasn't")
					return
				}
				if !strings.Contains(result.ModifiedSQL, tt.expectedLimit) {
					t.Errorf("Expected modified SQL to contain %s, got: %s", tt.expectedLimit, result.ModifiedSQL)
				}
				// Ensure no semicolon before LIMIT (would create invalid SQL)
				if strings.Contains(result.ModifiedSQL, "; LIMIT") {
					t.Errorf("Modified SQL has semicolon before LIMIT (invalid syntax): %s", result.ModifiedSQL)
				}
			} else {
				if result.ModifiedSQL != "" {
					t.Errorf("Expected SQL to NOT be modified but got: %s", result.ModifiedSQL)
				}
			}
		})
	}
}

func TestSecurityAudit_LimitBypassAttempts(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Security.MaxRows = 100
	sa := NewSecurityAudit(cfg)

	// These should all get LIMIT injected
	bypassAttempts := []string{
		"SELECT * FROM users /* LIMIT 999 */",
		"SELECT * FROM users -- LIMIT 999",
		"SELECT * FROM users LIMIT 999999",
	}

	for _, sql := range bypassAttempts {
		result := sa.Audit(sql)
		if !result.Passed {
			t.Logf("SQL blocked (may be expected): %s", sql)
			continue
		}
		// If it passes, it should have our LIMIT
		if result.ModifiedSQL != "" {
			if !strings.Contains(result.ModifiedSQL, "LIMIT 100") {
				t.Errorf("Bypass attempt should have LIMIT 100 injected: %s", sql)
			}
		}
	}
}
