package text2sql

import (
	"github.com/dataagent/desktop/internal/service/text2sql/internal/topology"
)

// PIIFilter handles PII detection and masking for sampled data
type PIIFilter struct {
	level    string
	patterns []PIIPattern
}

// NewPIIFilter creates a new PII filter with the specified level
func NewPIIFilter(level string) *PIIFilter {
	if level == "" {
		level = "moderate"
	}
	return &PIIFilter{
		level:    level,
		patterns: DefaultPIIPatterns(),
	}
}

// ShouldSampleColumn determines if a column should be sampled based on PII rules
func (f *PIIFilter) ShouldSampleColumn(columnName string) bool {
	if f.level == "off" {
		return true
	}
	if f.level == "strict" {
		// In strict mode, exclude any column that matches PII patterns
		return MatchPIIPattern(columnName, f.patterns) == nil
	}
	// In moderate mode, we sample but mask the values
	return true
}

// FilterRow masks PII values in a sampled row
func (f *PIIFilter) FilterRow(row map[string]string, columnNames []string) map[string]string {
	if f.level == "off" {
		return row
	}

	filtered := make(map[string]string, len(row))
	for col, val := range row {
		pattern := MatchPIIPattern(col, f.patterns)
		if pattern != nil {
			filtered[col] = MaskValue(val, *pattern, f.level)
		} else {
			filtered[col] = val
		}
	}
	return filtered
}

// FilterEnumValues masks PII values in enum value sets
func (f *PIIFilter) FilterEnumValues(enumSets []topology.EnumValueSet) []topology.EnumValueSet {
	if f.level == "off" {
		return enumSets
	}

	filtered := make([]topology.EnumValueSet, 0, len(enumSets))
	for _, enumSet := range enumSets {
		pattern := MatchPIIPattern(enumSet.ColumnName, f.patterns)
		if pattern != nil && f.level == "strict" {
			// In strict mode, exclude enum sets for PII columns entirely
			continue
		}
		if pattern != nil && f.level == "moderate" {
			// In moderate mode, mask the enum values
			masked := make([]string, len(enumSet.Values))
			for i, val := range enumSet.Values {
				masked[i] = MaskValue(val, *pattern, f.level)
			}
			enumSet.Values = masked
		}
		filtered = append(filtered, enumSet)
	}
	return filtered
}

// GetExclusionReason returns why a column was excluded, or empty string if not excluded
func (f *PIIFilter) GetExclusionReason(columnName string) string {
	if f.level == "off" {
		return ""
	}
	pattern := MatchPIIPattern(columnName, f.patterns)
	if pattern != nil && f.level == "strict" {
		return "PII filter (strict): column matches " + pattern.Name + " pattern"
	}
	return ""
}
