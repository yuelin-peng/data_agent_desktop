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

// Build creates the LLM prompt for relevance assessment.
// The prompt asks the LLM to identify which tables are relevant to the user's question.
func (rp *RelevancePrompt) Build() string {
	var b strings.Builder

	b.WriteString("You are a database expert. Given a user's question and a list of database tables with their columns, identify which tables are needed to answer the question.\n\n")
	b.WriteString(fmt.Sprintf("User question: \"%s\"\n\n", rp.Question))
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
	b.WriteString("  \"relevant_tables\": [\"table1\", \"table2\"],\n")
	b.WriteString("  \"reasoning\": \"brief explanation\"\n")
	b.WriteString("}\n\n")
	b.WriteString("If no tables are relevant, return: {\"relevant_tables\": [], \"reasoning\": \"...\"}\n")
	b.WriteString("Include ONLY table names from the Available tables list above. Do not invent table names.")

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
