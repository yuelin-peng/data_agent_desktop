package text2sql

import (
	"fmt"
	"strings"

	"github.com/dataagent/desktop/internal/service/text2sql/internal/topology"
)

// ColumnSummary is a lightweight column description for the relevance prompt
type ColumnSummary struct {
	Name     string
	DataType string
}

// TableSchemaSummary is a lightweight table description for the relevance prompt
type TableSchemaSummary struct {
	Name    string
	Columns []ColumnSummary
}

// RelevancePrompt builds prompts for the LLM relevance assessment
type RelevancePrompt struct {
	Question string
	Tables   []TableSchemaSummary
}

// Build creates the LLM prompt for relevance assessment with full schema details.
func (rp *RelevancePrompt) Build() string {
	return rp.buildPrompt(false, false)
}

// BuildWithColumns creates the LLM prompt that also requests column-level relevance.
func (rp *RelevancePrompt) BuildWithColumns() string {
	return rp.buildPrompt(false, true)
}

// BuildCompact creates a compact LLM prompt with only table names (no columns).
// Used for large schemas where we do two-stage LLM filtering.
func (rp *RelevancePrompt) BuildCompact() string {
	return rp.buildPrompt(true, false)
}

func (rp *RelevancePrompt) buildPrompt(compact bool, columnLevel bool) string {
	var b strings.Builder

	if columnLevel {
		b.WriteString("You are a database expert. Given a user's question and a list of database tables with their columns, identify which tables AND specific columns are needed to answer the question.\n\n")
	} else {
		b.WriteString("You are a database expert. Given a user's question and a list of database tables, identify which tables are needed to answer the question.\n\n")
	}
	b.WriteString(fmt.Sprintf("User question: \"%s\"\n\n", rp.Question))

	if compact {
		b.WriteString("Available table names:\n")
		for _, table := range rp.Tables {
			b.WriteString(fmt.Sprintf("- %s\n", table.Name))
		}
		b.WriteString("\nRespond ONLY with a JSON object in this exact format:\n")
		b.WriteString("{\n")
		b.WriteString("  \"relevant_tables\": [\"table1\", \"table2\"],\n")
		b.WriteString("  \"reasoning\": \"brief explanation\"\n")
		b.WriteString("}\n\n")
		b.WriteString("If no tables are relevant, return: {\"relevant_tables\": [], \"reasoning\": \"...\"}\n")
		b.WriteString("Include ONLY table names from the Available table names list above. Do not invent table names.")
	} else {
		b.WriteString("Available tables:\n")
		for _, table := range rp.Tables {
			b.WriteString(fmt.Sprintf("- %s (", table.Name))
			for i, col := range table.Columns {
				if i > 0 {
					b.WriteString(", ")
				}
				b.WriteString(fmt.Sprintf("%s: %s", col.Name, col.DataType))
			}
			b.WriteString(")\n")
		}

		b.WriteString("\nRespond ONLY with a JSON object in this exact format:\n")
		b.WriteString("{\n")
		if columnLevel {
			b.WriteString("  \"relevant_tables\": [\"table1\", \"table2\"],\n")
			b.WriteString("  \"relevant_columns\": [\n")
			b.WriteString("    {\"table\": \"table1\", \"column\": \"col1\"},\n")
			b.WriteString("    {\"table\": \"table1\", \"column\": \"col2\"}\n")
			b.WriteString("  ],\n")
			b.WriteString("  \"reasoning\": \"brief explanation\"\n")
		} else {
			b.WriteString("  \"relevant_tables\": [\"table1\", \"table2\"],\n")
			b.WriteString("  \"reasoning\": \"brief explanation\"\n")
		}
		b.WriteString("}\n\n")
		if columnLevel {
			b.WriteString("If no tables are relevant, return: {\"relevant_tables\": [], \"relevant_columns\": [], \"reasoning\": \"...\"}\n")
			b.WriteString("Include ONLY table and column names from the Available tables list above. Do not invent names.")
		} else {
			b.WriteString("If no tables are relevant, return: {\"relevant_tables\": [], \"reasoning\": \"...\"}\n")
			b.WriteString("Include ONLY table names from the Available tables list above. Do not invent table names.")
		}
	}

	return b.String()
}

// FromTopologyGraph creates a RelevancePrompt from a topology graph and user question.
// It includes all tables from the graph.
func (rp *RelevancePrompt) FromTopologyGraph(graph *topology.Graph, question string) {
	rp.Question = question
	rp.Tables = nil

	for _, table := range graph.Tables {
		summary := TableSchemaSummary{
			Name: table.Name,
		}
		for _, col := range table.Columns {
			summary.Columns = append(summary.Columns, ColumnSummary{
				Name:     col.Name,
				DataType: col.DataType,
			})
		}
		rp.Tables = append(rp.Tables, summary)
	}
}
