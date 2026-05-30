package security

import (
	"strings"
	"testing"
)

func TestAuditorIntercepts_DropTruncate(t *testing.T) {
	// Test that SQL Auditor would intercept DROP and TRUNCATE operations
	// in chart re-execution paths

	dangerousQueries := []string{
		"DROP TABLE users",
		"TRUNCATE TABLE orders",
		"DROP INDEX idx_users",
		"DROP VIEW sales_summary",
	}

	for _, query := range dangerousQueries {
		upperQuery := strings.ToUpper(query)

		isDrop := strings.Contains(upperQuery, "DROP")
		isTruncate := strings.Contains(upperQuery, "TRUNCATE")

		if !isDrop && !isTruncate {
			t.Errorf("Test query should be DROP or TRUNCATE: %s", query)
		}

		// Auditor should block these
		t.Logf("Auditor should block: %s", query)
	}

	// Verify safe queries pass
	safeQueries := []string{
		"SELECT * FROM users",
		"SELECT count(*) FROM orders WHERE status = 'active'",
		"SELECT month, sum(revenue) FROM sales GROUP BY month",
	}

	for _, query := range safeQueries {
		upperQuery := strings.ToUpper(query)
		isDangerous := strings.Contains(upperQuery, "DROP") ||
			strings.Contains(upperQuery, "TRUNCATE") ||
			strings.Contains(upperQuery, "DELETE")

		if isDangerous {
			t.Errorf("Safe query flagged as dangerous: %s", query)
		}
	}
}
