package text2sql

import (
	"fmt"
	"strings"
)

// StatementType represents the type of SQL statement
type StatementType string

const (
	StmtSelect StatementType = "SELECT"
	StmtInsert StatementType = "INSERT"
	StmtUpdate StatementType = "UPDATE"
	StmtDelete StatementType = "DELETE"
	StmtDrop   StatementType = "DROP"
	StmtCreate StatementType = "CREATE"
	StmtAlter  StatementType = "ALTER"
	StmtWith   StatementType = "WITH"
	StmtUnion  StatementType = "UNION"
	StmtUnknown StatementType = "UNKNOWN"
)

// ParsedStatement represents a single SQL statement
type ParsedStatement struct {
	Type      StatementType
	Raw       string
	HasSubquery bool
}

// SimpleParser provides basic SQL parsing for validation
type SimpleParser struct{}

// NewSimpleParser creates a new parser
func NewSimpleParser() *SimpleParser {
	return &SimpleParser{}
}

// ParseStatements splits SQL into individual statements and identifies their types
func (p *SimpleParser) ParseStatements(sql string) ([]ParsedStatement, error) {
	// Normalize whitespace
	sql = strings.TrimSpace(sql)
	if sql == "" {
		return nil, fmt.Errorf("empty SQL")
	}

	// Split by semicolons to handle multiple statements
	parts := strings.Split(sql, ";")
	var statements []ParsedStatement

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		stmt := ParsedStatement{
			Raw:       part,
			Type:      p.identifyStatementType(part),
			HasSubquery: p.hasSubquery(part),
		}
		statements = append(statements, stmt)
	}

	if len(statements) == 0 {
		return nil, fmt.Errorf("no valid SQL statements found")
	}

	return statements, nil
}

// ValidateSelectOnly checks that all statements are SELECT or CTEs
func (p *SimpleParser) ValidateSelectOnly(statements []ParsedStatement) (bool, string) {
	for _, stmt := range statements {
		switch stmt.Type {
		case StmtSelect, StmtWith, StmtUnion:
			// Allowed
			continue
		case StmtUnknown:
			// Check if it might be a CTE or subquery
			upper := strings.ToUpper(stmt.Raw)
			if strings.HasPrefix(upper, "SELECT") || strings.HasPrefix(upper, "WITH") || strings.HasPrefix(upper, "(") {
				continue
			}
			return false, fmt.Sprintf("Unrecognized statement type: %s", stmt.Raw[:min(len(stmt.Raw), 50)])
		default:
			return false, fmt.Sprintf("Non-SELECT statement detected: %s", stmt.Type)
		}
	}
	return true, ""
}

// HasMultipleStatements checks if SQL contains more than one statement
func (p *SimpleParser) HasMultipleStatements(sql string) bool {
	statements, _ := p.ParseStatements(sql)
	return len(statements) > 1
}

// ExtractTables attempts to extract table names from a SELECT statement
func (p *SimpleParser) ExtractTables(sql string) []string {
	var tables []string
	upper := strings.ToUpper(sql)

	// Very basic extraction - look for FROM and JOIN clauses
	// This is intentionally simple and not exhaustive
	words := strings.Fields(upper)
	for i := 0; i < len(words)-1; i++ {
		if words[i] == "FROM" || words[i] == "JOIN" {
			tableName := strings.TrimFunc(words[i+1], func(r rune) bool {
				return r == '(' || r == ')' || r == ',' || r == ';'
			})
			if tableName != "" && !strings.Contains(tableName, "SELECT") {
				tables = append(tables, tableName)
			}
		}
	}

	return tables
}

func (p *SimpleParser) identifyStatementType(sql string) StatementType {
	upper := strings.ToUpper(strings.TrimSpace(sql))

	// Check for statement type by prefix
	if strings.HasPrefix(upper, "SELECT") {
		return StmtSelect
	}
	if strings.HasPrefix(upper, "WITH") {
		return StmtWith
	}
	if strings.HasPrefix(upper, "INSERT") {
		return StmtInsert
	}
	if strings.HasPrefix(upper, "UPDATE") {
		return StmtUpdate
	}
	if strings.HasPrefix(upper, "DELETE") {
		return StmtDelete
	}
	if strings.HasPrefix(upper, "DROP") {
		return StmtDrop
	}
	if strings.HasPrefix(upper, "CREATE") {
		return StmtCreate
	}
	if strings.HasPrefix(upper, "ALTER") {
		return StmtAlter
	}
	if strings.Contains(upper, "UNION") {
		return StmtUnion
	}

	return StmtUnknown
}

func (p *SimpleParser) hasSubquery(sql string) bool {
	// Simple check for nested SELECT
	upper := strings.ToUpper(sql)
	count := strings.Count(upper, "SELECT")
	return count > 1
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
