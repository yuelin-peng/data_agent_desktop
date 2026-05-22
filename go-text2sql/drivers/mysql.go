package drivers

import (
	"database/sql"
	_ "github.com/go-sql-driver/mysql"
)

// RegisterMySQL registers the MySQL driver
func RegisterMySQL() string {
	return "mysql"
}

// OpenMySQL opens a MySQL connection
func OpenMySQL(dsn string) (*sql.DB, error) {
	return sql.Open("mysql", dsn)
}
