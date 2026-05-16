package auditor

import (
	"strings"
	"testing"
)

func TestNewAuditor(t *testing.T) {
	a := NewAuditor()
	if a == nil {
		t.Fatal("NewAuditor returned nil")
	}
	if len(a.denyList) == 0 {
		t.Error("denyList should not be empty")
	}
	if len(a.whitelist) == 0 {
		t.Error("whitelist should not be empty")
	}
}

func TestAudit_AllowedStatements(t *testing.T) {
	a := NewAuditor()
	
	tests := []struct {
		name string
		sql  string
	}{
		{"simple select", "SELECT * FROM users"},
		{"select with where", "SELECT * FROM users WHERE id = 1"},
		{"select with join", "SELECT u.*, o.* FROM users u JOIN orders o ON u.id = o.user_id"},
		{"with cte", "WITH cte AS (SELECT * FROM users) SELECT * FROM cte"},
		{"uppercase select", "SELECT * FROM PRODUCTS"},
		{"lowercase select", "select * from products"},
		{"mixed case", "SeLeCt * FrOm UsErS"},
		{"select with or condition", "SELECT * FROM users WHERE id = 1 OR name = 'test'"},
		{"select with subquery", "SELECT * FROM users WHERE id IN (SELECT user_id FROM orders)"},
		{"select distinct", "SELECT DISTINCT category FROM products"},
		{"select with limit", "SELECT * FROM users LIMIT 10"},
		{"select with order", "SELECT * FROM users ORDER BY name ASC"},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := a.Audit(tt.sql)
			if !result.Passed {
				t.Errorf("Audit(%q): expected passed=true, got passed=false (reason: %s)",
					tt.sql, result.BlockedReason)
			}
			if result.RiskLevel != "low" {
				t.Errorf("Audit(%q): expected risk=low, got risk=%s", tt.sql, result.RiskLevel)
			}
		})
	}
}

func TestAudit_BlockedStatements(t *testing.T) {
	a := NewAuditor()
	
	tests := []struct {
		name         string
		sql          string
		expectIssue  string
	}{
		{"drop table", "DROP TABLE users", "Dangerous pattern"},
		{"delete from", "DELETE FROM users", "Dangerous pattern"},
		{"insert into", "INSERT INTO users VALUES (1)", "Dangerous pattern"},
		{"update set", "UPDATE users SET name = 'test'", "Dangerous pattern"},
		{"truncate", "TRUNCATE TABLE users", "Dangerous pattern"},
		{"alter table", "ALTER TABLE users ADD COLUMN age INT", "Dangerous pattern"},
		{"create table", "CREATE TABLE users (id INT)", "Dangerous pattern"},
		{"grant", "GRANT SELECT ON users TO admin", "Dangerous pattern"},
		{"revoke", "REVOKE SELECT ON users FROM admin", "Dangerous pattern"},
		{"semicolon injection", "SELECT * FROM users; DROP TABLE users", "Dangerous pattern"},
		{"into outfile", "SELECT * INTO OUTFILE '/tmp/data' FROM users", "Dangerous pattern"},
		{"load file", "SELECT LOAD_FILE('/etc/passwd')", "Dangerous pattern"},
		{"union select", "SELECT * FROM users UNION SELECT * FROM passwords", "Dangerous pattern"},
		{"sleep", "SELECT * FROM users WHERE SLEEP(5)", "Dangerous pattern"},
		{"benchmark", "SELECT BENCHMARK(1000000, MD5('test'))", "Dangerous pattern"},
		{"xp_cmdshell", "EXEC xp_cmdshell 'dir'", "Dangerous pattern"},
		{"sp_oamethod", "EXEC sp_OAMethod 'WScript.Shell', 'Run', 'calc.exe'", "Dangerous pattern"},
		{"not select", "SHOW TABLES", "not in allowed whitelist"},
		{"explain", "EXPLAIN SELECT * FROM users", "not in allowed whitelist"},
		{"empty string", "", "not in allowed whitelist"},
		{"whitespace only", "   ", "not in allowed whitelist"},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := a.Audit(tt.sql)
			if result.Passed {
				t.Errorf("Audit(%q): expected passed=false, got passed=true", tt.sql)
			}
			if result.RiskLevel != "high" {
				t.Errorf("Audit(%q): expected risk=high, got risk=%s", tt.sql, result.RiskLevel)
			}
			if len(result.DetectedIssues) == 0 {
				t.Errorf("Audit(%q): expected detected issues, got none", tt.sql)
			}
			found := false
			for _, issue := range result.DetectedIssues {
				if strings.Contains(issue, tt.expectIssue) || strings.Contains(strings.ToLower(issue), strings.ToLower(tt.expectIssue)) {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("Audit(%q): expected issue containing %q, got issues: %v", tt.sql, tt.expectIssue, result.DetectedIssues)
			}
		})
	}
}

func TestAudit_EdgeCases(t *testing.T) {
	a := NewAuditor()
	
	tests := []struct {
		name     string
		sql      string
		expected bool
	}{
		{"nil-like empty", "", false},
		{"very long select", "SELECT " + strings.Repeat("a,", 1000) + "b FROM t", true},
		{"select with unicode", "SELECT * FROM 用户", true},
		{"select with special chars", "SELECT * FROM users WHERE name = 'O\\'Brien'", true},
		{"select with comments", "SELECT /* comment */ * FROM users", true},
		{"nested subqueries", "SELECT * FROM (SELECT * FROM (SELECT * FROM users) AS inner_q) AS outer_q", true},
		{"select union allowed", "SELECT * FROM users UNION SELECT * FROM admins", false}, // UNION blocked by denylist
		{"select with drop in string", "SELECT 'DROP TABLE' AS hint FROM users", false}, // Contains DROP keyword
		{"with allowed", "WITH regional_sales AS (SELECT region, SUM(amount) AS total_sales FROM orders GROUP BY region) SELECT region, total_sales FROM regional_sales WHERE total_sales > (SELECT AVG(total_sales) FROM regional_sales)", true},
		{"intersect", "SELECT id FROM users INTERSECT SELECT user_id FROM orders", true},
		{"except", "SELECT id FROM users EXCEPT SELECT user_id FROM orders", true},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := a.Audit(tt.sql)
			if result.Passed != tt.expected {
				t.Errorf("Audit(%q): expected passed=%v, got passed=%v (reason: %s)",
					tt.sql, tt.expected, result.Passed, result.BlockedReason)
			}
		})
	}
}

func TestIsReadOnly(t *testing.T) {
	a := NewAuditor()
	
	tests := []struct {
		name     string
		sql      string
		expected bool
	}{
		{"simple select", "SELECT * FROM users", true},
		{"insert", "INSERT INTO users VALUES (1)", false},
		{"update", "UPDATE users SET name = 'x'", false},
		{"delete", "DELETE FROM users", false},
		{"drop", "DROP TABLE users", false},
		{"truncate", "TRUNCATE TABLE users", false},
		{"alter", "ALTER TABLE users ADD COLUMN x INT", false},
		{"create", "CREATE TABLE users (id INT)", false},
		{"grant", "GRANT SELECT ON users TO admin", false},
		{"revoke", "REVOKE SELECT ON users FROM admin", false},
		{"mixed case write", "InSeRt InTo UsErS", false},
		{"empty string", "", true},
		{"whitespace", "   ", true},
		{"select with insert in string", "SELECT 'INSERT INTO' FROM users", false}, // Heuristic catches INSERT anywhere in string
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := a.IsReadOnly(tt.sql)
			if result != tt.expected {
				t.Errorf("IsReadOnly(%q): expected %v, got %v", tt.sql, tt.expected, result)
			}
		})
	}
}

func TestAudit_ConcurrentAccess(t *testing.T) {
	a := NewAuditor()
	
	// Test concurrent access to the auditor
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func() {
			result := a.Audit("SELECT * FROM users")
			if !result.Passed {
				t.Error("concurrent audit should pass")
			}
			done <- true
		}()
	}
	
	for i := 0; i < 10; i++ {
		<-done
	}
}

func TestAuditResult_Struct(t *testing.T) {
	result := &AuditResult{
		Passed:         false,
		BlockedReason:  "test reason",
		RiskLevel:      "high",
		DetectedIssues: []string{"issue1", "issue2"},
	}
	
	if result.Passed {
		t.Error("expected Passed=false")
	}
	if result.BlockedReason != "test reason" {
		t.Errorf("expected BlockedReason='test reason', got %q", result.BlockedReason)
	}
	if len(result.DetectedIssues) != 2 {
		t.Errorf("expected 2 issues, got %d", len(result.DetectedIssues))
	}
}
