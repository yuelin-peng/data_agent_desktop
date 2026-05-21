package core

import (
	"testing"

	"github.com/dataagent/desktop/go-text2sql/config"
	"github.com/dataagent/desktop/go-text2sql/internal/topology"
)

func TestDiscoveryEngine_FuzzyMatching(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.Discovery.MaxCandidateTables = 10
	cfg.Discovery.FuzzyMatchThreshold = 0.3
	cfg.Discovery.ExpandForeignKeys = true

	de := NewDiscoveryEngine(cfg)

	// Build a synthetic schema
	de.graph.Tables["users"] = &topology.TableNode{
		Name:    "users",
		Comment: "User accounts",
		Columns: []topology.ColumnNode{
			{Name: "id", DataType: "INT"},
			{Name: "name", DataType: "VARCHAR"},
			{Name: "email", DataType: "VARCHAR"},
		},
	}
	de.graph.Tables["orders"] = &topology.TableNode{
		Name:    "orders",
		Comment: "Customer orders",
		Columns: []topology.ColumnNode{
			{Name: "id", DataType: "INT"},
			{Name: "user_id", DataType: "INT"},
			{Name: "total", DataType: "DECIMAL"},
		},
		ForeignKeys: []topology.ForeignKey{
			{ColumnName: "user_id", RefTableName: "users", RefColumnName: "id"},
		},
	}
	de.graph.Tables["products"] = &topology.TableNode{
		Name:    "products",
		Comment: "Product catalog",
		Columns: []topology.ColumnNode{
			{Name: "id", DataType: "INT"},
			{Name: "name", DataType: "VARCHAR"},
			{Name: "price", DataType: "DECIMAL"},
		},
	}

	tests := []struct {
		name           string
		query          string
		expectedTables []string
		minMatches     int
	}{
		{
			name:           "Exact table name",
			query:          "show all users",
			expectedTables: []string{"users"},
			minMatches:     1,
		},
		{
			name:           "Table name in query",
			query:          "list customer orders",
			expectedTables: []string{"orders"},
			minMatches:     1,
		},
		{
			name:           "Column name match",
			query:          "email",
			expectedTables: []string{"users"},
			minMatches:     1,
		},
		{
			name:           "Multiple related tables",
			query:          "orders users",
			expectedTables: []string{"orders", "users"},
			minMatches:     2,
		},
		{
			name:           "Comment match",
			query:          "product catalog items",
			expectedTables: []string{"products"},
			minMatches:     1,
		},
		{
			name:       "No match",
			query:      "show inventory warehouses",
			minMatches: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := de.Discover(tt.query)
			if tt.minMatches == 0 {
				if err == nil && len(result.Tables) > 0 {
					t.Logf("No-match query returned tables: %v", result.Tables)
				}
				return
			}

			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if len(result.Tables) < tt.minMatches {
				t.Errorf("Expected at least %d matches, got %d: %v", tt.minMatches, len(result.Tables), result.Tables)
			}

			for _, expected := range tt.expectedTables {
				found := false
				for _, table := range result.Tables {
					if table == expected {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("Expected table %s not found in results: %v", expected, result.Tables)
				}
			}
		})
	}
}

func TestDiscoveryEngine_ForeignKeyExpansion(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.Discovery.MaxCandidateTables = 10
	cfg.Discovery.FuzzyMatchThreshold = 0.3
	cfg.Discovery.ExpandForeignKeys = true

	de := NewDiscoveryEngine(cfg)

	de.graph.Tables["users"] = &topology.TableNode{
		Name: "users",
		Columns: []topology.ColumnNode{
			{Name: "id", DataType: "INT"},
		},
	}
	de.graph.Tables["orders"] = &topology.TableNode{
		Name: "orders",
		Columns: []topology.ColumnNode{
			{Name: "id", DataType: "INT"},
			{Name: "user_id", DataType: "INT"},
		},
		ForeignKeys: []topology.ForeignKey{
			{ColumnName: "user_id", RefTableName: "users", RefColumnName: "id"},
		},
	}

	// Query matching only "orders" should also include "users" via FK
	result, err := de.Discover("show orders")
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	hasOrders := false
	hasUsers := false
	for _, t := range result.Tables {
		if t == "orders" {
			hasOrders = true
		}
		if t == "users" {
			hasUsers = true
		}
	}

	if !hasOrders {
		t.Error("Expected 'orders' table in results")
	}
	if !hasUsers {
		t.Error("Expected 'users' table to be included via FK expansion")
	}
}

func TestDiscoveryEngine_NoTopology(t *testing.T) {
	cfg := config.DefaultConfig()
	de := NewDiscoveryEngine(cfg)

	_, err := de.Discover("show users")
	if err == nil {
		t.Error("Expected error when topology is not built")
	}
}
