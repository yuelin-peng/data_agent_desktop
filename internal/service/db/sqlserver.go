package db

import (
	"database/sql"
	"fmt"

	_ "github.com/microsoft/go-mssqldb"
)

// SQLServerDriver implements SQL Server database connectivity
type SQLServerDriver struct{}

// Connect establishes a SQL Server connection
func (d *SQLServerDriver) Connect(host string, port int, database, username, password string) (*sql.DB, error) {
	if port == 0 {
		port = 1433
	}
	dsn := fmt.Sprintf("sqlserver://%s:%s@%s:%d?database=%s",
		username, password, host, port, database)
	db, err := sql.Open("sqlserver", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize SQL Server driver: %w", err)
	}
	configurePool(db, DefaultPoolConfig())
	return db, nil
}
