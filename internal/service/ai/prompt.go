package ai

import (
	"fmt"
	"strings"
)

// PromptBuilder constructs prompts for the LLM
type PromptBuilder struct{}

// NewPromptBuilder creates a new prompt builder
func NewPromptBuilder() *PromptBuilder {
	return &PromptBuilder{}
}

// BuildPrompt creates a prompt from context and natural language
func (p *PromptBuilder) BuildPrompt(schema []SchemaEntry, metrics []MetricEntry, aliases []AliasEntry, question string) string {
	var parts []string
	
	parts = append(parts, "You are a SQL generator for business analysts. Convert the user's question into valid SQL.")
	parts = append(parts, "")
	
	// Add schema context
	if len(schema) > 0 {
		parts = append(parts, "Database Schema:")
		for _, s := range schema {
			parts = append(parts, fmt.Sprintf("- %s.%s (%s) %s", s.TableName, s.ColumnName, s.DataType, s.Comment))
		}
		parts = append(parts, "")
	}
	
	// Add metrics context
	if len(metrics) > 0 {
		parts = append(parts, "Business Metrics:")
		for _, m := range metrics {
			parts = append(parts, fmt.Sprintf("- %s = %s", m.Name, m.Formula))
		}
		parts = append(parts, "")
	}
	
	// Add aliases context
	if len(aliases) > 0 {
		parts = append(parts, "Field Aliases:")
		for _, a := range aliases {
			parts = append(parts, fmt.Sprintf("- %s.%s -> %s", a.TableName, a.ColumnName, a.Alias))
		}
		parts = append(parts, "")
	}
	
	parts = append(parts, fmt.Sprintf("User Question: %s", question))
	parts = append(parts, "")
	parts = append(parts, "Respond with JSON containing: sql, visualization_type (table|line|bar|pie|kpi|area), title")
	
	return strings.Join(parts, "\n")
}

// SchemaEntry represents a schema entry for prompt building
type SchemaEntry struct {
	TableName  string
	ColumnName string
	DataType   string
	Comment    string
}

// MetricEntry represents a metric entry for prompt building
type MetricEntry struct {
	Name    string
	Formula string
}

// AliasEntry represents an alias entry for prompt building
type AliasEntry struct {
	TableName  string
	ColumnName string
	Alias      string
}
