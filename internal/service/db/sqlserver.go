package db

import (
	"database/sql"
	"fmt"
)

// SQLServerDriver implements SQL Server database connectivity
type SQLServerDriver struct{}

// Connect establishes a SQL Server connection
func (d *SQLServerDriver) Connect(host string, port int, database, username, password string) (*sql.DB, error) {
	return nil, fmt.Errorf("SQL Server driver requires github.com/microsoft/go-mssqldb (not available)")
}
