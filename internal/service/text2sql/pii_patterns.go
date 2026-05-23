package text2sql

import (
	"regexp"
	"strings"
)

// PIIPattern defines a regex-based pattern for detecting personally identifiable information
type PIIPattern struct {
	Name         string         // e.g., "email", "phone", "ssn", "credit_card"
	ColumnNames  []string       // wildcard patterns for column names (e.g., "*email*")
	ContentRegex *regexp.Regexp // optional content validation regex
}

// DefaultPIIPatterns returns the built-in PII detection patterns
func DefaultPIIPatterns() []PIIPattern {
	return []PIIPattern{
		{
			Name:         "email",
			ColumnNames:  []string{"*email*", "*e_mail*", "*mail_address*"},
			ContentRegex: regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`),
		},
		{
			Name:         "phone",
			ColumnNames:  []string{"*phone*", "*mobile*", "*cell*", "*tel*", "*fax*"},
			ContentRegex: regexp.MustCompile(`^\+?[\d\s\-\(\)]{7,20}$`),
		},
		{
			Name:         "ssn",
			ColumnNames:  []string{"*ssn*", "*social*", "*social_security*", "*sin*"},
			ContentRegex: regexp.MustCompile(`^\d{3}[-\s]?\d{2}[-\s]?\d{4}$`),
		},
		{
			Name:         "credit_card",
			ColumnNames:  []string{"*credit*", "*card*", "*cc*", "*cvv*", "*ccv*", "*card_number*"},
			ContentRegex: regexp.MustCompile(`^\d{4}[-\s]?\d{4}[-\s]?\d{4}[-\s]?\d{4}$`),
		},
	}
}

// MatchPIIPattern checks if a column name matches any PII pattern
func MatchPIIPattern(columnName string, patterns []PIIPattern) *PIIPattern {
	lowerCol := strings.ToLower(columnName)
	for i := range patterns {
		for _, wildName := range patterns[i].ColumnNames {
			if wildcardMatch(wildName, lowerCol) {
				return &patterns[i]
			}
		}
	}
	return nil
}

// wildcardMatch performs simple glob-style matching where * matches any sequence
func wildcardMatch(pattern, str string) bool {
	// Convert glob pattern to regex: escape special chars, replace * with .*
	escaped := regexp.QuoteMeta(pattern)
	escaped = strings.ReplaceAll(escaped, `\*`, `.*`)
	re, err := regexp.Compile(`^` + escaped + `$`)
	if err != nil {
		return false
	}
	return re.MatchString(str)
}

// MaskValue masks a potentially sensitive value based on PII filter level
func MaskValue(value string, pattern PIIPattern, level string) string {
	switch level {
	case "strict":
		return "[REDACTED]"
	case "moderate":
		return moderateMask(value, pattern)
	case "off":
		return value
	default:
		return value
	}
}

// moderateMask applies a moderate masking strategy: show last 4 characters if possible
func moderateMask(value string, pattern PIIPattern) string {
	if len(value) <= 4 {
		return "****"
	}
	switch pattern.Name {
	case "email":
		// mask everything before @
		if idx := strings.Index(value, "@"); idx > 0 {
			return "****" + value[idx:]
		}
	case "phone":
		// show last 4 digits
		digits := regexp.MustCompile(`\d`).FindAllString(value, -1)
		if len(digits) >= 4 {
			return "****-****-" + strings.Join(digits[len(digits)-4:], "")
		}
	case "ssn":
		// show last 4
		return "***-**-" + value[len(value)-4:]
	case "credit_card":
		// show last 4
		return "****-****-****-" + value[len(value)-4:]
	}
	return "****" + value[len(value)-4:]
}
