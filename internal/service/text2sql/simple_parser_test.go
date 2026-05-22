package text2sql

import (
	"testing"
)

func TestSimpleParser_ParseStatements(t *testing.T) {
	parser := NewSimpleParser()

	tests := []struct {
		name       string
		sql        string
		stmtCount  int
		firstType  StatementType
		expectErr  bool
	}{
		{"Simple SELECT", "SELECT * FROM users", 1, StmtSelect, false},
		{"CTE", "WITH temp AS (SELECT * FROM users) SELECT * FROM temp", 1, StmtWith, false},
		{"Multiple statements", "SELECT 1; DROP TABLE users", 2, StmtSelect, false},
		{"Empty", "", 0, StmtUnknown, true},
		{"INSERT", "INSERT INTO users VALUES (1)", 1, StmtInsert, false},
		{"Union", "SELECT * FROM a UNION SELECT * FROM b", 1, StmtSelect, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stmts, err := parser.ParseStatements(tt.sql)
			if tt.expectErr {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}
			if len(stmts) != tt.stmtCount {
				t.Errorf("Expected %d statements, got %d", tt.stmtCount, len(stmts))
			}
			if len(stmts) > 0 && stmts[0].Type != tt.firstType {
				t.Errorf("Expected first statement type %s, got %s", tt.firstType, stmts[0].Type)
			}
		})
	}
}

func TestSimpleParser_ValidateSelectOnly(t *testing.T) {
	parser := NewSimpleParser()

	tests := []struct {
		name     string
		sql      string
		expected bool
	}{
		{"Valid SELECT", "SELECT * FROM users", true},
		{"Valid CTE", "WITH temp AS (SELECT * FROM users) SELECT * FROM temp", true},
		{"Valid UNION", "SELECT * FROM a UNION SELECT * FROM b", true},
		{"Invalid INSERT", "INSERT INTO users VALUES (1)", false},
		{"Invalid multi-statement", "SELECT 1; DROP TABLE users", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stmts, _ := parser.ParseStatements(tt.sql)
			ok, msg := parser.ValidateSelectOnly(stmts)
			if ok != tt.expected {
				t.Errorf("Expected %v, got %v (msg: %s)", tt.expected, ok, msg)
			}
		})
	}
}

func TestSimpleParser_MultiStatementDetection(t *testing.T) {
	parser := NewSimpleParser()

	tests := []struct {
		sql      string
		expected bool
	}{
		{"SELECT * FROM users", false},
		{"SELECT 1; DROP TABLE users", true},
		{"SELECT * FROM users; SELECT * FROM orders", true},
		{"SELECT * FROM users WHERE id = 1", false},
	}

	for _, tt := range tests {
		stmts, _ := parser.ParseStatements(tt.sql)
		hasMulti := len(stmts) > 1
		if hasMulti != tt.expected {
			t.Errorf("Multi-statement detection for %q: expected %v, got %v", tt.sql, tt.expected, hasMulti)
		}
	}
}

func TestSimpleParser_ExtractTables(t *testing.T) {
	parser := NewSimpleParser()

	tables := parser.ExtractTables("SELECT * FROM users JOIN orders ON users.id = orders.user_id")
	if len(tables) < 2 {
		t.Errorf("Expected at least 2 tables, got %d: %v", len(tables), tables)
	}
}
