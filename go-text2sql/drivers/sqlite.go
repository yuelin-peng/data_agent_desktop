package drivers

import (
	"database/sql"
	_ "modernc.org/sqlite"
)

// RegisterSQLite registers the SQLite driver
func RegisterSQLite() string {
	return "sqlite"
}

// OpenSQLite opens a SQLite connection
func OpenSQLite(dsn string) (*sql.DB, error) {
	return sql.Open("sqlite", dsn)
}
