package db

import (
	"database/sql"
	"fmt"
)

// SQLiteDriver implements SQLite database connectivity
type SQLiteDriver struct{}

// Connect establishes a SQLite connection
func (d *SQLiteDriver) Connect(host string, port int, database, username, password string) (*sql.DB, error) {
	return nil, fmt.Errorf("SQLite driver requires modernc.org/sqlite (not available)")
}
