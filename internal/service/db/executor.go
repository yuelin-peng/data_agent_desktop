package db

import (
	"context"
	"database/sql"
	"fmt"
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
		timeout: 30 * time.Second,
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

// InjectLimit adds a LIMIT clause to a SELECT query if not present
func (e *Executor) InjectLimit(query string) string {
	// Simple heuristic - this would need proper SQL parsing in production
	// For now, just append LIMIT if it doesn't already have one
	// TODO: Implement proper SQL parsing for LIMIT injection
	return query
}
