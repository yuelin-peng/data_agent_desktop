package db

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
	_ "github.com/microsoft/go-mssqldb"
	_ "modernc.org/sqlite"
)

// Connector defines the interface for database connectors
type Connector interface {
	Connect(host string, port int, database, username, password string) (*sql.DB, error)
	Dialect() string
}

// MySQLConnector connects to MySQL databases
type MySQLConnector struct{}

func (c *MySQLConnector) Connect(host string, port int, database, username, password string) (*sql.DB, error) {
	if port == 0 {
		port = 3306
	}
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?timeout=10s",
		username, password, host, port, database)
	if database == "" {
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%d)/?timeout=10s",
			username, password, host, port)
	}
	return sql.Open("mysql", dsn)
}

func (c *MySQLConnector) Dialect() string { return "mysql" }

// PostgresConnector connects to PostgreSQL databases
type PostgresConnector struct{}

func (c *PostgresConnector) Connect(host string, port int, database, username, password string) (*sql.DB, error) {
	if port == 0 {
		port = 5432
	}
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable connect_timeout=10",
		host, port, username, password, database)
	if database == "" {
		dsn = fmt.Sprintf("host=%s port=%d user=%s password=%s sslmode=disable connect_timeout=10",
			host, port, username, password)
	}
	return sql.Open("postgres", dsn)
}

func (c *PostgresConnector) Dialect() string { return "postgres" }

// SQLServerConnector connects to SQL Server databases
type SQLServerConnector struct{}

func (c *SQLServerConnector) Connect(host string, port int, database, username, password string) (*sql.DB, error) {
	if port == 0 {
		port = 1433
	}
	dsn := fmt.Sprintf("sqlserver://%s:%s@%s:%d?database=%s&connection+timeout=10",
		username, password, host, port, database)
	if database == "" {
		dsn = fmt.Sprintf("sqlserver://%s:%s@%s:%d?connection+timeout=10",
			username, password, host, port)
	}
	return sql.Open("sqlserver", dsn)
}

func (c *SQLServerConnector) Dialect() string { return "sqlserver" }

// SQLiteConnector connects to SQLite databases
type SQLiteConnector struct{}

func (c *SQLiteConnector) Connect(host string, port int, database, username, password string) (*sql.DB, error) {
	driver := &SQLiteDriver{}
	return driver.Connect(host, port, database, username, password)
}

func (c *SQLiteConnector) Dialect() string { return "sqlite" }

// ConnectorFactory creates connectors by database type
func ConnectorFactory(dbType string) (Connector, error) {
	switch dbType {
	case "mysql":
		return &MySQLConnector{}, nil
	case "postgres":
		return &PostgresConnector{}, nil
	case "sqlserver":
		return &SQLServerConnector{}, nil
	case "sqlite":
		return &SQLiteConnector{}, nil
	default:
		return nil, fmt.Errorf("unsupported database type: %s", dbType)
	}
}

// TestConnection tests a database connection
func TestConnection(connector Connector, host string, port int, database, username, password string) (time.Duration, error) {
	start := time.Now()
	db, err := connector.Connect(host, port, database, username, password)
	if err != nil {
		return 0, err
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return 0, err
	}

	return time.Since(start), nil
}
