package db

import (
	"testing"
)

func TestConnectorFactory(t *testing.T) {
	tests := []struct {
		name      string
		dbType    string
		wantErr   bool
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

	// With real driver, Connect returns *sql.DB but Ping will fail
	// if no database is running. Test that it creates a valid DB handle.
	db, err := conn.Connect("localhost", 0, "test", "user", "pass")
	if err != nil {
		t.Fatalf("unexpected error creating MySQL connection: %v", err)
	}
	if db == nil {
		t.Fatal("expected non-nil db")
	}
	db.Close()

	// Test explicit port
	db2, err := conn.Connect("localhost", 3306, "test", "user", "pass")
	if err != nil {
		t.Fatalf("unexpected error creating MySQL connection: %v", err)
	}
	if db2 == nil {
		t.Fatal("expected non-nil db")
	}
	db2.Close()
}

func TestPostgresConnector_DefaultPort(t *testing.T) {
	conn := &PostgresConnector{}
	if conn.Dialect() != "postgres" {
		t.Errorf("expected dialect=postgres, got %q", conn.Dialect())
	}

	db, err := conn.Connect("localhost", 0, "test", "user", "pass")
	if err != nil {
		t.Fatalf("unexpected error creating PostgreSQL connection: %v", err)
	}
	if db == nil {
		t.Fatal("expected non-nil db")
	}
	db.Close()
}

func TestSQLServerConnector_DefaultPort(t *testing.T) {
	conn := &SQLServerConnector{}
	if conn.Dialect() != "sqlserver" {
		t.Errorf("expected dialect=sqlserver, got %q", conn.Dialect())
	}

	db, err := conn.Connect("localhost", 0, "test", "user", "pass")
	if err != nil {
		t.Fatalf("unexpected error creating SQL Server connection: %v", err)
	}
	if db == nil {
		t.Fatal("expected non-nil db")
	}
	db.Close()
}

func TestSQLiteConnector(t *testing.T) {
	conn := &SQLiteConnector{}
	if conn.Dialect() != "sqlite" {
		t.Errorf("expected dialect=sqlite, got %q", conn.Dialect())
	}

	// Test in-memory connection
	db, err := conn.Connect(":memory:", 0, "", "", "")
	if err != nil {
		t.Fatalf("expected in-memory SQLite to succeed: %v", err)
	}
	if db == nil {
		t.Fatal("expected non-nil db")
	}
	db.Close()

	// Test with empty path defaults to :memory:
	db2, err := conn.Connect("", 0, "", "", "")
	if err != nil {
		t.Fatalf("expected empty path to default to memory: %v", err)
	}
	if db2 == nil {
		t.Fatal("expected non-nil db")
	}
	db2.Close()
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
	
	// InjectLimit is currently a pass-through (TODO in source)
	query := "SELECT * FROM users"
	result := e.InjectLimit(query)
	if result != query {
		t.Errorf("InjectLimit should return query unchanged, got %q", result)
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

// MockDriver Tests (T079, T080)

func TestMockDriver_GetSchema(t *testing.T) {
	m := NewMockDriver()
	schema := m.GetSchema()
	if len(schema) == 0 {
		t.Error("expected non-empty schema")
	}
	if schema[0].TableName != "orders" {
		t.Errorf("expected first table='orders', got %q", schema[0].TableName)
	}
}

func TestMockDriver_GetData_NormalCase(t *testing.T) {
	m := NewMockDriver()
	data, err := m.GetData("orders")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(data) == 0 {
		t.Error("expected non-empty data")
	}
	if data[0]["region"] != "North" {
		t.Errorf("expected first region='North', got %v", data[0]["region"])
	}
}

func TestMockDriver_GetData_TableNotFound(t *testing.T) {
	m := NewMockDriver()
	_, err := m.GetData("nonexistent")
	if err == nil {
		t.Error("expected error for nonexistent table")
	}
	if err != nil && err.Error() != "table not found: nonexistent" {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestMockDriver_GenerateLargeDataset(t *testing.T) {
	m := NewMockDriver()
	err := m.GenerateLargeDataset(10000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	data, err := m.GetData("orders")
	if err != nil {
		t.Fatalf("unexpected error getting data: %v", err)
	}
	if len(data) != 10000 {
		t.Errorf("expected 10000 rows, got %d", len(data))
	}
}

func TestMockDriver_GenerateLargeDataset_ZeroRows(t *testing.T) {
	m := NewMockDriver()
	err := m.GenerateLargeDataset(0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	data, err := m.GetData("orders")
	if err != nil {
		t.Fatalf("unexpected error getting data: %v", err)
	}
	if len(data) != 0 {
		t.Errorf("expected 0 rows, got %d", len(data))
	}
}

func TestMockDriver_GenerateLargeDataset_NegativeRows(t *testing.T) {
	m := NewMockDriver()
	err := m.GenerateLargeDataset(-1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Should handle negative gracefully (no panic)
}
