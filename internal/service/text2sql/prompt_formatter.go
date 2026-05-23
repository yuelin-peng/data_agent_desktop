package text2sql

import (
	"fmt"
	"strings"

	"github.com/dataagent/desktop/internal/service/text2sql/internal/topology"
)

// PromptFormatter formats sample data for inclusion in LLM prompts
type PromptFormatter struct {
	maxTokens int
}

// NewPromptFormatter creates a new prompt formatter
func NewPromptFormatter(maxTokens int) *PromptFormatter {
	if maxTokens <= 0 {
		maxTokens = 2048
	}
	return &PromptFormatter{maxTokens: maxTokens}
}

// FormatEnumValues formats enum values as "Column: [value1, value2, ...]" (T012)
func (pf *PromptFormatter) FormatEnumValues(enumSets []topology.EnumValueSet) string {
	if len(enumSets) == 0 {
		return ""
	}

	var b strings.Builder
	b.WriteString("Enumeration Values:\n")
	for _, enum := range enumSets {
		b.WriteString(fmt.Sprintf("  %s: %v\n", enum.ColumnName, enum.Values))
	}
	return b.String()
}

// FormatSampleRows formats sample rows as a markdown table (T017)
func (pf *PromptFormatter) FormatSampleRows(sample *topology.TableSample) string {
	if sample == nil || len(sample.Rows) == 0 {
		return ""
	}

	// Collect all column names from first row
	var columns []string
	for col := range sample.Rows[0].Values {
		columns = append(columns, col)
	}
	if len(columns) == 0 {
		return ""
	}

	var b strings.Builder
	b.WriteString(fmt.Sprintf("Sample Data from %s (%d rows):\n\n", sample.TableName, sample.RowCount))

	// Header
	b.WriteString("| " + strings.Join(columns, " | ") + " |\n")

	// Separator
	sep := make([]string, len(columns))
	for i := range sep {
		sep[i] = "---"
	}
	b.WriteString("| " + strings.Join(sep, " | ") + " |\n")

	// Rows (limit to first 10 for prompt brevity)
	maxRows := 10
	if len(sample.Rows) < maxRows {
		maxRows = len(sample.Rows)
	}
	for i := 0; i < maxRows; i++ {
		row := sample.Rows[i]
		var vals []string
		for _, col := range columns {
			v := row.Values[col]
			// Truncate long values
			if len(v) > 50 {
				v = v[:47] + "..."
			}
			// Escape pipe characters
			v = strings.ReplaceAll(v, "|", "\\|")
			vals = append(vals, v)
		}
		b.WriteString("| " + strings.Join(vals, " | ") + " |\n")
	}

	if len(sample.Rows) > maxRows {
		b.WriteString(fmt.Sprintf("\n... and %d more rows\n", len(sample.Rows)-maxRows))
	}

	return b.String()
}

// FormatTableContext combines enum values and sample rows into a single context block
func (pf *PromptFormatter) FormatTableContext(sample *topology.TableSample) string {
	if sample == nil {
		return ""
	}

	var parts []string

	if len(sample.EnumColumns) > 0 {
		parts = append(parts, pf.FormatEnumValues(sample.EnumColumns))
	}

	if len(sample.Rows) > 0 {
		parts = append(parts, pf.FormatSampleRows(sample))
	}

	if len(parts) == 0 {
		return ""
	}

	return strings.Join(parts, "\n")
}

// BuildPromptWithSamples creates a prompt that includes sample data for the given tables
func (pf *PromptFormatter) BuildPromptWithSamples(basePrompt string, samples map[string]*topology.TableSample) string {
	if len(samples) == 0 {
		return basePrompt
	}

	var contextParts []string
	for tableName, sample := range samples {
		if sample == nil {
			continue
		}
		ctx := pf.FormatTableContext(sample)
		if ctx != "" {
			contextParts = append(contextParts, fmt.Sprintf("## Table: %s\n%s", tableName, ctx))
		}
	}

	if len(contextParts) == 0 {
		return basePrompt
	}

	// Insert sample context before the final SQL generation prompt
	sampleContext := "\nSAMPLE DATA CONTEXT:\n" + strings.Join(contextParts, "\n\n") + "\n\n"

	// Find a good insertion point - before "Generate SQL:"
	if idx := strings.LastIndex(basePrompt, "Generate SQL:"); idx != -1 {
		return basePrompt[:idx] + sampleContext + basePrompt[idx:]
	}

	// Fallback: append to the end
	return basePrompt + sampleContext
}

// ApplyPriorityFallback implements context window priority fallback (T019)
// When prompt would exceed token limit, keeps enum values first, then truncates sample rows
func (pf *PromptFormatter) ApplyPriorityFallback(samples map[string]*topology.TableSample, maxBytes int) map[string]*topology.TableSample {
	if maxBytes <= 0 {
		maxBytes = pf.maxTokens * 4 // rough estimate: 4 bytes per token
	}

	result := make(map[string]*topology.TableSample)
	var totalBytes int

	// First pass: include all enum values (highest priority)
	for tableName, sample := range samples {
		if sample == nil {
			continue
		}
		newSample := &topology.TableSample{
			TableName:   sample.TableName,
			SampledAt:   sample.SampledAt,
			RowCount:    0,
			Rows:        nil,
			EnumColumns: sample.EnumColumns,
		}
		result[tableName] = newSample
		totalBytes += len(pf.FormatEnumValues(sample.EnumColumns))
	}

	// Second pass: add sample rows until we hit the limit
	for tableName, sample := range samples {
		if sample == nil || len(sample.Rows) == 0 {
			continue
		}

		existing, ok := result[tableName]
		if !ok {
			existing = &topology.TableSample{TableName: tableName}
			result[tableName] = existing
		}

		var keptRows []topology.SampleRow
		for _, row := range sample.Rows {
			rowBytes := estimateRowSize(row)
			if totalBytes+rowBytes > maxBytes {
				break
			}
			totalBytes += rowBytes
			keptRows = append(keptRows, row)
		}

		existing.Rows = keptRows
		existing.RowCount = len(keptRows)
	}

	return result
}

// estimateRowSize provides a rough byte estimate for a sample row
func estimateRowSize(row topology.SampleRow) int {
	size := 0
	for k, v := range row.Values {
		size += len(k) + len(v) + 4 // delimiter overhead
	}
	return size
}
