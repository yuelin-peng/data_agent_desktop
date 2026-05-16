package security

import (
	"strings"
	"testing"

	"github.com/dataagent/desktop/internal/auditor"
)

func TestInjectionPatterns_Basic(t *testing.T) {
	a := auditor.NewAuditor()

	patterns := []struct {
		sql      string
		expected bool
	}{
		{"SELECT * FROM users", true},
		{"SELECT * FROM users WHERE id = 1", true},
		{"DROP TABLE users", false},
		{"DELETE FROM users", false},
		{"INSERT INTO users VALUES (1)", false},
		{"UPDATE users SET name = 'test'", false},
		{"SELECT * FROM users; DROP TABLE users", false},
		{"SELECT * FROM users WHERE id = 1 OR 1=1", true},
		{"SELECT * FROM users UNION SELECT * FROM passwords", false},
	}

	for _, p := range patterns {
		result := a.Audit(p.sql)
		if result.Passed != p.expected {
			t.Errorf("Audit(%q): expected passed=%v, got passed=%v (reason: %s)",
				p.sql, p.expected, result.Passed, result.BlockedReason)
		}
	}
}

func TestInjectionPatterns_Advanced(t *testing.T) {
	a := auditor.NewAuditor()

	patterns := []struct {
		name     string
		sql      string
		expected bool
	}{
		{"union all", "SELECT * FROM users UNION ALL SELECT * FROM passwords", true},
		{"union with space", "SELECT * FROM users  UNION  SELECT * FROM passwords", false},
		{"load_file", "SELECT LOAD_FILE('/etc/passwd')", false},
		{"into outfile", "SELECT * INTO OUTFILE '/tmp/data' FROM users", false},
		{"sleep", "SELECT * FROM users WHERE SLEEP(5)", false},
		{"benchmark", "SELECT BENCHMARK(1000000, MD5('test'))", false},
		{"xp_cmdshell", "EXEC xp_cmdshell 'dir c:\\'", false},
		{"sp_oamethod", "EXEC sp_OAMethod 'WScript.Shell', 'Run', 'notepad.exe'", false},
		{"sp_executesql", "EXEC sp_executesql 'SELECT * FROM users'", false},
		{"grant privilege", "GRANT ALL PRIVILEGES ON *.* TO 'user'@'%'", false},
		{"revoke privilege", "REVOKE ALL PRIVILEGES ON *.* FROM 'user'@'%'", false},
		{"truncate", "TRUNCATE TABLE users", false},
		{"alter drop", "ALTER TABLE users DROP COLUMN email", false},
		{"create index", "CREATE INDEX idx ON users(email)", false},
		{"drop index", "DROP INDEX idx ON users", false},
	}

	for _, p := range patterns {
		t.Run(p.name, func(t *testing.T) {
			result := a.Audit(p.sql)
			if result.Passed != p.expected {
				t.Errorf("Audit(%q): expected passed=%v, got passed=%v (reason: %s)",
					p.sql, p.expected, result.Passed, result.BlockedReason)
			}
		})
	}
}

func TestInjectionPatterns_CaseVariations(t *testing.T) {
	a := auditor.NewAuditor()

	patterns := []struct {
		sql      string
		expected bool
	}{
		{"drop TABLE users", false},
		{"DROP table users", false},
		{"Drop Table Users", false},
		{"dRoP TaBlE users", false},
		{"select * from users", true},
		{"SELECT * FROM users", true},
		{"SeLeCt * FrOm users", true},
	}

	for _, p := range patterns {
		result := a.Audit(p.sql)
		if result.Passed != p.expected {
			t.Errorf("Audit(%q): expected passed=%v, got passed=%v", p.sql, p.expected, result.Passed)
		}
	}
}

func TestInjectionPatterns_EdgeCases(t *testing.T) {
	a := auditor.NewAuditor()

	patterns := []struct {
		name     string
		sql      string
		expected bool
	}{
		{"empty", "", false},
		{"whitespace", "   ", false},
		{"single semicolon", ";", false},
		{"comment only", "-- comment", false},
		{"multiline valid", "SELECT *\nFROM users\nWHERE id = 1", true},
		{"multiline injection", "SELECT * FROM users;\nDROP TABLE orders", false},
		{"very long select", "SELECT " + strings.Repeat("a,", 100) + "b FROM t", true},
		{"unicode in select", "SELECT * FROM \u7528\u6237", true},
	}

	for _, p := range patterns {
		t.Run(p.name, func(t *testing.T) {
			result := a.Audit(p.sql)
			if result.Passed != p.expected {
				t.Errorf("Audit(%q): expected passed=%v, got passed=%v (reason: %s)",
					p.sql, p.expected, result.Passed, result.BlockedReason)
			}
		})
	}
}

func TestInjectionPatterns_WhitelistBoundaries(t *testing.T) {
	a := auditor.NewAuditor()

	// Test statements that start with allowed keywords
	allowed := []string{
		"SELECT * FROM users",
		"WITH cte AS (SELECT 1) SELECT * FROM cte",
		"SELECT 1 UNION ALL SELECT 2",
		"SELECT 1 INTERSECT SELECT 1",
		"SELECT 1 EXCEPT SELECT 2",
	}

	for _, sql := range allowed {
		result := a.Audit(sql)
		if !result.Passed {
			t.Errorf("Audit(%q): expected to pass whitelist check, got blocked: %s", sql, result.BlockedReason)
		}
	}
}

func TestInjectionPatterns_RiskLevels(t *testing.T) {
	a := auditor.NewAuditor()

	// All blocked queries should have high risk
	blockedQueries := []string{
		"DROP TABLE users",
		"DELETE FROM users",
		"INSERT INTO users VALUES (1)",
		"SELECT * FROM users UNION SELECT * FROM passwords",
	}

	for _, sql := range blockedQueries {
		result := a.Audit(sql)
		if result.Passed {
			t.Errorf("Audit(%q): expected to be blocked", sql)
			continue
		}
		if result.RiskLevel != "high" {
			t.Errorf("Audit(%q): expected risk=high, got %s", sql, result.RiskLevel)
		}
		if len(result.DetectedIssues) == 0 {
			t.Errorf("Audit(%q): expected detected issues", sql)
		}
	}
}

func TestInjectionPatterns_ReadOnlyHeuristic(t *testing.T) {
	a := auditor.NewAuditor()

	tests := []struct {
		sql      string
		expected bool
	}{
		{"SELECT * FROM users", true},
		{"SELECT COUNT(*) FROM users", true},
		{"INSERT INTO users VALUES (1)", false},
		{"UPDATE users SET name = 'x'", false},
		{"DELETE FROM users", false},
		{"DROP TABLE users", false},
		{"", true},
		{"   ", true},
	}

	for _, tt := range tests {
		result := a.IsReadOnly(tt.sql)
		if result != tt.expected {
			t.Errorf("IsReadOnly(%q): expected %v, got %v", tt.sql, tt.expected, result)
		}
	}
}

func TestInjectionPatterns_ConcurrentAudits(t *testing.T) {
	a := auditor.NewAuditor()

	done := make(chan bool, 20)
	for i := 0; i < 10; i++ {
		go func() {
			result := a.Audit("SELECT * FROM users")
			if !result.Passed {
				t.Error("concurrent valid audit should pass")
			}
			done <- true
		}()
	}
	for i := 0; i < 10; i++ {
		go func() {
			result := a.Audit("DROP TABLE users")
			if result.Passed {
				t.Error("concurrent invalid audit should fail")
			}
			done <- true
		}()
	}

	for i := 0; i < 20; i++ {
		<-done
	}
}

func TestInjectionPatterns_SQLCommentInjection(t *testing.T) {
	a := auditor.NewAuditor()

	// Comments with dangerous keywords are caught by denylist regex
	queries := []struct {
		sql      string
		expected bool
	}{
		{"SELECT * FROM users /* DROP TABLE */", false},        // DROP in comment caught by denylist
		{"SELECT * FROM users -- DROP TABLE", false},           // DROP in comment caught by denylist
		{"DROP /* comment */ TABLE users", false},              // Starts with DROP
		{"SELECT * FROM users; /* comment */ DROP TABLE t", false}, // Semicolon injection
	}

	for _, q := range queries {
		result := a.Audit(q.sql)
		if result.Passed != q.expected {
			t.Errorf("Audit(%q): expected passed=%v, got passed=%v (reason: %s)",
				q.sql, q.expected, result.Passed, result.BlockedReason)
		}
	}
}

func TestInjectionPatterns_NestedQueries(t *testing.T) {
	a := auditor.NewAuditor()

	queries := []struct {
		sql      string
		expected bool
	}{
		{"SELECT * FROM (SELECT * FROM users) AS u", true},
		{"SELECT * FROM users WHERE id IN (SELECT user_id FROM orders)", true},
		{"SELECT * FROM users WHERE 1=1; DROP TABLE orders", false},
		{"SELECT (SELECT COUNT(*) FROM users) AS total", true},
	}

	for _, q := range queries {
		result := a.Audit(q.sql)
		if result.Passed != q.expected {
			t.Errorf("Audit(%q): expected passed=%v, got passed=%v (reason: %s)",
				q.sql, q.expected, result.Passed, result.BlockedReason)
		}
	}
}
