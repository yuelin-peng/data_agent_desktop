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

// ConnectionPoolConfig defines connection pool settings
type ConnectionPoolConfig struct {
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

// DefaultPoolConfig returns default pool configuration for network databases
func DefaultPoolConfig() *ConnectionPoolConfig {
	return &ConnectionPoolConfig{
		MaxOpenConns:    25,
		MaxIdleConns:    25,
		ConnMaxLifetime: 5 * time.Minute,
	}
}

// SQLitePoolConfig returns pool configuration for SQLite (single connection)
func SQLitePoolConfig() *ConnectionPoolConfig {
	return &ConnectionPoolConfig{
		MaxOpenConns:    1,
		MaxIdleConns:    1,
		ConnMaxLifetime: 1 * time.Hour,
	}
}

// configurePool applies connection pool settings to a database handle
func configurePool(db *sql.DB, config *ConnectionPoolConfig) {
	db.SetMaxOpenConns(config.MaxOpenConns)
	db.SetMaxIdleConns(config.MaxIdleConns)
	db.SetConnMaxLifetime(config.ConnMaxLifetime)
}

// MySQLConnector connects to MySQL databases
type MySQLConnector struct{}

func (c *MySQLConnector) Connect(host string, port int, database, username, password string) (*sql.DB, error) {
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

func (c *MySQLConnector) Dialect() string { return "mysql" }

// PostgresConnector connects to PostgreSQL databases
type PostgresConnector struct{}

func (c *PostgresConnector) Connect(host string, port int, database, username, password string) (*sql.DB, error) {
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

func (c *PostgresConnector) Dialect() string { return "postgres" }

// SQLServerConnector connects to SQL Server databases
type SQLServerConnector struct{}

func (c *SQLServerConnector) Connect(host string, port int, database, username, password string) (*sql.DB, error) {
	if port == 0 {
		port = 1433
	}
	dsn := fmt.Sprintf("sqlserver://%s:%s@%s:%d?database=%s",
		username, password, host, port, database)
	db, err := sql.Open("sqlserver", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize SQL Server driver: %w", err)
	}
	configurePool(db, DefaultPoolConfig())
	return db, nil
}

func (c *SQLServerConnector) Dialect() string { return "sqlserver" }

// SQLiteConnector connects to SQLite databases
type SQLiteConnector struct{}

func (c *SQLiteConnector) Connect(host string, port int, database, username, password string) (*sql.DB, error) {
	dsn := fmt.Sprintf("file:%s?_pragma=foreign_keys(1)", database)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize SQLite driver: %w", err)
	}
	configurePool(db, SQLitePoolConfig())
	return db, nil
}

func (c *SQLiteConnector) Dialect() string { return "sqlite" }

// ConnectorFactory creates connectors by database type (legacy, backward compatible)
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

// ConnectorFactoryFromRegistry creates connectors using the provider registry.
// Falls back to the legacy hardcoded factory for built-in types.
func ConnectorFactoryFromRegistry(dbType string, registry *ProviderRegistry) (Connector, error) {
	if registry != nil && registry.IsValidDBType(dbType) {
		strategyImpl, err := registry.GetConnectorType(dbType)
		if err == nil {
			switch strategyImpl {
			case "mysql":
				return &MySQLConnector{}, nil
			case "postgres":
				return &PostgresConnector{}, nil
			case "sqlserver":
				return &SQLServerConnector{}, nil
			case "sqlite":
				return &SQLiteConnector{}, nil
			}
		}
	}
	// Fallback to legacy factory
	return ConnectorFactory(dbType)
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
