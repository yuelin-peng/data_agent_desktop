package text2sql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/dataagent/desktop/internal/service/text2sql/internal/topology"
)

var (
	// ErrSamplingTimeout indicates a table sampling operation exceeded the configured timeout
	ErrSamplingTimeout = errors.New("sampling timeout exceeded")
	// ErrSamplingDenied indicates the database user lacks SELECT privileges for the table
	ErrSamplingDenied = errors.New("sampling access denied: insufficient privileges")
	// ErrTableEmpty indicates the table has no rows to sample
	ErrTableEmpty = errors.New("table has no rows")
	// ErrSamplingDisabled indicates sampling is disabled for this connection
	ErrSamplingDisabled = errors.New("sampling is disabled")
	// ErrSamplingView indicates the target is a view or stored procedure, not a base table
	ErrSamplingView = errors.New("sampling skipped: target is a view or procedure")
)

// Sampler handles data sampling from database tables for LLM prompt enrichment
type Sampler interface {
	// SampleTable retrieves representative rows from a table
	SampleTable(ctx context.Context, db *sql.DB, tableName string, columns []string, cfg *SamplingConfig) (*topology.TableSample, error)

	// SampleRowByValue fetches a single row where columnName = value.
	// Used to backfill missing enum values so the prompt covers all possibilities.
	SampleRowByValue(ctx context.Context, db *sql.DB, tableName string, columns []string, columnName string, value string) (*topology.SampleRow, error)

	// DetectEnumColumns identifies enumeration-like columns and collects their distinct values
	DetectEnumColumns(ctx context.Context, db *sql.DB, tableName string, columns []topology.ColumnNode, cfg *SamplingConfig) ([]topology.EnumValueSet, error)

	// CheckPrivilege verifies the connection has SELECT privileges on the target table
	CheckPrivilege(ctx context.Context, db *sql.DB, tableName string) error
}

// SamplingMetrics holds observability metrics for a single table sampling operation
type SamplingMetrics struct {
	TableName   string    `json:"table_name"`
	DurationMs  int64     `json:"duration_ms"`
	RowsSampled int       `json:"rows_sampled"`
	EnumColumns int       `json:"enum_columns"`
	Error       string    `json:"error,omitempty"`
	Timestamp   time.Time `json:"timestamp"`
}

// SamplingResult combines the sample data with metrics for a single table
type SamplingResult struct {
	Sample  *topology.TableSample
	Metrics SamplingMetrics
}

// TableSampler is the concrete implementation of the Sampler interface
type TableSampler struct {
	dialect string
	pii     *PIIFilter
	cache   map[string]*topology.TableSample // T029: in-memory cache for build session
}

// NewTableSampler creates a new table sampler for the given dialect and PII level
func NewTableSampler(dialect, piiLevel string) *TableSampler {
	return &TableSampler{
		dialect: dialect,
		pii:     NewPIIFilter(piiLevel),
		cache:   make(map[string]*topology.TableSample),
	}
}

// ClearCache resets the sampling cache for a new build session (T029)
func (s *TableSampler) ClearCache() {
	s.cache = make(map[string]*topology.TableSample)
}

// cacheKey generates a cache key for a table sample
func (s *TableSampler) cacheKey(tableName string, cfg *SamplingConfig) string {
	return fmt.Sprintf("%s:%d:%d:%s", tableName, cfg.MaxRowsPerTable, cfg.MaxEnumValues, cfg.PIIFilterLevel)
}

// CheckPrivilege verifies SELECT access by attempting a minimal query (T007)
func (s *TableSampler) CheckPrivilege(ctx context.Context, db *sql.DB, tableName string) error {
	queries := topology.SamplingQueriesForDialect(s.dialect)
	query := queries.BuildPrivilegeCheck(tableName)

	var dummy int
	err := db.QueryRowContext(ctx, query).Scan(&dummy)
	if err != nil {
		// sql.ErrNoRows means the table exists but is empty — we still have privileges
		if err == sql.ErrNoRows {
			return nil
		}
		return ErrSamplingDenied
	}
	return nil
}

// SampleTable retrieves representative rows with PII filtering applied (T015 foundation)
func (s *TableSampler) SampleTable(ctx context.Context, db *sql.DB, tableName string, columns []string, cfg *SamplingConfig) (*topology.TableSample, error) {
	if !cfg.Enabled {
		return nil, ErrSamplingDisabled
	}

	// T029: Check cache first
	key := s.cacheKey(tableName, cfg)
	if cached, ok := s.cache[key]; ok {
		return cached, nil
	}

	// Check for empty table first (T007a)
	rowCount, err := s.countRows(ctx, db, tableName)
	if err != nil {
		return nil, err
	}
	if rowCount == 0 {
		return nil, ErrTableEmpty
	}

	queries := topology.SamplingQueriesForDialect(s.dialect)
	query := queries.BuildRowSample(tableName, cfg.MaxRowsPerTable)

	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Get actual column names from the query result.
	// This is more reliable than using the topology columns, which can drift
	// from the real table schema (e.g. columns added/dropped after topology build).
	colTypes, err := rows.ColumnTypes()
	if err != nil {
		return nil, err
	}
	var cols []string
	for _, ct := range colTypes {
		cols = append(cols, ct.Name())
	}

	var sampleRows []topology.SampleRow
	for rows.Next() {
		scanArgs := make([]interface{}, len(cols))
		scanPtrs := make([]interface{}, len(cols))
		for i := range scanArgs {
			scanPtrs[i] = &scanArgs[i]
		}
		if err := rows.Scan(scanPtrs...); err != nil {
			log.Printf("[Sampler] Scan error for %s, skipping row: %v\n", tableName, err)
			continue // skip problematic rows
		}

		values := make(map[string]string)
		for i, col := range cols {
			values[col] = formatSampleValue(scanArgs[i])
		}

		// Apply PII filtering
		if s.pii != nil {
			values = s.pii.FilterRow(values, cols)
		}

		sampleRows = append(sampleRows, topology.SampleRow{Values: values})
	}

	sample := &topology.TableSample{
		TableName: tableName,
		SampledAt: time.Now(),
		RowCount:  len(sampleRows),
		Rows:      sampleRows,
	}

	// T029: Store in cache
	s.cache[key] = sample

	return sample, rows.Err()
}

// SampleRowByValue fetches one row where columnName equals the given value.
// Uses LIMIT 1 to minimize data transfer. Returns nil if no matching row exists.
func (s *TableSampler) SampleRowByValue(ctx context.Context, db *sql.DB, tableName string, columns []string, columnName string, value string) (*topology.SampleRow, error) {
	if db == nil {
		return nil, fmt.Errorf("database connection is nil")
	}

	queries := topology.SamplingQueriesForDialect(s.dialect)
	query := queries.BuildRowByValue(tableName, columnName, value)

	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	if !rows.Next() {
		return nil, nil // no matching row
	}

	// Discover actual columns from the query result (same reliability fix as SampleTable)
	colTypes, err := rows.ColumnTypes()
	if err != nil {
		return nil, err
	}
	var cols []string
	for _, ct := range colTypes {
		cols = append(cols, ct.Name())
	}

	scanArgs := make([]interface{}, len(cols))
	scanPtrs := make([]interface{}, len(cols))
	for i := range scanArgs {
		scanPtrs[i] = &scanArgs[i]
	}
	if err := rows.Scan(scanPtrs...); err != nil {
		return nil, err
	}

	values := make(map[string]string)
	for i, col := range cols {
		values[col] = formatSampleValue(scanArgs[i])
	}

	if s.pii != nil {
		values = s.pii.FilterRow(values, cols)
	}

	return &topology.SampleRow{Values: values}, nil
}

// isEnumCandidate checks if a column is likely an enum based on name, data type, or comment
func isEnumCandidate(col topology.ColumnNode) bool {
	lowerName := strings.ToLower(col.Name)
	lowerType := strings.ToLower(col.DataType)
	lowerComment := strings.ToLower(col.Comment)

	// 1. Native ENUM type (MySQL, PostgreSQL)
	if strings.Contains(lowerType, "enum") {
		return true
	}

	// 2. Small integer types — often used as numeric enum codes (0, 1, 2)
	if strings.Contains(lowerType, "tinyint") || strings.Contains(lowerType, "smallint") || strings.Contains(lowerType, "int1") || strings.Contains(lowerType, "int2") {
		return true
	}

	// 3. Short string types — often used for status codes (PENDING, SUCCESS)
	// Check for char/varchar with small length (e.g., varchar(10), char(1))
	if strings.Contains(lowerType, "char") || strings.Contains(lowerType, "varchar") {
		// Extract length if present: e.g., varchar(20) → 20
		var length int
		fmt.Sscanf(lowerType, "varchar(%d)", &length)
		if length == 0 {
			fmt.Sscanf(lowerType, "char(%d)", &length)
		}
		if length > 0 && length <= 50 {
			return true
		}
		// Also match bare "char" without length (SQLite, etc.)
		if length == 0 && (lowerType == "char" || lowerType == "nvarchar") {
			return true
		}
	}

	// 4. Naming patterns
	patterns := []string{"status", "type", "state", "role", "category", "level", "priority", "stage", "mode", "flag"}
	for _, p := range patterns {
		if strings.Contains(lowerName, p) {
			return true
		}
	}

	// 5. Column comment contains value mappings (e.g., "0: Pending, 1: Active")
	if strings.Contains(lowerComment, ":") && (strings.Contains(lowerComment, "pending") || strings.Contains(lowerComment, "active") || strings.Contains(lowerComment, "status") || strings.Contains(lowerComment, "0") || strings.Contains(lowerComment, "1")) {
		return true
	}

	return false
}

// DetectEnumColumns identifies columns with low cardinality and collects distinct values (T009/T010 foundation)
func (s *TableSampler) DetectEnumColumns(ctx context.Context, db *sql.DB, tableName string, columns []topology.ColumnNode, cfg *SamplingConfig) ([]topology.EnumValueSet, error) {
	if !cfg.Enabled {
		return nil, ErrSamplingDisabled
	}

	// T029: Check if we already have a cached sample with enum data
	key := s.cacheKey(tableName, cfg)
	if cached, ok := s.cache[key]; ok && len(cached.EnumColumns) > 0 {
		return cached.EnumColumns, nil
	}

	queries := topology.SamplingQueriesForDialect(s.dialect)
	var enumSets []topology.EnumValueSet

	for _, col := range columns {
		// Only check columns that are enum candidates
		if !isEnumCandidate(col) {
			continue
		}

		// Skip PII columns in strict mode
		if s.pii != nil && !s.pii.ShouldSampleColumn(col.Name) {
			continue
		}

		// Check if column is enum-like by counting distinct values
		countQuery := queries.BuildEnumCount(tableName, col.Name)
		var distinctCount int
		err := db.QueryRowContext(ctx, countQuery).Scan(&distinctCount)
		if err != nil {
			continue // skip columns we can't analyze
		}

		if distinctCount > 0 && distinctCount <= cfg.MaxEnumValues {
			// Collect distinct values
			valuesQuery := queries.BuildEnumValues(tableName, col.Name, cfg.MaxEnumValues)
			rows, err := db.QueryContext(ctx, valuesQuery)
			if err != nil {
				continue
			}

			var values []string
			for rows.Next() {
				var val sql.NullString
				if err := rows.Scan(&val); err != nil {
					continue
				}
				if val.Valid {
					values = append(values, val.String)
				}
			}
			rows.Close()

			enumSets = append(enumSets, topology.EnumValueSet{
				ColumnName: col.Name,
				Values:     values,
				Count:      distinctCount,
			})
		}
	}

	return enumSets, nil
}

// formatSampleValue converts a scanned database value to a clean string representation.
// Handles []byte (UUIDs, binary), nil (NULL), and long text gracefully.
func formatSampleValue(v interface{}) string {
	if v == nil {
		return "NULL"
	}

	switch val := v.(type) {
	case []byte:
		// Database drivers often return strings/UUIDs as []byte
		s := string(val)
		// If it's printable ASCII (likely text/UUID), use as string
		if isPrintableASCII(s) {
			return truncateString(s, 100)
		}
		// Binary data: show hex prefix + length
		return fmt.Sprintf("<binary:%d bytes>", len(val))
	case string:
		return truncateString(val, 100)
	case time.Time:
		return val.Format("2006-01-02 15:04:05")
	case float64:
		// Avoid scientific notation for simple numbers
		if val == float64(int64(val)) {
			return fmt.Sprintf("%.0f", val)
		}
		return fmt.Sprintf("%g", val)
	default:
		return fmt.Sprintf("%v", v)
	}
}

// isPrintableASCII reports whether s contains only printable ASCII characters.
func isPrintableASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 32 || s[i] > 126 {
			return false
		}
	}
	return len(s) > 0
}

// truncateString truncates s to maxLen and appends "..." if truncated.
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return s[:maxLen-3] + "..."
}

// countRows returns the number of rows in a table (helper for T007a)
func (s *TableSampler) countRows(ctx context.Context, db *sql.DB, tableName string) (int, error) {
	queries := topology.SamplingQueriesForDialect(s.dialect)
	query := queries.BuildCountRows(tableName)

	var count int
	err := db.QueryRowContext(ctx, query).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}
