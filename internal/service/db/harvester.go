package db

import (
	"database/sql"
	"fmt"
	"strings"
)

// Harvester extracts database metadata
type Harvester struct{}

// NewHarvester creates a new schema harvester
func NewHarvester() *Harvester {
	return &Harvester{}
}

// Harvest extracts schema metadata from a database
func (h *Harvester) Harvest(db *sql.DB, dialect string) ([]SchemaInfo, error) {
	switch dialect {
	case "mysql":
		return h.harvestMySQL(db)
	case "postgres":
		return h.harvestPostgres(db)
	case "sqlserver":
		return h.harvestSQLServer(db)
	case "sqlite":
		return h.harvestSQLite(db)
	default:
		return nil, fmt.Errorf("unsupported dialect: %s", dialect)
	}
}

// SchemaInfo represents database schema information
type SchemaInfo struct {
	TableName    string
	ColumnName   string
	DataType     string
	Comment      string
	SampleValues []string
}

func (h *Harvester) harvestMySQL(db *sql.DB) ([]SchemaInfo, error) {
	query := `
		SELECT c.TABLE_NAME, c.COLUMN_NAME, c.DATA_TYPE, COALESCE(c.COLUMN_COMMENT, '')
		FROM INFORMATION_SCHEMA.COLUMNS c
		WHERE c.TABLE_SCHEMA = DATABASE()
		ORDER BY c.TABLE_NAME, c.ORDINAL_POSITION
	`
	return h.querySchema(db, query)
}

func (h *Harvester) harvestPostgres(db *sql.DB) ([]SchemaInfo, error) {
	query := `
		SELECT c.table_name, c.column_name, c.data_type, COALESCE(d.description, '')
		FROM information_schema.columns c
		LEFT JOIN pg_catalog.pg_description d ON d.objoid = (
			SELECT oid FROM pg_catalog.pg_class WHERE relname = c.table_name
		) AND d.objsubid = c.ordinal_position
		WHERE c.table_schema = 'public'
		ORDER BY c.table_name, c.ordinal_position
	`
	return h.querySchema(db, query)
}

func (h *Harvester) harvestSQLServer(db *sql.DB) ([]SchemaInfo, error) {
	query := `
		SELECT t.name, c.name, ty.name, COALESCE(ep.value, '')
		FROM sys.tables t
		JOIN sys.columns c ON c.object_id = t.object_id
		JOIN sys.types ty ON ty.user_type_id = c.user_type_id
		LEFT JOIN sys.extended_properties ep ON ep.major_id = t.object_id AND ep.minor_id = c.column_id
		ORDER BY t.name, c.column_id
	`
	return h.querySchema(db, query)
}

func (h *Harvester) harvestSQLite(db *sql.DB) ([]SchemaInfo, error) {
	// SQLite doesn't have INFORMATION_SCHEMA, use PRAGMA
	rows, err := db.Query("SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Buffer table names first to avoid nested queries on same connection
	var tableNames []string
	for rows.Next() {
		var tableName string
		if err := rows.Scan(&tableName); err != nil {
			return nil, err
		}
		tableNames = append(tableNames, tableName)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()

	var schema []SchemaInfo
	for _, tableName := range tableNames {
		// Get columns for this table
		colRows, err := db.Query(fmt.Sprintf("PRAGMA table_info(%s)", tableName))
		if err != nil {
			return nil, err
		}

		for colRows.Next() {
			var cid int
			var name, colType string
			var notNull, pk int
			var dfltValue sql.NullString
			if err := colRows.Scan(&cid, &name, &colType, &notNull, &dfltValue, &pk); err != nil {
				colRows.Close()
				return nil, err
			}
			schema = append(schema, SchemaInfo{
				TableName:  tableName,
				ColumnName: name,
				DataType:   colType,
				Comment:    "",
			})
		}
		colRows.Close()
	}

	return schema, nil
}

func (h *Harvester) querySchema(db *sql.DB, query string) ([]SchemaInfo, error) {
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var schema []SchemaInfo
	for rows.Next() {
		var s SchemaInfo
		if err := rows.Scan(&s.TableName, &s.ColumnName, &s.DataType, &s.Comment); err != nil {
			return nil, err
		}
		schema = append(schema, s)
	}

	return schema, rows.Err()
}

// SampleValues extracts sample values from a column
func (h *Harvester) SampleValues(db *sql.DB, tableName, columnName string, limit int) ([]string, error) {
	query := fmt.Sprintf("SELECT DISTINCT %s FROM %s WHERE %s IS NOT NULL LIMIT %d",
		columnName, tableName, columnName, limit)
	
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var values []string
	for rows.Next() {
		var val string
		if err := rows.Scan(&val); err != nil {
			return nil, err
		}
		values = append(values, val)
	}

	return values, rows.Err()
}

// ExtractKeywords extracts searchable keywords from schema info
func (h *Harvester) ExtractKeywords(tableName, columnName, comment string) string {
	var keywords []string
	keywords = append(keywords, strings.ToLower(tableName))
	keywords = append(keywords, strings.ToLower(columnName))
	if comment != "" {
		keywords = append(keywords, strings.ToLower(comment))
	}
	return strings.Join(keywords, " ")
}
