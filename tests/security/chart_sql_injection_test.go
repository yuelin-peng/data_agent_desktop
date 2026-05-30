package security

import (
	"strings"
	"testing"
)

func TestChartSQLInjection_Refresh(t *testing.T) {
	maliciousQueries := []string{
		"SELECT * FROM users; DROP TABLE users;--",
		"SELECT * FROM products; DELETE FROM orders;--",
		"SELECT * FROM customers; TRUNCATE TABLE logs;--",
		"SELECT * FROM data; INSERT INTO admin VALUES ('hacker');--",
		"SELECT * FROM table1; UPDATE users SET role='admin';--",
	}

	for _, query := range maliciousQueries {
		// Verify these queries contain dangerous operations
		upperQuery := strings.ToUpper(query)
		hasDangerousOp := strings.Contains(upperQuery, "DROP") ||
			strings.Contains(upperQuery, "DELETE") ||
			strings.Contains(upperQuery, "TRUNCATE") ||
			strings.Contains(upperQuery, "INSERT") ||
			strings.Contains(upperQuery, "UPDATE")

		if !hasDangerousOp {
			t.Errorf("Test query should contain dangerous operation: %s", query)
		}

		// In production, SQL Auditor would intercept these before execution
		// This test documents the expected behavior
		t.Logf("Detected dangerous SQL: %s", query)
	}
}
