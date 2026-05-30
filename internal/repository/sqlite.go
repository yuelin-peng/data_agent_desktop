package repository

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	_ "modernc.org/sqlite"
)

// SQLiteDB wraps a sql.DB with migration support
type SQLiteDB struct {
	db     *sql.DB
	dbPath string
}

// NewSQLiteDB opens or creates the SQLite database at the given path
func NewSQLiteDB(dbPath string) (*SQLiteDB, error) {
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create database directory: %w", err)
	}

	// Check for corruption and recover if needed
	if _, err := os.Stat(dbPath); err == nil {
		if err := handleCorruption(dbPath); err != nil {
			return nil, err
		}
	}

	// Open with WAL mode, busy timeout, and performance tuning
	dsn := dbPath + "?_journal_mode=WAL&_busy_timeout=5000&_foreign_keys=1&_synchronous=NORMAL&_cache_size=-64000"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Performance tuning
	if _, err := db.Exec("PRAGMA wal_autocheckpoint = 1000"); err != nil {
		return nil, fmt.Errorf("failed to set WAL autocheckpoint: %w", err)
	}
	if _, err := db.Exec("PRAGMA page_size = 4096"); err != nil {
		return nil, fmt.Errorf("failed to set page size: %w", err)
	}
	if _, err := db.Exec("PRAGMA mmap_size = 268435456"); err != nil {
		return nil, fmt.Errorf("failed to set mmap size: %w", err)
	}

	return &SQLiteDB{db: db, dbPath: dbPath}, nil
}

// DB returns the underlying sql.DB
func (s *SQLiteDB) DB() *sql.DB {
	return s.db
}

// Close closes the database connection
func (s *SQLiteDB) Close() error {
	return s.db.Close()
}

// Path returns the database file path
func (s *SQLiteDB) Path() string {
	return s.dbPath
}

// Migrate runs all pending migrations in a transaction
func (s *SQLiteDB) Migrate(migrations []Migration) error {
	if err := s.createMigrationsTable(); err != nil {
		return fmt.Errorf("failed to create migrations table: %w", err)
	}

	for _, m := range migrations {
		applied, err := s.isMigrationApplied(m.Version)
		if err != nil {
			return fmt.Errorf("failed to check migration %s: %w", m.Version, err)
		}
		if applied {
			continue
		}

		if err := s.runMigration(m); err != nil {
			return fmt.Errorf("failed to run migration %s: %w", m.Version, err)
		}
	}

	return nil
}

func (s *SQLiteDB) createMigrationsTable() error {
	_, err := s.db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version TEXT PRIMARY KEY,
			applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`)
	return err
}

func (s *SQLiteDB) isMigrationApplied(version string) (bool, error) {
	var count int
	err := s.db.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE version = ?", version).Scan(&count)
	return count > 0, err
}

func (s *SQLiteDB) runMigration(m Migration) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if m.Func != nil {
		if err := m.Func(tx); err != nil {
			return err
		}
	} else {
		if _, err := tx.Exec(m.SQL); err != nil {
			return err
		}
	}

	if _, err := tx.Exec("INSERT INTO schema_migrations (version) VALUES (?)", m.Version); err != nil {
		return err
	}

	return tx.Commit()
}

// IntegrityCheck runs PRAGMA integrity_check and returns any errors
func (s *SQLiteDB) IntegrityCheck() error {
	var result string
	err := s.db.QueryRow("PRAGMA integrity_check").Scan(&result)
	if err != nil {
		return err
	}
	if result != "ok" {
		return fmt.Errorf("database integrity check failed: %s", result)
	}
	return nil
}

// Migration represents a database migration
type Migration struct {
	Version string
	SQL     string
	Func    func(*sql.Tx) error // Optional: if set, runs instead of SQL
}

// handleCorruption detects and recovers from corrupted database files
func handleCorruption(dbPath string) error {
	// Try to open and run integrity check
	testDB, err := sql.Open("sqlite", dbPath+"?_journal_mode=WAL")
	if err != nil {
		return nil // Can't open, let normal flow handle it
	}
	defer testDB.Close()

	var result string
	err = testDB.QueryRow("PRAGMA integrity_check").Scan(&result)
	if err == nil && result == "ok" {
		return nil // Database is healthy
	}

	// Database is corrupted - backup and recreate
	timestamp := time.Now().Format("20060102-150405")
	backupPath := dbPath + ".corrupt." + timestamp

	if err := os.Rename(dbPath, backupPath); err != nil {
		return fmt.Errorf("failed to backup corrupt database: %w", err)
	}

	// Also backup WAL and SHM files
	for _, ext := range []string{"-wal", "-shm"} {
		if _, err := os.Stat(dbPath + ext); err == nil {
			os.Rename(dbPath+ext, backupPath+ext)
		}
	}

	return fmt.Errorf("database was corrupted and has been backed up to %s. A new database will be created", backupPath)
}

// IsDiskFullError checks if an error is due to disk being full
func IsDiskFullError(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "no space left on device") ||
		strings.Contains(msg, "disk full") ||
		err == syscall.ENOSPC
}
