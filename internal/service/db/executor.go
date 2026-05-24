package db

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// Executor handles query execution with safety limits
type Executor struct {
	maxRows int
	timeout time.Duration
}

// NewExecutor creates a new query executor
func NewExecutor() *Executor {
	return &Executor{
		maxRows: 10000,
		timeout: 120 * time.Second,
	}
}

// Execute runs a SQL query with safety limits
func (e *Executor) Execute(db *sql.DB, sql string, args ...interface{}) (*sql.Rows, error) {
	ctx, cancel := context.WithTimeout(context.Background(), e.timeout)
	defer cancel()

	rows, err := db.QueryContext(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("query execution failed: %w", err)
	}

	return rows, nil
}

// ExecuteWithLimits runs a query and returns results with row limit enforcement
func (e *Executor) ExecuteWithLimits(db *sql.DB, query string, args ...interface{}) ([][]interface{}, []string, int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), e.timeout)
	defer cancel()

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, nil, 0, fmt.Errorf("query execution failed: %w", err)
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, nil, 0, fmt.Errorf("failed to get columns: %w", err)
	}

	var results [][]interface{}
	count := 0

	for rows.Next() {
		if count >= e.maxRows {
			break
		}

		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			return nil, nil, 0, fmt.Errorf("failed to scan row: %w", err)
		}

		results = append(results, values)
		count++
	}

	if err := rows.Err(); err != nil {
		return nil, nil, 0, fmt.Errorf("row iteration error: %w", err)
	}

	return results, columns, count, nil
}

// InjectLimit adds a LIMIT clause to a SELECT query if not present.
// Uses case-insensitive string matching to detect existing LIMIT clauses.
func (e *Executor) InjectLimit(query string) string {
	upper := strings.ToUpper(query)
	// Already has a LIMIT clause
	if strings.Contains(upper, " LIMIT ") {
		return query
	}
	// Check for LIMIT at end of query (without trailing space)
	if strings.HasSuffix(strings.TrimSpace(upper), "LIMIT") {
		return query
	}
	// Check for OFFSET without LIMIT (invalid SQL but defensive)
	if strings.Contains(upper, " OFFSET ") && !strings.Contains(upper, " LIMIT ") {
		// Insert LIMIT before OFFSET
		offIdx := strings.Index(upper, " OFFSET ")
		return query[:offIdx] + fmt.Sprintf(" LIMIT %d", e.maxRows) + query[offIdx:]
	}
	return query + fmt.Sprintf(" LIMIT %d", e.maxRows)
}
