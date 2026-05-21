package drivers

import (
	"database/sql"
	_ "github.com/microsoft/go-mssqldb"
)

// RegisterSQLServer registers the SQL Server driver
func RegisterSQLServer() string {
	return "sqlserver"
}

// OpenSQLServer opens a SQL Server connection
func OpenSQLServer(dsn string) (*sql.DB, error) {
	return sql.Open("sqlserver", dsn)
}
