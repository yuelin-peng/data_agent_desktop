package topology

import "fmt"

// MetadataQueries holds dialect-specific SQL queries for schema introspection
type MetadataQueries struct {
	ListTables         string
	ListColumns        string
	ListForeignKeys    string
	ListTableComments  string
	ListColumnComments string
}

// QueriesForDialect returns the appropriate metadata queries for a database dialect
func QueriesForDialect(dialect string) MetadataQueries {
	switch dialect {
	case "mysql":
		return mysqlQueries
	case "postgres":
		return postgresQueries
	case "sqlserver":
		return sqlserverQueries
	case "sqlite":
		return sqliteQueries
	default:
		return mysqlQueries
	}
}

var mysqlQueries = MetadataQueries{
	ListTables: `
		SELECT TABLE_NAME, TABLE_COMMENT
		FROM information_schema.TABLES
		WHERE TABLE_SCHEMA = DATABASE()
		  AND TABLE_TYPE = 'BASE TABLE'
	`,
	ListColumns: `
		SELECT 
			c.TABLE_NAME,
			c.COLUMN_NAME,
			c.DATA_TYPE,
			c.COLUMN_COMMENT,
			c.IS_NULLABLE = 'YES' as IS_NULLABLE,
			c.COLUMN_KEY = 'PRI' as IS_PRIMARY_KEY
		FROM information_schema.COLUMNS c
		WHERE c.TABLE_SCHEMA = DATABASE()
	`,
	ListForeignKeys: `
		SELECT
			TABLE_NAME,
			COLUMN_NAME,
			REFERENCED_TABLE_NAME,
			REFERENCED_COLUMN_NAME
		FROM information_schema.KEY_COLUMN_USAGE
		WHERE TABLE_SCHEMA = DATABASE()
		  AND REFERENCED_TABLE_NAME IS NOT NULL
	`,
	ListTableComments: `
		SELECT TABLE_NAME, TABLE_COMMENT
		FROM information_schema.TABLES
		WHERE TABLE_SCHEMA = DATABASE()
		  AND TABLE_TYPE = 'BASE TABLE'
	`,
	ListColumnComments: `
		SELECT TABLE_NAME, COLUMN_NAME, COLUMN_COMMENT
		FROM information_schema.COLUMNS
		WHERE TABLE_SCHEMA = DATABASE()
	`,
}

var postgresQueries = MetadataQueries{
	ListTables: `
		SELECT c.relname as table_name, d.description as table_comment
		FROM pg_class c
		LEFT JOIN pg_description d ON d.objoid = c.oid AND d.objsubid = 0
		WHERE c.relkind = 'r'
		  AND c.relnamespace = (SELECT oid FROM pg_namespace WHERE nspname = current_schema())
	`,
	ListColumns: `
		SELECT
			c.table_name,
			c.column_name,
			c.data_type,
			pg_catalog.col_description(pgc.oid, a.attnum) as column_comment,
			c.is_nullable = 'YES' as is_nullable,
			COALESCE(pk.is_primary_key, false) as is_primary_key
		FROM information_schema.columns c
		JOIN pg_catalog.pg_class pgc ON pgc.relname = c.table_name
		JOIN pg_catalog.pg_attribute a ON a.attrelid = pgc.oid AND a.attname = c.column_name
		LEFT JOIN (
			SELECT kcu.table_name, kcu.column_name, true as is_primary_key
			FROM information_schema.table_constraints tc
			JOIN information_schema.key_column_usage kcu 
				ON tc.constraint_name = kcu.constraint_name AND tc.table_schema = kcu.table_schema
			WHERE tc.constraint_type = 'PRIMARY KEY'
			  AND tc.table_schema = current_schema()
		) pk ON pk.table_name = c.table_name AND pk.column_name = c.column_name
		WHERE c.table_schema = current_schema()
	`,
	ListForeignKeys: `
		SELECT
			kcu.table_name,
			kcu.column_name,
			ccu.table_name AS referenced_table_name,
			ccu.column_name AS referenced_column_name
		FROM information_schema.table_constraints tc
		JOIN information_schema.key_column_usage kcu
			ON tc.constraint_name = kcu.constraint_name AND tc.table_schema = kcu.table_schema
		JOIN information_schema.constraint_column_usage ccu
			ON ccu.constraint_name = tc.constraint_name AND ccu.table_schema = tc.table_schema
		WHERE tc.constraint_type = 'FOREIGN KEY'
		  AND tc.table_schema = current_schema()
	`,
	ListTableComments: `
		SELECT c.relname as table_name, d.description as table_comment
		FROM pg_class c
		LEFT JOIN pg_description d ON d.objoid = c.oid AND d.objsubid = 0
		WHERE c.relkind = 'r'
		  AND c.relnamespace = (SELECT oid FROM pg_namespace WHERE nspname = current_schema())
	`,
	ListColumnComments: `
		SELECT c.table_name, c.column_name, pg_catalog.col_description(pgc.oid, a.attnum) as column_comment
		FROM information_schema.columns c
		JOIN pg_catalog.pg_class pgc ON pgc.relname = c.table_name
		JOIN pg_catalog.pg_attribute a ON a.attrelid = pgc.oid AND a.attname = c.column_name
		WHERE c.table_schema = current_schema()
	`,
}

var sqlserverQueries = MetadataQueries{
	ListTables: `
		SELECT t.name AS table_name, ep.value AS table_comment
		FROM sys.tables t
		LEFT JOIN sys.extended_properties ep 
			ON ep.major_id = t.object_id AND ep.minor_id = 0 AND ep.name = 'MS_Description'
	`,
	ListColumns: `
		SELECT
			t.name AS table_name,
			c.name AS column_name,
			ty.name AS data_type,
			ep.value AS column_comment,
			c.is_nullable,
			CASE WHEN pk.column_id IS NOT NULL THEN 1 ELSE 0 END AS is_primary_key
		FROM sys.tables t
		JOIN sys.columns c ON c.object_id = t.object_id
		JOIN sys.types ty ON ty.user_type_id = c.user_type_id
		LEFT JOIN sys.extended_properties ep 
			ON ep.major_id = t.object_id AND ep.minor_id = c.column_id AND ep.name = 'MS_Description'
		LEFT JOIN (
			SELECT ic.object_id, ic.column_id
			FROM sys.indexes i
			JOIN sys.index_columns ic ON ic.object_id = i.object_id AND ic.index_id = i.index_id
			WHERE i.is_primary_key = 1
		) pk ON pk.object_id = t.object_id AND pk.column_id = c.column_id
	`,
	ListForeignKeys: `
		SELECT
			OBJECT_NAME(fk.parent_object_id) AS table_name,
			COL_NAME(fkc.parent_object_id, fkc.parent_column_id) AS column_name,
			OBJECT_NAME(fk.referenced_object_id) AS referenced_table_name,
			COL_NAME(fkc.referenced_object_id, fkc.referenced_column_id) AS referenced_column_name
		FROM sys.foreign_keys fk
		JOIN sys.foreign_key_columns fkc 
			ON fkc.constraint_object_id = fk.object_id
	`,
	ListTableComments: `
		SELECT t.name AS table_name, ep.value AS table_comment
		FROM sys.tables t
		LEFT JOIN sys.extended_properties ep 
			ON ep.major_id = t.object_id AND ep.minor_id = 0 AND ep.name = 'MS_Description'
	`,
	ListColumnComments: `
		SELECT t.name AS table_name, c.name AS column_name, ep.value AS column_comment
		FROM sys.tables t
		JOIN sys.columns c ON c.object_id = t.object_id
		LEFT JOIN sys.extended_properties ep 
			ON ep.major_id = t.object_id AND ep.minor_id = c.column_id AND ep.name = 'MS_Description'
	`,
}

var sqliteQueries = MetadataQueries{
	ListTables: `
		SELECT name as table_name, '' as table_comment
		FROM sqlite_master
		WHERE type = 'table' AND name NOT LIKE 'sqlite_%'
	`,
	ListColumns: `
		SELECT 
			m.name as table_name,
			p.name as column_name,
			p.type as data_type,
			'' as column_comment,
			p."notnull" as is_nullable,
			p.pk as is_primary_key
		FROM sqlite_master m
		JOIN pragma_table_info(m.name) p
		WHERE m.type = 'table'
	`,
	ListForeignKeys: `
		SELECT 
			m.name as table_name,
			p."from" as column_name,
			p."table" as referenced_table_name,
			p."to" as referenced_column_name
		FROM sqlite_master m
		JOIN pragma_foreign_key_list(m.name) p
		WHERE m.type = 'table'
	`,
	ListTableComments: `
		SELECT name as table_name, '' as table_comment
		FROM sqlite_master
		WHERE type = 'table' AND name NOT LIKE 'sqlite_%'
	`,
	ListColumnComments: `
		SELECT 
			m.name as table_name,
			p.name as column_name,
			'' as column_comment
		FROM sqlite_master m
		JOIN pragma_table_info(m.name) p
		WHERE m.type = 'table'
	`,
}

// SamplingQueries holds dialect-specific queries for data sampling
type SamplingQueries struct {
	Dialect             string
	BuildEnumCount      func(tableName, columnName string) string
	BuildEnumValues     func(tableName, columnName string, limit int) string
	BuildRowSample      func(tableName string, limit int) string
	BuildRowByValue     func(tableName, columnName, value string) string
	BuildPrivilegeCheck func(tableName string) string
	BuildCountRows      func(tableName string) string
}

// SamplingQueriesForDialect returns sampling queries for a database dialect
func SamplingQueriesForDialect(dialect string) SamplingQueries {
	switch dialect {
	case "mysql":
		return mysqlSamplingQueries
	case "postgres":
		return postgresSamplingQueries
	case "sqlserver":
		return sqlserverSamplingQueries
	case "sqlite":
		return sqliteSamplingQueries
	default:
		return mysqlSamplingQueries
	}
}

var mysqlSamplingQueries = SamplingQueries{
	Dialect: "mysql",
	BuildEnumCount: func(tableName, columnName string) string {
		return fmt.Sprintf("SELECT COUNT(DISTINCT `%s`) FROM `%s`", columnName, tableName)
	},
	BuildEnumValues: func(tableName, columnName string, limit int) string {
		return fmt.Sprintf("SELECT DISTINCT `%s` FROM `%s` LIMIT %d", columnName, tableName, limit)
	},
	BuildRowSample: func(tableName string, limit int) string {
		return fmt.Sprintf("SELECT * FROM `%s` LIMIT %d", tableName, limit)
	},
	BuildRowByValue: func(tableName, columnName, value string) string {
		return fmt.Sprintf("SELECT * FROM `%s` WHERE `%s` = '%s' LIMIT 1", tableName, columnName, value)
	},
	BuildPrivilegeCheck: func(tableName string) string {
		return fmt.Sprintf("SELECT 1 FROM `%s` LIMIT 1", tableName)
	},
	BuildCountRows: func(tableName string) string {
		return fmt.Sprintf("SELECT COUNT(*) FROM `%s`", tableName)
	},
}

var postgresSamplingQueries = SamplingQueries{
	Dialect: "postgres",
	BuildEnumCount: func(tableName, columnName string) string {
		return fmt.Sprintf("SELECT COUNT(DISTINCT \"%s\") FROM \"%s\"", columnName, tableName)
	},
	BuildEnumValues: func(tableName, columnName string, limit int) string {
		return fmt.Sprintf("SELECT DISTINCT \"%s\" FROM \"%s\" LIMIT %d", columnName, tableName, limit)
	},
	BuildRowSample: func(tableName string, limit int) string {
		return fmt.Sprintf("SELECT * FROM \"%s\" LIMIT %d", tableName, limit)
	},
	BuildRowByValue: func(tableName, columnName, value string) string {
		return fmt.Sprintf("SELECT * FROM \"%s\" WHERE \"%s\" = '%s' LIMIT 1", tableName, columnName, value)
	},
	BuildPrivilegeCheck: func(tableName string) string {
		return fmt.Sprintf("SELECT has_table_privilege('%s', 'SELECT')", tableName)
	},
	BuildCountRows: func(tableName string) string {
		return fmt.Sprintf("SELECT COUNT(*) FROM \"%s\"", tableName)
	},
}

var sqlserverSamplingQueries = SamplingQueries{
	Dialect: "sqlserver",
	BuildEnumCount: func(tableName, columnName string) string {
		return fmt.Sprintf("SELECT COUNT(DISTINCT [%s]) FROM [%s]", columnName, tableName)
	},
	BuildEnumValues: func(tableName, columnName string, limit int) string {
		return fmt.Sprintf("SELECT DISTINCT TOP %d [%s] FROM [%s]", limit, columnName, tableName)
	},
	BuildRowSample: func(tableName string, limit int) string {
		return fmt.Sprintf("SELECT TOP %d * FROM [%s]", limit, tableName)
	},
	BuildRowByValue: func(tableName, columnName, value string) string {
		return fmt.Sprintf("SELECT TOP 1 * FROM [%s] WHERE [%s] = '%s'", tableName, columnName, value)
	},
	BuildPrivilegeCheck: func(tableName string) string {
		return fmt.Sprintf("SELECT HAS_PERMS_BY_NAME('%s', 'OBJECT', 'SELECT')", tableName)
	},
	BuildCountRows: func(tableName string) string {
		return fmt.Sprintf("SELECT COUNT(*) FROM [%s]", tableName)
	},
}

var sqliteSamplingQueries = SamplingQueries{
	Dialect: "sqlite",
	BuildEnumCount: func(tableName, columnName string) string {
		return fmt.Sprintf("SELECT COUNT(DISTINCT \"%s\") FROM \"%s\"", columnName, tableName)
	},
	BuildEnumValues: func(tableName, columnName string, limit int) string {
		return fmt.Sprintf("SELECT DISTINCT \"%s\" FROM \"%s\" LIMIT %d", columnName, tableName, limit)
	},
	BuildRowSample: func(tableName string, limit int) string {
		return fmt.Sprintf("SELECT * FROM \"%s\" LIMIT %d", tableName, limit)
	},
	BuildRowByValue: func(tableName, columnName, value string) string {
		return fmt.Sprintf("SELECT * FROM \"%s\" WHERE \"%s\" = '%s' LIMIT 1", tableName, columnName, value)
	},
	BuildPrivilegeCheck: func(tableName string) string {
		return fmt.Sprintf("SELECT 1 FROM \"%s\" LIMIT 1", tableName)
	},
	BuildCountRows: func(tableName string) string {
		return fmt.Sprintf("SELECT COUNT(*) FROM \"%s\"", tableName)
	},
}
