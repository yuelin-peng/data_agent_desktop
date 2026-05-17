package db

import (
	"database/sql"
	"fmt"
	"strings"
)

// PrivilegeInfo holds privilege scan results
type PrivilegeInfo struct {
	HasWriteAccess bool     `json:"hasWriteAccess"`
	ElevatedPerms  []string `json:"elevatedPermissions"`
	IsReadOnly     bool     `json:"isReadOnly"`
}

// PrivilegeScanner checks database user privileges
type PrivilegeScanner struct{}

// NewPrivilegeScanner creates a new privilege scanner
func NewPrivilegeScanner() *PrivilegeScanner {
	return &PrivilegeScanner{}
}

// ScanPrivileges checks if the connected user has elevated (write) privileges
func (s *PrivilegeScanner) ScanPrivileges(db *sql.DB, dialect string) (*PrivilegeInfo, error) {
	if db == nil {
		return nil, fmt.Errorf("database connection is nil")
	}
	switch strings.ToLower(dialect) {
	case "mysql":
		return s.scanMySQL(db)
	case "postgres":
		return s.scanPostgres(db)
	case "sqlserver":
		return s.scanSQLServer(db)
	case "sqlite":
		return s.scanSQLite(db)
	default:
		return nil, fmt.Errorf("unsupported dialect for privilege scanning: %s", dialect)
	}
}

func (s *PrivilegeScanner) scanMySQL(db *sql.DB) (*PrivilegeInfo, error) {
	info := &PrivilegeInfo{IsReadOnly: true}

	rows, err := db.Query("SHOW GRANTS FOR CURRENT_USER()")
	if err != nil {
		// Fallback: try without parentheses
		rows, err = db.Query("SHOW GRANTS FOR CURRENT_USER")
		if err != nil {
			return info, fmt.Errorf("failed to query MySQL privileges: %w", err)
		}
	}
	defer rows.Close()

	writeKeywords := []string{"ALL PRIVILEGES", "INSERT", "UPDATE", "DELETE", "DROP", "CREATE", "ALTER", "INDEX"}

	for rows.Next() {
		var grant string
		if err := rows.Scan(&grant); err != nil {
			continue
		}
		grantUpper := strings.ToUpper(grant)
		for _, kw := range writeKeywords {
			if strings.Contains(grantUpper, kw) {
				info.HasWriteAccess = true
				info.IsReadOnly = false
				info.ElevatedPerms = append(info.ElevatedPerms, kw)
			}
		}
	}
	return info, nil
}

func (s *PrivilegeScanner) scanPostgres(db *sql.DB) (*PrivilegeInfo, error) {
	info := &PrivilegeInfo{IsReadOnly: true}

	query := `
		SELECT COUNT(*) FROM pg_roles 
		WHERE rolname = CURRENT_USER 
		AND (rolsuper = true OR rolcreaterole = true OR rolcreatedb = true)
	`
	var elevatedCount int
	if err := db.QueryRow(query).Scan(&elevatedCount); err != nil {
		return info, fmt.Errorf("failed to query PostgreSQL privileges: %w", err)
	}

	if elevatedCount > 0 {
		info.HasWriteAccess = true
		info.IsReadOnly = false
		info.ElevatedPerms = append(info.ElevatedPerms, "superuser or elevated role")
	}

	// Check table-level write permissions
	var tablePerms int
	tableQuery := `
		SELECT COUNT(*) FROM information_schema.table_privileges 
		WHERE grantee = CURRENT_USER 
		AND privilege_type IN ('INSERT', 'UPDATE', 'DELETE', 'TRUNCATE')
	`
	if err := db.QueryRow(tableQuery).Scan(&tablePerms); err == nil && tablePerms > 0 {
		info.HasWriteAccess = true
		info.IsReadOnly = false
		info.ElevatedPerms = append(info.ElevatedPerms, "table-level write permissions")
	}

	return info, nil
}

func (s *PrivilegeScanner) scanSQLServer(db *sql.DB) (*PrivilegeInfo, error) {
	info := &PrivilegeInfo{IsReadOnly: true}

	query := `
		SELECT COUNT(*) FROM fn_my_permissions(NULL, 'DATABASE') 
		WHERE permission_name IN ('INSERT', 'UPDATE', 'DELETE', 'CREATE TABLE', 'ALTER', 'DROP')
	`
	var writeCount int
	if err := db.QueryRow(query).Scan(&writeCount); err != nil {
		return info, fmt.Errorf("failed to query SQL Server privileges: %w", err)
	}

	if writeCount > 0 {
		info.HasWriteAccess = true
		info.IsReadOnly = false
		info.ElevatedPerms = append(info.ElevatedPerms, "database-level write permissions")
	}

	return info, nil
}

func (s *PrivilegeScanner) scanSQLite(db *sql.DB) (*PrivilegeInfo, error) {
	// SQLite has no user privilege system; we check if the database file is writable
	// by attempting a temporary write operation in a transaction
	info := &PrivilegeInfo{IsReadOnly: true}

	if db == nil {
		info.ElevatedPerms = []string{"read-only database file (no connection)"}
		return info, nil
	}

	_, err := db.Exec("CREATE TABLE __priv_test__ (id INTEGER)")
	if err == nil {
		info.HasWriteAccess = true
		info.IsReadOnly = false
		info.ElevatedPerms = append(info.ElevatedPerms, "write access to database file")
		db.Exec("DROP TABLE __priv_test__")
	} else {
		info.ElevatedPerms = []string{"read-only database file"}
	}

	return info, nil
}

// IsElevated returns true if the connection has write privileges beyond read-only
func (s *PrivilegeScanner) IsElevated(db *sql.DB, dialect string) (bool, error) {
	info, err := s.ScanPrivileges(db, dialect)
	if err != nil {
		return false, err
	}
	return info.HasWriteAccess, nil
}
