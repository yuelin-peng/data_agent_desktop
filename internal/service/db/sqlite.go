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
	// For SQLite, host is the file path
	path := host
	if path == "" {
		path = database
	}
	if path == "" {
		path = ":memory:"
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("failed to open SQLite database: %w", err)
	}

	// Verify connection
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping SQLite database: %w", err)
	}

	return db, nil
}
