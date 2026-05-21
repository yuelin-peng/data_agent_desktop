package topology

import "fmt"

// TableNode represents a database table in the topology graph
type TableNode struct {
	Name         string       `json:"name"`
	Columns      []ColumnNode `json:"columns"`
	Comment      string       `json:"comment,omitempty"`
	ForeignKeys  []ForeignKey `json:"foreign_keys,omitempty"`
	IncomingKeys []ForeignKey `json:"incoming_keys,omitempty"`
}

// ColumnNode represents a column within a table
type ColumnNode struct {
	Name         string `json:"name"`
	DataType     string `json:"data_type"`
	Comment      string `json:"comment,omitempty"`
	IsNullable   bool   `json:"is_nullable"`
	IsPrimaryKey bool   `json:"is_primary_key"`
}

// ForeignKey represents a foreign key relationship
type ForeignKey struct {
	ColumnName   string `json:"column_name"`
	RefTableName string `json:"ref_table_name"`
	RefColumnName string `json:"ref_column_name"`
}

// Graph is the in-memory table topology graph
type Graph struct {
	Tables        map[string]*TableNode `json:"tables"`
	DatabaseName  string                `json:"database_name"`
	SchemaHash    string                `json:"schema_hash,omitempty"`
	IsComplete    bool                  `json:"is_complete"`
	LoadedCount   int                   `json:"loaded_count"`
	TotalCount    int                   `json:"total_count"`
}

// NewGraph creates a new topology graph
func NewGraph() *Graph {
	return &Graph{
		Tables:     make(map[string]*TableNode),
		IsComplete: true,
	}
}

// SetLazyLoaded marks the graph as partially loaded
func (g *Graph) SetLazyLoaded(loaded, total int) {
	g.LoadedCount = loaded
	g.TotalCount = total
	g.IsComplete = loaded >= total
}

// ComputeHash generates a simple hash of schema names for change detection
func (g *Graph) ComputeHash() string {
	var names []string
	for name := range g.Tables {
		names = append(names, name)
	}
	return fmt.Sprintf("%d:%v", len(names), names)
}

// AddTable adds a table to the graph
func (g *Graph) AddTable(table *TableNode) {
	g.Tables[table.Name] = table
}

// GetTable retrieves a table by name
func (g *Graph) GetTable(name string) (*TableNode, bool) {
	table, ok := g.Tables[name]
	return table, ok
}

// GetRelatedTables returns tables related via foreign keys (1-hop)
func (g *Graph) GetRelatedTables(tableName string) []*TableNode {
	table, ok := g.Tables[tableName]
	if !ok {
		return nil
	}

	var related []*TableNode
	seen := map[string]bool{tableName: true}

	for _, fk := range table.ForeignKeys {
		if refTable, ok := g.Tables[fk.RefTableName]; ok && !seen[fk.RefTableName] {
			related = append(related, refTable)
			seen[fk.RefTableName] = true
		}
	}

	// Also find tables that reference this table
	for name, t := range g.Tables {
		if seen[name] {
			continue
		}
		for _, fk := range t.ForeignKeys {
			if fk.RefTableName == tableName {
				related = append(related, t)
				seen[name] = true
				break
			}
		}
	}

	return related
}
