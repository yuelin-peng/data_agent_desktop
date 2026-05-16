package db

import (
	"database/sql"
	"fmt"
)

// MySQLDriver implements MySQL database connectivity
type MySQLDriver struct{}

// Connect establishes a MySQL connection
func (d *MySQLDriver) Connect(host string, port int, database, username, password string) (*sql.DB, error) {
	return nil, fmt.Errorf("MySQL driver requires github.com/go-sql-driver/mysql (not available)")
}
