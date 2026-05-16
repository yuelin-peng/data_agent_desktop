package kb

import (
	"fmt"
	"regexp"
	"strings"
)

// PIIDetector detects personally identifiable information
type PIIDetector struct {
	patterns []PIIPattern
}

// PIIPattern represents a PII detection pattern
type PIIPattern struct {
	Name    string
	Regex   *regexp.Regexp
	ColumnHints []string
}

// NewPIIDetector creates a new PII detector with built-in patterns
func NewPIIDetector() (*PIIDetector, error) {
	d := &PIIDetector{}
	
	patterns := []struct {
		name        string
		regex       string
		columnHints []string
	}{
		{
			name:        "email",
			regex:       `[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`,
			columnHints: []string{"email", "e-mail", "mail"},
		},
		{
			name:        "phone",
			regex:       `(\+?1[-.\s]?)?\(?[0-9]{3}\)?[-.\s]?[0-9]{3}[-.\s]?[0-9]{4}`,
			columnHints: []string{"phone", "telephone", "mobile", "cell"},
		},
		{
			name:        "ssn",
			regex:       `[0-9]{3}[-.\s]?[0-9]{2}[-.\s]?[0-9]{4}`,
			columnHints: []string{"ssn", "social", "social_security"},
		},
		{
			name:        "credit_card",
			regex:       `(?:4[0-9]{12}(?:[0-9]{3})?|5[1-5][0-9]{14}|3[47][0-9]{13}|3(?:0[0-5]|[68][0-9])[0-9]{11}|6(?:011|5[0-9]{2})[0-9]{12})`,
			columnHints: []string{"credit", "card", "cc", "payment"},
		},
		{
			name:        "name",
			regex:       ``, // Names are detected via column hints primarily
			columnHints: []string{"name", "first_name", "last_name", "full_name", "customer_name"},
		},
	}
	
	for _, p := range patterns {
		var re *regexp.Regexp
		var err error
		if p.regex != "" {
			re, err = regexp.Compile(p.regex)
			if err != nil {
				return nil, fmt.Errorf("invalid PII pattern %s: %w", p.name, err)
			}
		}
		d.patterns = append(d.patterns, PIIPattern{
			Name:        p.name,
			Regex:       re,
			ColumnHints: p.columnHints,
		})
	}
	
	return d, nil
}

// DetectionResult represents PII detection results
type DetectionResult struct {
	HasPII    bool
	Fields    []string
	Patterns  []string
}

// DetectColumns checks column names for PII indicators
func (d *PIIDetector) DetectColumns(columnNames []string) *DetectionResult {
	result := &DetectionResult{}
	
	for _, col := range columnNames {
		colLower := strings.ToLower(col)
		for _, pattern := range d.patterns {
			for _, hint := range pattern.ColumnHints {
				if strings.Contains(colLower, hint) {
					result.HasPII = true
					result.Fields = append(result.Fields, col)
					result.Patterns = append(result.Patterns, pattern.Name)
					break
				}
			}
		}
	}
	
	return result
}

// DetectValues checks cell values for PII patterns
func (d *PIIDetector) DetectValues(values []string) *DetectionResult {
	result := &DetectionResult{}
	
	for _, val := range values {
		for _, pattern := range d.patterns {
			if pattern.Regex != nil && pattern.Regex.MatchString(val) {
				result.HasPII = true
				result.Patterns = append(result.Patterns, pattern.Name)
			}
		}
	}
	
	return result
}

// MaskValue masks a potentially sensitive value
func (d *PIIDetector) MaskValue(value string) string {
	if len(value) <= 4 {
		return "****"
	}
	return value[:2] + strings.Repeat("*", len(value)-4) + value[len(value)-2:]
}
