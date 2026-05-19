package db

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

// MySQLDriver implements MySQL database connectivity
type MySQLDriver struct{}

// Connect establishes a MySQL connection
func (d *MySQLDriver) Connect(host string, port int, database, username, password string) (*sql.DB, error) {
	if port == 0 {
		port = 3306
	}
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true&loc=Local",
		username, password, host, port, database)
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize MySQL driver: %w", err)
	}
	configurePool(db, DefaultPoolConfig())
	return db, nil
}
