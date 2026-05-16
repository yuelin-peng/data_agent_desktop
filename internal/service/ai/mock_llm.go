package ai

// MockLLM provides deterministic responses for testing
type MockLLM struct {
	responses map[string]string
}

// NewMockLLM creates a new Mock LLM
func NewMockLLM() *MockLLM {
	return &MockLLM{
		responses: map[string]string{
			"Show total sales by region": `{"sql": "SELECT region, SUM(sales) as total_sales FROM orders GROUP BY region", "visualization": "bar", "title": "Total Sales by Region"}`,
			"What were total sales last month": `{"sql": "SELECT SUM(sales) as total_sales FROM orders WHERE order_date >= DATE_SUB(NOW(), INTERVAL 1 MONTH)", "visualization": "kpi", "title": "Total Sales Last Month"}`,
			"Show sales trend by region for the last quarter": `{"sql": "SELECT region, DATE_TRUNC('month', order_date) as month, SUM(sales) as total_sales FROM orders WHERE order_date >= DATE_SUB(NOW(), INTERVAL 3 MONTH) GROUP BY region, month ORDER BY month", "visualization": "line", "title": "Sales Trend by Region"}`,
		},
	}
}

// GenerateSQL generates SQL from natural language (mock implementation)
func (m *MockLLM) GenerateSQL(prompt string) (string, error) {
	// Simple matching for demo purposes
	for key, response := range m.responses {
		if containsIgnoreCase(prompt, key) {
			return response, nil
		}
	}
	
	// Default response
	return `{"sql": "SELECT * FROM orders LIMIT 100", "visualization": "table", "title": "Query Results"}`, nil
}

// SetResponse configures a mock response for a specific prompt
func (m *MockLLM) SetResponse(prompt, response string) {
	m.responses[prompt] = response
}

func containsIgnoreCase(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || containsSubstrIgnoreCase(s, substr))
}

func containsSubstrIgnoreCase(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if equalIgnoreCase(s[i:i+len(substr)], substr) {
			return true
		}
	}
	return false
}

func equalIgnoreCase(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		if a[i]|0x20 != b[i]|0x20 {
			return false
		}
	}
	return true
}
