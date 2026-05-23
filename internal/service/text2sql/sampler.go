package text2sql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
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

	// DetectEnumColumns identifies enumeration-like columns and collects their distinct values
	DetectEnumColumns(ctx context.Context, db *sql.DB, tableName string, columnNames []string, cfg *SamplingConfig) ([]topology.EnumValueSet, error)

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

	// Get column names from result if not provided
	cols := columns
	if len(cols) == 0 {
		colTypes, err := rows.ColumnTypes()
		if err != nil {
			return nil, err
		}
		for _, ct := range colTypes {
			cols = append(cols, ct.Name())
		}
	}

	var sampleRows []topology.SampleRow
	for rows.Next() {
		scanArgs := make([]interface{}, len(cols))
		scanPtrs := make([]interface{}, len(cols))
		for i := range scanArgs {
			scanPtrs[i] = &scanArgs[i]
		}
		if err := rows.Scan(scanPtrs...); err != nil {
			continue // skip problematic rows
		}

		values := make(map[string]string)
		for i, col := range cols {
			values[col] = fmt.Sprintf("%v", scanArgs[i])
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

// DetectEnumColumns identifies columns with low cardinality and collects distinct values (T009/T010 foundation)
func (s *TableSampler) DetectEnumColumns(ctx context.Context, db *sql.DB, tableName string, columnNames []string, cfg *SamplingConfig) ([]topology.EnumValueSet, error) {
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

	for _, colName := range columnNames {
		// Skip PII columns in strict mode
		if s.pii != nil && !s.pii.ShouldSampleColumn(colName) {
			continue
		}

		// Check if column is enum-like by counting distinct values
		countQuery := queries.BuildEnumCount(tableName, colName)
		var distinctCount int
		err := db.QueryRowContext(ctx, countQuery).Scan(&distinctCount)
		if err != nil {
			continue // skip columns we can't analyze
		}

		if distinctCount > 0 && distinctCount <= cfg.MaxEnumValues {
			// Collect distinct values
			valuesQuery := queries.BuildEnumValues(tableName, colName, cfg.MaxEnumValues)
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
				ColumnName: colName,
				Values:     values,
				Count:      distinctCount,
			})
		}
	}

	return enumSets, nil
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
