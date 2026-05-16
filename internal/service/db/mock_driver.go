package db

import (
	"fmt"
)

// MockDriver provides a mock database for UI testing
type MockDriver struct {
	schema []SchemaInfo
	data   map[string][]map[string]interface{}
}

// NewMockDriver creates a new mock database driver
func NewMockDriver() *MockDriver {
	return &MockDriver{
		schema: []SchemaInfo{
			{TableName: "orders", ColumnName: "id", DataType: "INT"},
			{TableName: "orders", ColumnName: "region", DataType: "VARCHAR"},
			{TableName: "orders", ColumnName: "sales", DataType: "DECIMAL"},
			{TableName: "orders", ColumnName: "order_date", DataType: "DATE"},
		},
		data: map[string][]map[string]interface{}{
			"orders": {
				{"id": 1, "region": "North", "sales": 150000.00, "order_date": "2024-01-15"},
				{"id": 2, "region": "South", "sales": 120000.00, "order_date": "2024-01-16"},
				{"id": 3, "region": "East", "sales": 180000.00, "order_date": "2024-01-17"},
				{"id": 4, "region": "West", "sales": 90000.00, "order_date": "2024-01-18"},
			},
		},
	}
}

// GetSchema returns the mock schema
func (m *MockDriver) GetSchema() []SchemaInfo {
	return m.schema
}

// GetData returns mock data for a table
func (m *MockDriver) GetData(tableName string) ([]map[string]interface{}, error) {
	if data, ok := m.data[tableName]; ok {
		return data, nil
	}
	return nil, fmt.Errorf("table not found: %s", tableName)
}

// GenerateLargeDataset creates a large dataset for performance testing
func (m *MockDriver) GenerateLargeDataset(rows int) error {
	// Generate mock data
	var data []map[string]interface{}
	regions := []string{"North", "South", "East", "West"}
	for i := 0; i < rows; i++ {
		data = append(data, map[string]interface{}{
			"id":         i + 1,
			"region":     regions[i%len(regions)],
			"sales":      float64(100000 + i*1000),
			"order_date": fmt.Sprintf("2024-01-%02d", (i%30)+1),
		})
	}
	m.data["orders"] = data
	return nil
}
