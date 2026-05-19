package db

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

// PostgresDriver implements PostgreSQL database connectivity
type PostgresDriver struct{}

// Connect establishes a PostgreSQL connection
func (d *PostgresDriver) Connect(host string, port int, database, username, password string) (*sql.DB, error) {
	if port == 0 {
		port = 5432
	}
	dsn := fmt.Sprintf("host=%s port=%d dbname=%s user=%s password=%s sslmode=prefer",
		host, port, database, username, password)
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize PostgreSQL driver: %w", err)
	}
	configurePool(db, DefaultPoolConfig())
	return db, nil
}
