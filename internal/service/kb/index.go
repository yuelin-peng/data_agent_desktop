package kb

import (
	"strings"
)

// Index provides a simple keyword-to-schema index
type Index struct {
	entries map[string][]IndexEntry
}

// IndexEntry represents a single index entry
type IndexEntry struct {
	TableName  string
	ColumnName string
	Score      float64
}

// NewIndex creates a new search index
func NewIndex() *Index {
	return &Index{
		entries: make(map[string][]IndexEntry),
	}
}

// Add adds an entry to the index
func (idx *Index) Add(keyword string, entry IndexEntry) {
	keyword = strings.ToLower(keyword)
	idx.entries[keyword] = append(idx.entries[keyword], entry)
}

// Search finds index entries matching keywords
func (idx *Index) Search(query string) []IndexEntry {
	words := strings.Fields(strings.ToLower(query))
	var results []IndexEntry
	seen := make(map[string]bool)
	
	for _, word := range words {
		if entries, ok := idx.entries[word]; ok {
			for _, entry := range entries {
				key := entry.TableName + "." + entry.ColumnName
				if !seen[key] {
					results = append(results, entry)
					seen[key] = true
				}
			}
		}
	}
	
	return results
}

// BuildFromSchema builds an index from schema cache items
func (idx *Index) BuildFromSchema(tableName, columnName, comment string) {
	// Index column name
	idx.Add(columnName, IndexEntry{
		TableName:  tableName,
		ColumnName: columnName,
		Score:      1.0,
	})
	
	// Index comment words
	for _, word := range strings.Fields(comment) {
		word = strings.ToLower(strings.Trim(word, ".,;:!?"))
		if len(word) > 2 {
			idx.Add(word, IndexEntry{
				TableName:  tableName,
				ColumnName: columnName,
				Score:      0.8,
			})
		}
	}
}
