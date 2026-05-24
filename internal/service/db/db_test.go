package db

import (
	"os"
	"testing"
)

func TestConnectorFactory(t *testing.T) {
	tests := []struct {
		name        string
		dbType      string
		wantErr     bool
		wantDialect string
	}{
		{"mysql", "mysql", false, "mysql"},
		{"postgres", "postgres", false, "postgres"},
		{"sqlserver", "sqlserver", false, "sqlserver"},
		{"sqlite", "sqlite", false, "sqlite"},
		{"unknown", "oracle", true, ""},
		{"empty", "", true, ""},
		{"case sensitivity", "MySQL", true, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conn, err := ConnectorFactory(tt.dbType)
			if tt.wantErr {
				if err == nil {
					t.Errorf("ConnectorFactory(%q): expected error, got nil", tt.dbType)
				}
				return
			}
			if err != nil {
				t.Errorf("ConnectorFactory(%q): unexpected error: %v", tt.dbType, err)
				return
			}
			if conn.Dialect() != tt.wantDialect {
				t.Errorf("ConnectorFactory(%q): expected dialect=%q, got %q", tt.dbType, tt.wantDialect, conn.Dialect())
			}
		})
	}
}

func TestMySQLConnector_DefaultPort(t *testing.T) {
	conn := &MySQLConnector{}
	if conn.Dialect() != "mysql" {
		t.Errorf("expected dialect=mysql, got %q", conn.Dialect())
	}

	// sql.Open is lazy - it doesn't actually connect, so this succeeds
	db, err := conn.Connect("localhost", 0, "test", "user", "pass")
	if err != nil {
		t.Fatalf("unexpected error initializing MySQL driver: %v", err)
	}
	defer db.Close()

	// TestConnection will fail because there's no real database
	_, err = TestConnection(conn, "localhost", 3306, "test", "user", "pass")
	if err == nil {
		t.Error("expected error testing unavailable connection")
	}
}

func TestPostgresConnector_DefaultPort(t *testing.T) {
	conn := &PostgresConnector{}
	if conn.Dialect() != "postgres" {
		t.Errorf("expected dialect=postgres, got %q", conn.Dialect())
	}

	// sql.Open is lazy - it doesn't actually connect
	db, err := conn.Connect("localhost", 0, "test", "user", "pass")
	if err != nil {
		t.Fatalf("unexpected error initializing PostgreSQL driver: %v", err)
	}
	defer db.Close()

	// TestConnection will fail because there's no real database
	_, err = TestConnection(conn, "localhost", 5432, "test", "user", "pass")
	if err == nil {
		t.Error("expected error testing unavailable connection")
	}
}

func TestSQLServerConnector_DefaultPort(t *testing.T) {
	conn := &SQLServerConnector{}
	if conn.Dialect() != "sqlserver" {
		t.Errorf("expected dialect=sqlserver, got %q", conn.Dialect())
	}

	// sql.Open is lazy - it doesn't actually connect
	db, err := conn.Connect("localhost", 0, "test", "user", "pass")
	if err != nil {
		t.Fatalf("unexpected error initializing SQL Server driver: %v", err)
	}
	defer db.Close()

	// TestConnection will fail because there's no real database
	_, err = TestConnection(conn, "localhost", 1433, "test", "user", "pass")
	if err == nil {
		t.Error("expected error testing unavailable connection")
	}
}

func TestSQLiteConnector(t *testing.T) {
	conn := &SQLiteConnector{}
	if conn.Dialect() != "sqlite" {
		t.Errorf("expected dialect=sqlite, got %q", conn.Dialect())
	}

	// Use a temporary file for SQLite
	tmpFile := t.TempDir() + "/test.db"
	db, err := conn.Connect("", 0, tmpFile, "", "")
	if err != nil {
		t.Fatalf("unexpected error initializing SQLite driver: %v", err)
	}
	defer db.Close()

	// TestConnection should succeed for SQLite temp file
	_, err = TestConnection(conn, "", 0, tmpFile, "", "")
	if err != nil {
		t.Errorf("unexpected error testing SQLite connection: %v", err)
	}

	// Clean up
	_ = os.Remove(tmpFile)
}

func TestTestConnection(t *testing.T) {
	// Test with a connector that will fail (no real DB)
	conn := &MySQLConnector{}
	_, err := TestConnection(conn, "localhost", 3306, "test", "user", "pass")
	if err == nil {
		t.Error("expected error testing unavailable connection")
	}
}

func TestExecutor(t *testing.T) {
	e := NewExecutor()
	if e == nil {
		t.Fatal("NewExecutor returned nil")
	}
	if e.maxRows != 10000 {
		t.Errorf("expected maxRows=10000, got %d", e.maxRows)
	}
}

func TestExecutor_InjectLimit(t *testing.T) {
	e := NewExecutor()

	// InjectLimit adds LIMIT if not present
	query := "SELECT * FROM users"
	result := e.InjectLimit(query)
	expected := "SELECT * FROM users LIMIT 10000"
	if result != expected {
		t.Errorf("InjectLimit(%q) = %q, want %q", query, result, expected)
	}

	// Already has LIMIT - should not modify
	queryWithLimit := "SELECT * FROM users LIMIT 5"
	result2 := e.InjectLimit(queryWithLimit)
	if result2 != queryWithLimit {
		t.Errorf("InjectLimit(%q) = %q, want unchanged", queryWithLimit, result2)
	}
}

func TestHarvester_DialectSupport(t *testing.T) {
	h := NewHarvester()

	// Test unsupported dialect
	_, err := h.Harvest(nil, "oracle")
	if err == nil {
		t.Error("expected error for unsupported dialect")
	}
	if err.Error() != "unsupported dialect: oracle" {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestHarvester_ExtractKeywords(t *testing.T) {
	h := NewHarvester()

	tests := []struct {
		tableName  string
		columnName string
		comment    string
		expected   string
	}{
		{"Users", "ID", "", "users id"},
		{"Orders", "Total", "order total amount", "orders total order total amount"},
		{"Products", "Name", "Product display name", "products name product display name"},
		{"", "", "", " "},
		{"UPPER", "CASE", "MIXED Case", "upper case mixed case"},
	}

	for _, tt := range tests {
		result := h.ExtractKeywords(tt.tableName, tt.columnName, tt.comment)
		if result != tt.expected {
			t.Errorf("ExtractKeywords(%q,%q,%q): expected %q, got %q",
				tt.tableName, tt.columnName, tt.comment, tt.expected, result)
		}
	}
}

func TestSchemaInfo_Struct(t *testing.T) {
	s := SchemaInfo{
		TableName:    "users",
		ColumnName:   "email",
		DataType:     "varchar",
		Comment:      "user email",
		SampleValues: []string{"a@b.com", "c@d.com"},
	}

	if s.TableName != "users" {
		t.Error("TableName mismatch")
	}
	if len(s.SampleValues) != 2 {
		t.Errorf("expected 2 sample values, got %d", len(s.SampleValues))
	}
}
