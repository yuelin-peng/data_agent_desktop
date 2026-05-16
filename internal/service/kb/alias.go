package kb

import (
	"fmt"
	"strings"
)

// AliasResolver resolves field aliases to database columns
type AliasResolver struct{}

// NewAliasResolver creates a new alias resolver
func NewAliasResolver() *AliasResolver {
	return &AliasResolver{}
}

// Resolve converts an alias to its database column reference
func (r *AliasResolver) Resolve(alias string, aliases map[string]string) (string, error) {
	if col, ok := aliases[strings.ToLower(alias)]; ok {
		return col, nil
	}
	return "", fmt.Errorf("alias not found: %s", alias)
}

// BuildAliasMap creates a lookup map from alias definitions
func (r *AliasResolver) BuildAliasMap(definitions []AliasDefinition) map[string]string {
	result := make(map[string]string)
	for _, def := range definitions {
		key := strings.ToLower(def.Alias)
		result[key] = def.ColumnReference
	}
	return result
}

// AliasDefinition represents an alias mapping
type AliasDefinition struct {
	Alias           string
	ColumnReference string
}
