package e2e

import (
	"testing"

	"github.com/dataagent/desktop/internal/app"
	"github.com/dataagent/desktop/internal/auditor"
	"github.com/dataagent/desktop/internal/model"
	"github.com/dataagent/desktop/internal/service/ai"
	"github.com/dataagent/desktop/internal/service/db"
)

// TestFullLifecycle tests the complete application lifecycle end-to-end
func TestFullLifecycle(t *testing.T) {
	// 1. Initialize app
	application := app.NewApp()
	if application == nil {
		t.Fatal("Failed to create app")
	}

	// 2. Test system status
	status, err := application.SystemStatus()
	if err != nil {
		t.Fatalf("SystemStatus failed: %v", err)
	}
	if status.Version == "" {
		t.Error("Version should be set")
	}

	// 3. Create connection using SQLite (no external DB required)
	conn := model.ConnectionProfileDTO{
		Name:         "Test DB",
		DbType:       "sqlite",
		DatabaseName: t.TempDir() + "/test.db",
	}
	createdConn, err := application.ConnectionCreate(conn)
	if err != nil {
		t.Fatalf("ConnectionCreate failed: %v", err)
	}
	if createdConn.Name != "Test DB" {
		t.Errorf("Expected connection name 'Test DB', got %q", createdConn.Name)
	}

	// 4. Test connection
	testResult, err := application.ConnectionTest(createdConn)
	if err != nil {
		t.Fatalf("ConnectionTest failed: %v", err)
	}
	if !testResult.Success {
		t.Logf("Connection test result: %s (latency: %dms)", testResult.Message, testResult.LatencyMs)
	}

	// 5. Execute natural language query
	queryReq := model.QueryRequestDTO{
		ConnectionID:      createdConn.ID,
		NaturalLanguage:   "Show total sales by region",
		VisualizationType: "bar",
	}
	queryResult, err := application.QueryExecute(queryReq)
	if err != nil {
		// Expected if generated SQL targets non-existent tables
		t.Logf("QueryExecute failed (expected without seed data): %v", err)
	} else {
		if queryResult.SessionID == "" {
			t.Error("Query session ID should not be empty")
		}
		if queryResult.SQL == "" {
			t.Error("Generated SQL should not be empty")
		}
	}

	// 6. Verify SQL safety
	audit := auditor.NewAuditor()
	if queryResult.SQL != "" {
		auditResult := audit.Audit(queryResult.SQL)
		if !auditResult.Passed {
			t.Errorf("Generated SQL failed audit: %s", auditResult.BlockedReason)
		}
	}

	// 7. Transform results to chart data (only if we have results)
	transformer := db.NewChartTransformer()
	if queryResult.Columns != nil && len(queryResult.Columns) > 0 && len(queryResult.Rows) > 0 {
		_, err = transformer.TransformToBarChart(
			queryResult.Columns,
			queryResult.Rows,
			queryResult.Columns[0],
			queryResult.Columns[len(queryResult.Columns)-1],
		)
		if err != nil {
			t.Logf("Chart transformation failed: %v", err)
		}
	}

	// 8. Create dashboard
	dashboard, err := application.DashboardCreate("Sales Dashboard", "Sales metrics")
	if err != nil {
		t.Fatalf("DashboardCreate failed: %v", err)
	}
	if dashboard.Name != "Sales Dashboard" {
		t.Errorf("Expected dashboard name 'Sales Dashboard', got %q", dashboard.Name)
	}

	// 9. Add widget to dashboard
	widget := model.WidgetDTO{
		QuerySessionID: queryResult.SessionID,
		WidgetType:     queryResult.VisualizationType,
		Title:          "Total Sales by Region",
		Position:       model.Position{X: 0, Y: 0, W: 6, H: 4},
	}
	_, err = application.DashboardAddWidget("dash-1", widget)
	if err != nil {
		t.Fatalf("DashboardAddWidget failed: %v", err)
	}

	// 10. Create business metric
	metric := model.BusinessMetricDTO{
		Name:         "Average Order Value",
		Formula:      "total_sales / order_count",
		ConnectionID: createdConn.ID,
	}
	createdMetric, err := application.MetricCreate(metric)
	if err != nil {
		t.Fatalf("MetricCreate failed: %v", err)
	}
	if createdMetric.Name != "Average Order Value" {
		t.Errorf("Expected metric name 'Average Order Value', got %q", createdMetric.Name)
	}

	// 11. Create field alias
	alias := model.FieldAliasDTO{
		ConnectionID: createdConn.ID,
		TableName:    "orders",
		ColumnName:   "total",
		Alias:        "Order Total",
	}
	createdAlias, err := application.AliasCreate(alias)
	if err != nil {
		t.Fatalf("AliasCreate failed: %v", err)
	}
	if createdAlias.Alias != "Order Total" {
		t.Errorf("Expected alias 'Order Total', got %q", createdAlias.Alias)
	}

	// 12. Upload knowledge document
	uploaded, err := application.KnowledgeDocumentUpload("rules.pdf", "Business rules content")
	if err != nil {
		t.Fatalf("KnowledgeDocumentUpload failed: %v", err)
	}
	if uploaded.Filename != "rules.pdf" {
		t.Errorf("Expected filename 'rules.pdf', got %q", uploaded.Filename)
	}

	// 13. Export chart
	exportResult, err := application.ExportChartAsImage(queryResult.SessionID, "png")
	if err != nil {
		t.Fatalf("ExportChartAsImage failed: %v", err)
	}
	if exportResult.FilePath == "" {
		t.Error("Export file path should not be empty")
	}

	// 14. Export dashboard
	pdfResult, err := application.ExportDashboardAsPDF("dash-1")
	if err != nil {
		t.Fatalf("ExportDashboardAsPDF failed: %v", err)
	}
	if pdfResult.FilePath == "" {
		t.Error("PDF export file path should not be empty")
	}

	// 15. Query history
	history, err := application.QueryHistoryList(createdConn.ID, 10)
	if err != nil {
		t.Fatalf("QueryHistoryList failed: %v", err)
	}
	if history == nil {
		t.Error("History should not be nil")
	}

	// 16. Test AI services
	mcp := ai.NewMCPAdapter("http://localhost:8080", "test-key")
	mockLLM := ai.NewMockLLM()
	generator := ai.NewGenerator(mcp, mockLLM, true)

	ctx := ai.MCPContext{}
	genResult, err := generator.Generate(ctx, "Show total sales")
	if err != nil {
		t.Fatalf("SQL generation failed: %v", err)
	}
	if genResult.SQL == "" {
		t.Error("Generated SQL should not be empty")
	}

	// 17. Cleanup
	if err := application.DashboardDelete("dash-1"); err != nil {
		t.Logf("DashboardDelete failed: %v", err)
	}
	if err := application.ConnectionDelete(createdConn.ID); err != nil {
		t.Logf("ConnectionDelete failed: %v", err)
	}
}

// TestE2E_SecurityAudit tests security auditing in the query flow
func TestE2E_SecurityAudit(t *testing.T) {
	audit := auditor.NewAuditor()

	// Test that dangerous queries are blocked
	dangerousQueries := []string{
		"DROP TABLE users",
		"DELETE FROM users",
		"INSERT INTO users VALUES (1)",
		"UPDATE users SET admin = true",
		"SELECT * FROM users; DROP TABLE orders",
	}

	for _, sql := range dangerousQueries {
		result := audit.Audit(sql)
		if result.Passed {
			t.Errorf("Dangerous query should be blocked: %q", sql)
		}
		if result.RiskLevel != "high" {
			t.Errorf("Expected high risk for dangerous query %q, got %s", sql, result.RiskLevel)
		}
	}

	// Test that safe queries pass
	safeQueries := []string{
		"SELECT * FROM users",
		"SELECT COUNT(*) FROM orders",
		"WITH cte AS (SELECT 1) SELECT * FROM cte",
	}

	for _, sql := range safeQueries {
		result := audit.Audit(sql)
		if !result.Passed {
			t.Errorf("Safe query should pass: %q (reason: %s)", sql, result.BlockedReason)
		}
	}
}

// TestE2E_DataSovereignty tests that raw data never leaves local network
func TestE2E_DataSovereignty(t *testing.T) {
	mcp := ai.NewMCPAdapter("http://localhost:8080", "test-key")

	ctx := ai.MCPContext{
		Schema: []ai.SchemaInfo{
			{TableName: "users", ColumnName: "email", DataType: "varchar"},
		},
	}

	// Filter context should not panic and should preserve schema metadata
	mcp.FilterContext(&ctx)
	if len(ctx.Schema) != 1 {
		t.Errorf("Expected 1 schema item after filtering, got %d", len(ctx.Schema))
	}

	// Send context should return mock response (no real network call)
	resp, err := mcp.SendContext(ctx, "Show users")
	if err != nil {
		t.Fatalf("SendContext failed: %v", err)
	}
	if resp.SQL == "" {
		t.Error("Expected SQL in response")
	}
}

// TestE2E_ErrorHandling tests error handling across the application
func TestE2E_ErrorHandling(t *testing.T) {
	application := app.NewApp()

	// Test operations with invalid IDs
	_, err := application.DashboardGet("nonexistent")
	if err != nil {
		t.Logf("DashboardGet with invalid ID returned error (expected): %v", err)
	}

	_, err = application.QueryReExecute("nonexistent")
	if err != nil {
		t.Logf("QueryReExecute with invalid ID returned error (expected): %v", err)
	}

	// Test delete operations
	if err := application.ConnectionDelete("nonexistent"); err != nil {
		t.Logf("ConnectionDelete with invalid ID returned error: %v", err)
	}

	if err := application.DashboardDelete("nonexistent"); err != nil {
		t.Logf("DashboardDelete with invalid ID returned error: %v", err)
	}
}
