package prompt

import (
	"fmt"
	"strings"
)

// Build creates a prompt for SQL generation
func Build(dialect string, query string, schemas map[string]string, dbInfo string) string {
	var b strings.Builder

	b.WriteString("You are an expert SQL query generator. Your task is to convert natural language questions into SQL queries.\n\n")
	if dbInfo != "" {
		b.WriteString("TARGET DATABASE: " + dbInfo + "\n\n")
	}
	b.WriteString("CRITICAL RULES:\n")
	b.WriteString("- Generate ONLY SELECT queries\n")
	b.WriteString("- NEVER use DELETE, DROP, UPDATE, INSERT, ALTER, TRUNCATE, or any data modification commands\n")
	b.WriteString("- Use proper " + dialect + " syntax\n")
	b.WriteString("- Include appropriate JOINs when multiple tables are needed\n")
	b.WriteString("- Use table aliases for readability\n")
	b.WriteString("- Return raw SQL only, no markdown, no explanations\n")

	if len(schemas) > 0 {
		b.WriteString("Available tables:\n")
		for tableName, schema := range schemas {
			b.WriteString(fmt.Sprintf("\nTable: %s\n%s\n", tableName, schema))
		}
		b.WriteString("\n")
	}

	b.WriteString(fmt.Sprintf("User question: %s\n\n", query))
	b.WriteString("Generate SQL:")

	return b.String()
}

// BuildWithContext creates a prompt with additional correction context
func BuildWithContext(dialect string, query string, schemas map[string]string, dbInfo string, context string) string {
	var b strings.Builder

	b.WriteString("You are an expert SQL query generator. Your task is to convert natural language questions into SQL queries.\n\n")
	if dbInfo != "" {
		b.WriteString("TARGET DATABASE: " + dbInfo + "\n\n")
	}
	b.WriteString("CRITICAL RULES:\n")
	b.WriteString("- Generate ONLY SELECT queries\n")
	b.WriteString("- NEVER use DELETE, DROP, UPDATE, INSERT, ALTER, TRUNCATE, or any data modification commands\n")
	b.WriteString("- Use proper " + dialect + " syntax\n")
	b.WriteString("- Include appropriate JOINs when multiple tables are needed\n")
	b.WriteString("- Use table aliases for readability\n")
	b.WriteString("- Return raw SQL only, no markdown, no explanations\n")

	if len(schemas) > 0 {
		b.WriteString("Available tables:\n")
		for tableName, schema := range schemas {
			b.WriteString(fmt.Sprintf("\nTable: %s\n%s\n", tableName, schema))
		}
		b.WriteString("\n")
	}

	b.WriteString(fmt.Sprintf("User question: %s\n\n", query))
	b.WriteString(fmt.Sprintf("Previous attempt failed with this error:\n%s\n\n", context))
	b.WriteString("Generate corrected SQL:")

	return b.String()
}

// BuildWithSamples creates a prompt that includes sample data from tables (T013, T018)
func BuildWithSamples(dialect string, query string, schemas map[string]string, dbInfo string, sampleContext string) string {
	var b strings.Builder

	b.WriteString("You are an expert SQL query generator. Your task is to convert natural language questions into SQL queries.\n\n")
	if dbInfo != "" {
		b.WriteString("TARGET DATABASE: " + dbInfo + "\n\n")
	}
	b.WriteString("CRITICAL RULES:\n")
	b.WriteString("- Generate ONLY SELECT queries\n")
	b.WriteString("- NEVER use DELETE, DROP, UPDATE, INSERT, ALTER, TRUNCATE, or any data modification commands\n")
	b.WriteString("- Use proper " + dialect + " syntax\n")
	b.WriteString("- Include appropriate JOINs when multiple tables are needed\n")
	b.WriteString("- Use table aliases for readability\n")
	b.WriteString("- Return raw SQL only, no markdown, no explanations\n")
	b.WriteString("- Use ONLY enum values provided in the sample data for WHERE clauses\n")
	b.WriteString("- Do not guess enum values; use the exact values shown in the sample\n")

	if len(schemas) > 0 {
		b.WriteString("Available tables:\n")
		for tableName, schema := range schemas {
			b.WriteString(fmt.Sprintf("\nTable: %s\n%s\n", tableName, schema))
		}
		b.WriteString("\n")
	}

	if sampleContext != "" {
		b.WriteString("SAMPLE DATA CONTEXT:\n")
		b.WriteString(sampleContext)
		b.WriteString("\n\n")
	}

	b.WriteString(fmt.Sprintf("User question: %s\n\n", query))
	b.WriteString("Generate SQL:")

	return b.String()
}

// BuildSchemaDDL creates a DDL snippet from table metadata
func BuildSchemaDDL(tableName string, columns []ColumnInfo) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("CREATE TABLE %s (\n", tableName))
	for i, col := range columns {
		if i > 0 {
			b.WriteString(",\n")
		}
		b.WriteString(fmt.Sprintf("  %s %s", col.Name, col.DataType))
		if col.IsPrimaryKey {
			b.WriteString(" PRIMARY KEY")
		}
		if !col.IsNullable {
			b.WriteString(" NOT NULL")
		}
	}
	b.WriteString("\n)")
	return b.String()
}

// ColumnInfo holds column metadata for schema building
type ColumnInfo struct {
	Name         string
	DataType     string
	IsNullable   bool
	IsPrimaryKey bool
}
