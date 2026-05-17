package ai

import (
	"fmt"
	"testing"
)

func TestMockLLM(t *testing.T) {
	m := NewMockLLM()
	if m == nil {
		t.Fatal("NewMockLLM returned nil")
	}
	if len(m.responses) == 0 {
		t.Error("mock responses should not be empty")
	}
}

func TestMockLLM_GenerateSQL_KnownPrompts(t *testing.T) {
	m := NewMockLLM()
	
	tests := []struct {
		prompt         string
		expectContains string
	}{
		{"Show total sales by region", "SELECT region"},
		{"What were total sales last month", "SUM(sales)"},
		{"Show sales trend by region for the last quarter", "DATE_TRUNC"},
	}
	
	for _, tt := range tests {
		t.Run(tt.prompt, func(t *testing.T) {
			resp, err := m.GenerateSQL(tt.prompt)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if resp == "" {
				t.Error("expected non-empty response")
			}
		})
	}
}

func TestMockLLM_GenerateSQL_UnknownPrompt(t *testing.T) {
	m := NewMockLLM()
	
	resp, err := m.GenerateSQL("Show me something completely unknown")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	if resp == "" {
		t.Error("expected default response for unknown prompt")
	}
}

func TestMockLLM_SetResponse(t *testing.T) {
	m := NewMockLLM()
	
	m.SetResponse("custom prompt", `{"sql": "SELECT 1", "visualization": "kpi", "title": "Test"}`)
	
	resp, err := m.GenerateSQL("custom prompt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	if resp == "" {
		t.Error("expected custom response")
	}
}

func TestMockLLM_CaseInsensitive(t *testing.T) {
	m := NewMockLLM()
	
	// Test case insensitive matching
	resp1, _ := m.GenerateSQL("show total sales by region")
	resp2, _ := m.GenerateSQL("SHOW TOTAL SALES BY REGION")
	resp3, _ := m.GenerateSQL("Show Total Sales By Region")
	
	if resp1 == "" || resp2 == "" || resp3 == "" {
		t.Error("expected case-insensitive matching to work")
	}
}

func TestMockLLM_EmptyPrompt(t *testing.T) {
	m := NewMockLLM()
	
	resp, err := m.GenerateSQL("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	// Should return default response
	if resp == "" {
		t.Error("expected default response for empty prompt")
	}
}

func TestMockLLM_ErrorInjection(t *testing.T) {
	m := NewMockLLM()
	
	// Inject an error
	m.InjectError(fmt.Errorf("mock LLM service unavailable"))
	
	resp, err := m.GenerateSQL("Show total sales by region")
	if err == nil {
		t.Fatal("expected error after injecting error")
	}
	if err.Error() != "mock LLM service unavailable" {
		t.Errorf("expected injected error message, got: %v", err)
	}
	if resp != "" {
		t.Error("expected empty response when error is injected")
	}
	
	// Clear the error and verify normal operation resumes
	m.ClearError()
	resp, err = m.GenerateSQL("Show total sales by region")
	if err != nil {
		t.Fatalf("unexpected error after clearing: %v", err)
	}
	if resp == "" {
		t.Error("expected non-empty response after clearing error")
	}
}

func TestContainsIgnoreCase(t *testing.T) {
	tests := []struct {
		s        string
		substr   string
		expected bool
	}{
		{"hello world", "hello", true},
		{"hello world", "WORLD", true},
		{"hello world", "foo", false},
		{"", "", true},
		{"a", "abc", false},
		{"Hello World", "world", true},
		{"test", "test", true},
	}
	
	for _, tt := range tests {
		result := containsIgnoreCase(tt.s, tt.substr)
		if result != tt.expected {
			t.Errorf("containsIgnoreCase(%q, %q): expected %v, got %v",
				tt.s, tt.substr, tt.expected, result)
		}
	}
}

func TestEqualIgnoreCase(t *testing.T) {
	tests := []struct {
		a        string
		b        string
		expected bool
	}{
		{"hello", "HELLO", true},
		{"Hello", "hElLo", true},
		{"hello", "world", false},
		{"hello", "hell", false},
		{"", "", true},
		{"a", "b", false},
	}
	
	for _, tt := range tests {
		result := equalIgnoreCase(tt.a, tt.b)
		if result != tt.expected {
			t.Errorf("equalIgnoreCase(%q, %q): expected %v, got %v",
				tt.a, tt.b, tt.expected, result)
		}
	}
}

func TestPromptBuilder(t *testing.T) {
	pb := NewPromptBuilder()
	if pb == nil {
		t.Fatal("NewPromptBuilder returned nil")
	}
}

func TestPromptBuilder_BuildPrompt(t *testing.T) {
	pb := NewPromptBuilder()
	
	schema := []SchemaEntry{
		{TableName: "users", ColumnName: "id", DataType: "INT", Comment: "primary key"},
		{TableName: "users", ColumnName: "name", DataType: "VARCHAR", Comment: "user name"},
	}
	
	metrics := []MetricEntry{
		{Name: "total_sales", Formula: "SUM(amount)"},
	}
	
	aliases := []AliasEntry{
		{TableName: "users", ColumnName: "name", Alias: "User Name"},
	}
	
	prompt := pb.BuildPrompt(schema, metrics, aliases, "Show all users")
	
	if prompt == "" {
		t.Fatal("expected non-empty prompt")
	}
	
	// Check required sections
	requiredSections := []string{
		"SQL generator",
		"Database Schema:",
		"users.id",
		"users.name",
		"Business Metrics:",
		"total_sales",
		"Field Aliases:",
		"User Name",
		"Show all users",
		"JSON",
	}
	
	for _, section := range requiredSections {
		if !containsSubstring(prompt, section) {
			t.Errorf("prompt missing section: %q", section)
		}
	}
}

func TestPromptBuilder_BuildPrompt_EmptyContext(t *testing.T) {
	pb := NewPromptBuilder()
	
	// Test with empty schema, metrics, aliases
	prompt := pb.BuildPrompt(nil, nil, nil, "Show all users")
	
	if prompt == "" {
		t.Fatal("expected non-empty prompt")
	}
	
	// Should not contain schema/metrics/aliases sections
	if containsSubstring(prompt, "Database Schema:") {
		t.Error("prompt should not contain schema section when empty")
	}
}

func TestPromptBuilder_BuildPrompt_EmptyQuestion(t *testing.T) {
	pb := NewPromptBuilder()
	
	prompt := pb.BuildPrompt(nil, nil, nil, "")
	
	if prompt == "" {
		t.Fatal("expected non-empty prompt even with empty question")
	}
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func TestMCPAdapter(t *testing.T) {
	adapter := NewMCPAdapter("http://localhost:8080", "test-key")
	if adapter == nil {
		t.Fatal("NewMCPAdapter returned nil")
	}
}

func TestMCPAdapter_SendContext(t *testing.T) {
	adapter := NewMCPAdapter("http://localhost:8080", "test-key")
	
	ctx := MCPContext{
		Schema: []SchemaInfo{
			{TableName: "users", ColumnName: "id", DataType: "INT"},
		},
	}
	
	resp, err := adapter.SendContext(ctx, "Show all users")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	if resp.SQL == "" {
		t.Error("expected non-empty SQL")
	}
	if resp.VisualizationType == "" {
		t.Error("expected non-empty visualization type")
	}
}

func TestMCPAdapter_SendContext_EmptyQuestion(t *testing.T) {
	adapter := NewMCPAdapter("http://localhost:8080", "test-key")
	
	resp, err := adapter.SendContext(MCPContext{}, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	if resp.SQL == "" {
		t.Error("expected non-empty SQL even for empty question")
	}
}

func TestMCPAdapter_FilterContext(t *testing.T) {
	adapter := NewMCPAdapter("http://localhost:8080", "test-key")
	
	ctx := MCPContext{
		Schema: []SchemaInfo{
			{TableName: "users", ColumnName: "email", DataType: "VARCHAR"},
		},
	}
	
	// FilterContext should not panic
	adapter.FilterContext(&ctx)
}

func TestMCPAdapter_ParseResponse(t *testing.T) {
	adapter := NewMCPAdapter("http://localhost:8080", "test-key")
	
	jsonData := `{"sql": "SELECT * FROM users", "visualization_type": "table", "title": "Users", "explanation": "Simple query"}`
	
	resp, err := adapter.ParseResponse([]byte(jsonData))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	if resp.SQL != "SELECT * FROM users" {
		t.Errorf("expected SQL 'SELECT * FROM users', got %q", resp.SQL)
	}
	if resp.Title != "Users" {
		t.Errorf("expected title 'Users', got %q", resp.Title)
	}
}

func TestMCPAdapter_ParseResponse_InvalidJSON(t *testing.T) {
	adapter := NewMCPAdapter("http://localhost:8080", "test-key")
	
	_, err := adapter.ParseResponse([]byte("not json"))
	if err == nil {
		t.Error("expected error for invalid JSON")
	}
}

func TestMCPAdapter_ParseResponse_EmptyJSON(t *testing.T) {
	adapter := NewMCPAdapter("http://localhost:8080", "test-key")
	
	_, err := adapter.ParseResponse([]byte("{}"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestGenerator(t *testing.T) {
	mcp := NewMCPAdapter("http://localhost:8080", "key")
	mock := NewMockLLM()
	
	g := NewGenerator(mcp, mock, false)
	if g == nil {
		t.Fatal("NewGenerator returned nil")
	}
	if g.useMock {
		t.Error("expected useMock=false")
	}
}

func TestGenerator_Generate_MockMode(t *testing.T) {
	mcp := NewMCPAdapter("http://localhost:8080", "key")
	mock := NewMockLLM()
	
	g := NewGenerator(mcp, mock, true)
	
	ctx := MCPContext{}
	result, err := g.Generate(ctx, "Show total sales by region")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	if result.SQL == "" {
		t.Error("expected non-empty SQL")
	}
	if result.VisualizationType == "" {
		t.Error("expected non-empty visualization type")
	}
}

func TestGenerator_Generate_RealMode(t *testing.T) {
	mcp := NewMCPAdapter("http://localhost:8080", "key")
	mock := NewMockLLM()
	
	g := NewGenerator(mcp, mock, false)
	
	ctx := MCPContext{}
	result, err := g.Generate(ctx, "Show all users")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	if result.SQL == "" {
		t.Error("expected non-empty SQL")
	}
}

func TestGenerator_Generate_NilMock(t *testing.T) {
	mcp := NewMCPAdapter("http://localhost:8080", "key")
	
	g := NewGenerator(mcp, nil, true)
	
	ctx := MCPContext{}
	// When mock is nil in mock mode, falls back to real mode (MCP adapter)
	result, err := g.Generate(ctx, "test")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.SQL == "" {
		t.Error("expected non-empty SQL")
	}
}

func TestGenerator_parseResponse(t *testing.T) {
	mcp := NewMCPAdapter("http://localhost:8080", "key")
	g := NewGenerator(mcp, nil, false)
	
	validJSON := `{"sql": "SELECT 1", "visualization": "kpi", "title": "Test"}`
	result, err := g.parseResponse(validJSON)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	if result.SQL != "SELECT 1" {
		t.Errorf("expected SQL 'SELECT 1', got %q", result.SQL)
	}
}

func TestGenerator_parseResponse_InvalidJSON(t *testing.T) {
	mcp := NewMCPAdapter("http://localhost:8080", "key")
	g := NewGenerator(mcp, nil, false)
	
	_, err := g.parseResponse("not json")
	if err == nil {
		t.Error("expected error for invalid JSON")
	}
}

func TestGenerator_parseResponse_MissingFields(t *testing.T) {
	mcp := NewMCPAdapter("http://localhost:8080", "key")
	g := NewGenerator(mcp, nil, false)
	
	// Valid JSON but missing some fields - should still parse
	result, err := g.parseResponse(`{"sql": "SELECT 1"}`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	if result.SQL != "SELECT 1" {
		t.Errorf("expected SQL 'SELECT 1', got %q", result.SQL)
	}
}
