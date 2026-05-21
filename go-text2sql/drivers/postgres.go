package drivers

import (
	"database/sql"
	_ "github.com/lib/pq"
)

// RegisterPostgres registers the PostgreSQL driver
func RegisterPostgres() string {
	return "postgres"
}

// OpenPostgres opens a PostgreSQL connection
func OpenPostgres(dsn string) (*sql.DB, error) {
	return sql.Open("postgres", dsn)
}
