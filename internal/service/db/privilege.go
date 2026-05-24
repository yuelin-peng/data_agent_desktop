package db

import (
	"database/sql"
	"fmt"
)

// PrivilegeScanner checks database user privileges
type PrivilegeScanner struct{}

// NewPrivilegeScanner creates a new privilege scanner
func NewPrivilegeScanner() *PrivilegeScanner {
	return &PrivilegeScanner{}
}

// ScanPrivileges checks if the connected user has write privileges.
// Returns (hasWritePrivs, allowedOperations, error).
func (s *PrivilegeScanner) ScanPrivileges(db *sql.DB, dialect string) (bool, []string, error) {
	// Default to read-only with SELECT allowed
	allowedOps := []string{"SELECT"}

	switch dialect {
	case "postgres":
		// Attempt to detect write privileges via pg_roles
		var canCreate bool
		row := db.QueryRow(`SELECT rolcreatedb FROM pg_roles WHERE rolname = current_user()`)
		if err := row.Scan(&canCreate); err == nil && canCreate {
			return true, []string{"SELECT", "INSERT", "UPDATE", "DELETE", "CREATE"}, nil
		}
		return false, allowedOps, nil

	case "mysql":
		// Check SUPER privilege as a proxy for write access
		var priv string
		row := db.QueryRow(`SHOW GRANTS FOR CURRENT_USER()`)
		if err := row.Scan(&priv); err == nil {
			if containsAny(priv, []string{"ALL PRIVILEGES", "INSERT", "UPDATE", "DELETE"}) {
				return true, []string{"SELECT", "INSERT", "UPDATE", "DELETE", "CREATE"}, nil
			}
		}
		return false, allowedOps, nil

	case "sqlite":
		// SQLite has no user privileges; assume read-only for safety
		return false, allowedOps, nil

	default:
		return false, allowedOps, fmt.Errorf("privilege scanning not supported for dialect: %s", dialect)
	}
}

func containsAny(s string, subs []string) bool {
	for _, sub := range subs {
		if containsCaseInsensitive(s, sub) {
			return true
		}
	}
	return false
}

func containsCaseInsensitive(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub ||
		len(s) > 0 && len(sub) > 0 &&
			func() bool {
				for i := 0; i <= len(s)-len(sub); i++ {
					match := true
					for j := 0; j < len(sub); j++ {
						if s[i+j] != sub[j] {
							match = false
							break
						}
					}
					if match {
						return true
					}
				}
				return false
			}())
}
