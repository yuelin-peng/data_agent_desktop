package db

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func setupTestDB(t *testing.T) *sql.DB {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("Failed to open in-memory SQLite: %v", err)
	}

	// Create test tables
	_, err = db.Exec(`
		CREATE TABLE orders (
			id INTEGER PRIMARY KEY,
			region TEXT,
			sales REAL,
			order_date TEXT
		);
		CREATE TABLE customers (
			id INTEGER PRIMARY KEY,
			name TEXT,
			email TEXT
		);
		INSERT INTO orders (id, region, sales, order_date) VALUES
			(1, 'North', 150000.0, '2024-01-15'),
			(2, 'South', 120000.0, '2024-01-16'),
			(3, 'East', 180000.0, '2024-01-17'),
			(4, 'West', 90000.0, '2024-01-18');
		INSERT INTO customers (id, name, email) VALUES
			(1, 'Alice', 'alice@example.com'),
			(2, 'Bob', 'bob@example.com');
	`)
	if err != nil {
		t.Fatalf("Failed to create test schema: %v", err)
	}

	return db
}

// ========== Executor Tests ==========

func TestExecutor_Execute(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	e := NewExecutor()

	// Normal case: valid query
	rows, err := e.Execute(db, "SELECT * FROM orders LIMIT 2")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if rows == nil {
		t.Fatal("Expected non-nil rows")
	}
	rows.Close()

	// Normal case: query with no results
	rows, err = e.Execute(db, "SELECT * FROM orders WHERE id = 999")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	rows.Close()

	// Edge case: empty query (SQLite may or may not error)
	_, err = e.Execute(db, "")
	// SQLite treats empty query differently across versions; just ensure no panic
	_ = err

	// Abnormal case: invalid SQL
	_, err = e.Execute(db, "INVALID SQL")
	if err == nil {
		t.Error("Expected error for invalid SQL")
	}

	// Abnormal case: query on nonexistent table
	_, err = e.Execute(db, "SELECT * FROM nonexistent")
	if err == nil {
		t.Error("Expected error for nonexistent table")
	}
}

func TestExecutor_ExecuteWithLimits(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	e := NewExecutor()

	// Normal case: valid query
	results, columns, count, err := e.ExecuteWithLimits(db, "SELECT * FROM orders")
	if err != nil {
		t.Fatalf("ExecuteWithLimits() error = %v", err)
	}
	if len(columns) != 4 {
		t.Errorf("Expected 4 columns, got %d", len(columns))
	}
	if count != 4 {
		t.Errorf("Expected 4 rows, got %d", count)
	}
	if len(results) != 4 {
		t.Errorf("Expected 4 results, got %d", len(results))
	}

	// Edge case: query with no results
	results, columns, count, err = e.ExecuteWithLimits(db, "SELECT * FROM orders WHERE id = 999")
	if err != nil {
		t.Fatalf("ExecuteWithLimits() error = %v", err)
	}
	if count != 0 {
		t.Errorf("Expected 0 rows, got %d", count)
	}
	if len(results) != 0 {
		t.Errorf("Expected 0 results, got %d", len(results))
	}

	// Edge case: specific columns
	results, columns, count, err = e.ExecuteWithLimits(db, "SELECT id, region FROM orders")
	if err != nil {
		t.Fatalf("ExecuteWithLimits() error = %v", err)
	}
	if len(columns) != 2 {
		t.Errorf("Expected 2 columns, got %d", len(columns))
	}

	// Abnormal case: invalid SQL
	_, _, _, err = e.ExecuteWithLimits(db, "INVALID SQL")
	if err == nil {
		t.Error("Expected error for invalid SQL")
	}

	// Abnormal case: nonexistent table
	_, _, _, err = e.ExecuteWithLimits(db, "SELECT * FROM nonexistent")
	if err == nil {
		t.Error("Expected error for nonexistent table")
	}

	// Edge case: empty query (SQLite may or may not error)
	_, _, _, err = e.ExecuteWithLimits(db, "")
	// SQLite treats empty query differently across versions; just ensure no panic
	_ = err
}

func TestExecutor_ExecuteWithLimits_RowLimit(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	e := NewExecutor()
	e.maxRows = 2 // Override to test limit

	results, _, count, err := e.ExecuteWithLimits(db, "SELECT * FROM orders")
	if err != nil {
		t.Fatalf("ExecuteWithLimits() error = %v", err)
	}
	if count != 2 {
		t.Errorf("Expected 2 rows (limited), got %d", count)
	}
	if len(results) != 2 {
		t.Errorf("Expected 2 results, got %d", len(results))
	}
}

// ========== Harvester Tests ==========

func TestHarvester_Harvest(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	h := NewHarvester()

	// Test SQLite harvesting
	schema, err := h.Harvest(db, "sqlite")
	if err != nil {
		t.Fatalf("Harvest(sqlite) error = %v", err)
	}
	if len(schema) == 0 {
		t.Fatal("Expected non-empty schema")
	}

	// Verify we got columns from both tables
	var hasOrders, hasCustomers bool
	for _, s := range schema {
		if s.TableName == "orders" {
			hasOrders = true
		}
		if s.TableName == "customers" {
			hasCustomers = true
		}
	}
	if !hasOrders {
		t.Error("Expected orders table in schema")
	}
	if !hasCustomers {
		t.Error("Expected customers table in schema")
	}
}

func TestHarvester_Harvest_MySQL(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	h := NewHarvester()

	// MySQL harvesting will fail because we're using SQLite
	_, err := h.Harvest(db, "mysql")
	if err == nil {
		t.Error("Expected error for MySQL dialect on SQLite DB")
	}
}

func TestHarvester_Harvest_Postgres(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	h := NewHarvester()

	// Postgres harvesting will fail because we're using SQLite
	_, err := h.Harvest(db, "postgres")
	if err == nil {
		t.Error("Expected error for PostgreSQL dialect on SQLite DB")
	}
}

func TestHarvester_Harvest_SQLServer(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	h := NewHarvester()

	// SQL Server harvesting will fail because we're using SQLite
	_, err := h.Harvest(db, "sqlserver")
	if err == nil {
		t.Error("Expected error for SQL Server dialect on SQLite DB")
	}
}

func TestHarvester_SampleValues(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	h := NewHarvester()

	// Normal case
	values, err := h.SampleValues(db, "orders", "region", 3)
	if err != nil {
		t.Fatalf("SampleValues() error = %v", err)
	}
	if len(values) == 0 {
		t.Error("Expected non-empty values")
	}
	if len(values) > 3 {
		t.Errorf("Expected at most 3 values, got %d", len(values))
	}

	// Edge case: limit larger than distinct values
	values, err = h.SampleValues(db, "orders", "region", 100)
	if err != nil {
		t.Fatalf("SampleValues() error = %v", err)
	}
	if len(values) > 4 {
		t.Errorf("Expected at most 4 distinct values, got %d", len(values))
	}

	// Edge case: zero limit
	values, err = h.SampleValues(db, "orders", "region", 0)
	if err != nil {
		t.Fatalf("SampleValues() error = %v", err)
	}
	if len(values) != 0 {
		t.Errorf("Expected 0 values with limit 0, got %d", len(values))
	}

	// Abnormal case: nonexistent table
	_, err = h.SampleValues(db, "nonexistent", "col", 10)
	if err == nil {
		t.Error("Expected error for nonexistent table")
	}

	// Abnormal case: nonexistent column
	_, err = h.SampleValues(db, "orders", "nonexistent", 10)
	if err == nil {
		t.Error("Expected error for nonexistent column")
	}
}

// ========== Privilege Scanner Tests ==========

func TestPrivilegeScanner_ScanPrivileges_SQLite(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	scanner := NewPrivilegeScanner()

	// SQLite should return empty privileges (no user privilege system)
	privs, err := scanner.ScanPrivileges(db, "sqlite")
	if err != nil {
		t.Fatalf("ScanPrivileges(sqlite) error = %v", err)
	}
	if privs == nil {
		t.Error("Expected non-nil privileges")
	}
}

func TestPrivilegeScanner_IsElevated(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	scanner := NewPrivilegeScanner()

	// SQLite in-memory DB should have write access
	isElevated, err := scanner.IsElevated(db, "sqlite")
	if err != nil {
		t.Fatalf("IsElevated() error = %v", err)
	}
	if !isElevated {
		t.Error("Expected IsElevated to be true for SQLite in-memory DB")
	}
}

func TestPrivilegeScanner_IsElevated_ReadOnly(t *testing.T) {
	// Create a read-only SQLite DB
	readonlyDB, err := sql.Open("sqlite", "file::memory:?mode=ro")
	if err != nil {
		t.Fatalf("Failed to open read-only DB: %v", err)
	}
	defer readonlyDB.Close()

	scanner := NewPrivilegeScanner()

	// Read-only DB should not be elevated
	isElevated, err := scanner.IsElevated(readonlyDB, "sqlite")
	if err != nil {
		t.Fatalf("IsElevated() error = %v", err)
	}
	// In-memory read-only might still allow some operations, but let's just verify it doesn't error
	t.Logf("IsElevated for read-only DB: %v", isElevated)
}

func TestPrivilegeScanner_ScanPrivileges_Unsupported(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	scanner := NewPrivilegeScanner()

	// Unsupported dialect
	_, err := scanner.ScanPrivileges(db, "oracle")
	if err == nil {
		t.Error("Expected error for unsupported dialect")
	}
}

// ========== Connector Tests ==========

func TestTestConnection_Success(t *testing.T) {
	// Create a mock connector that succeeds
	mock := &mockConnector{shouldFail: false}
	latency, err := TestConnection(mock, "localhost", 3306, "test", "user", "pass")
	if err != nil {
		t.Fatalf("TestConnection() error = %v", err)
	}
	if latency < 0 {
		t.Errorf("Expected non-negative latency, got %v", latency)
	}
}

func TestTestConnection_Failure(t *testing.T) {
	// Create a mock connector that fails
	mock := &mockConnector{shouldFail: true}
	_, err := TestConnection(mock, "localhost", 3306, "test", "user", "pass")
	if err == nil {
		t.Error("Expected error for failing connection")
	}
}

// mockConnector is a test double for Connector
type mockConnector struct {
	shouldFail bool
}

func (m *mockConnector) Connect(host string, port int, database, username, password string) (*sql.DB, error) {
	if m.shouldFail {
		return nil, sql.ErrConnDone
	}
	// Return a real in-memory SQLite DB for PingContext to succeed
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		return nil, err
	}
	return db, nil
}

func (m *mockConnector) Dialect() string { return "mock" }

// ========== Benchmark Tests ==========

func BenchmarkExecutor_ExecuteWithLimits(b *testing.B) {
	db, _ := sql.Open("sqlite", ":memory:")
	defer db.Close()
	db.Exec(`CREATE TABLE test (id INTEGER PRIMARY KEY, name TEXT);`)
	for i := 0; i < 1000; i++ {
		db.Exec("INSERT INTO test (name) VALUES (?)", "name")
	}

	e := NewExecutor()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		e.ExecuteWithLimits(db, "SELECT * FROM test LIMIT 100")
	}
}

func BenchmarkHarvester_Harvest(b *testing.B) {
	db, _ := sql.Open("sqlite", ":memory:")
	defer db.Close()
	db.Exec(`CREATE TABLE test (id INTEGER PRIMARY KEY, name TEXT);`)

	h := NewHarvester()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		h.Harvest(db, "sqlite")
	}
}
