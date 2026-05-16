package db

import (
	"database/sql"
	"fmt"
)

// PostgresDriver implements PostgreSQL database connectivity
type PostgresDriver struct{}

// Connect establishes a PostgreSQL connection
func (d *PostgresDriver) Connect(host string, port int, database, username, password string) (*sql.DB, error) {
	return nil, fmt.Errorf("PostgreSQL driver requires github.com/lib/pq (not available)")
}
