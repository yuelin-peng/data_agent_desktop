package repository

import (
	"database/sql"
	"testing"
)

// NewTestSQLiteDB creates an in-memory SQLite database for testing
func NewTestSQLiteDB(t *testing.T) (*SQLiteDB, error) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	return &SQLiteDB{db: db, dbPath: ":memory:"}, nil
}

// MustNewTestSQLiteDB creates an in-memory database or fails the test
func MustNewTestSQLiteDB(t *testing.T) *SQLiteDB {
	db, err := NewTestSQLiteDB(t)
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}
	return db
}
