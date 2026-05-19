package db

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

// SQLiteDriver implements SQLite database connectivity
type SQLiteDriver struct{}

// Connect establishes a SQLite connection
func (d *SQLiteDriver) Connect(host string, port int, database, username, password string) (*sql.DB, error) {
	dsn := fmt.Sprintf("file:%s?_pragma=foreign_keys(1)", database)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize SQLite driver: %w", err)
	}
	configurePool(db, SQLitePoolConfig())
	return db, nil
}
