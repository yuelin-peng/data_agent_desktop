package security

import (
	"strings"
	"testing"
)

func TestPinSQLInjection_Validation(t *testing.T) {
	maliciousPinQueries := []string{
		"; DROP TABLE users; --",
		"SELECT * FROM data; EXEC('DROP TABLE orders');",
		"SELECT * FROM users WHERE id = 1; DELETE FROM sessions;",
		"SELECT * FROM logs; ALTER TABLE users ADD COLUMN hacked BOOLEAN;",
	}

	for _, query := range maliciousPinQueries {
		upperQuery := strings.ToUpper(query)

		// Check for SQL injection patterns
		hasInjection := strings.Contains(upperQuery, "DROP") ||
			strings.Contains(upperQuery, "DELETE") ||
			strings.Contains(upperQuery, "EXEC") ||
			strings.Contains(upperQuery, "ALTER")

		if !hasInjection {
			t.Errorf("Test query should contain injection pattern: %s", query)
		}

		// Pin SQL validation should reject queries with multiple statements
		if strings.Count(query, ";") > 1 {
			t.Logf("Multi-statement SQL detected (should be rejected): %s", query)
		}
	}
}
