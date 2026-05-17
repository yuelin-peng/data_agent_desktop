package contract

import (
	"testing"

	"github.com/dataagent/desktop/internal/app"
	"github.com/dataagent/desktop/internal/model"
)

func TestConnectionBindings(t *testing.T) {
	a := app.NewApp()

	// Test ConnectionList (returns ErrNotFound when empty)
	connections, err := a.ConnectionList()
	if err == nil {
		t.Error("ConnectionList should return error for empty state")
	}
	if connections != nil {
		t.Errorf("Expected nil connections, got %v", connections)
	}

	// Test ConnectionCreate
	profile := model.ConnectionProfileDTO{
		Name:     "Test",
		DbType:   "mysql",
		Host:     "localhost",
		Port:     3306,
		Username: "user",
		Password: "pass",
	}
	created, err := a.ConnectionCreate(profile)
	if err != nil {
		t.Errorf("ConnectionCreate failed: %v", err)
	}
	if created.Name != profile.Name {
		t.Errorf("Expected name %s, got %s", profile.Name, created.Name)
	}

	// Test ConnectionTest
	result, err := a.ConnectionTest(profile)
	if err != nil {
		t.Errorf("ConnectionTest failed: %v", err)
	}
	if !result.Success {
		t.Error("Expected connection test to succeed")
	}

	// Test ConnectionDelete
	if err := a.ConnectionDelete("test-id"); err != nil {
		t.Errorf("ConnectionDelete failed: %v", err)
	}

	// Test ConnectionGetSchema
	schema, err := a.ConnectionGetSchema("test-id")
	if err != nil {
		t.Errorf("ConnectionGetSchema failed: %v", err)
	}
	if schema == nil {
		t.Error("Expected non-nil schema")
	}
}

func TestConnectionBindings_EmptyProfile(t *testing.T) {
	a := app.NewApp()

	// Test with empty profile
	profile := model.ConnectionProfileDTO{}
	created, err := a.ConnectionCreate(profile)
	if err != nil {
		t.Errorf("ConnectionCreate with empty profile failed: %v", err)
	}
	if created.Name != "" {
		t.Errorf("Expected empty name, got %q", created.Name)
	}
}

func TestQueryBindings(t *testing.T) {
	a := app.NewApp()

	// Test QueryExecute
	req := model.QueryRequestDTO{
		ConnectionID:      "test-conn",
		NaturalLanguage:   "Show total sales",
		VisualizationType: "kpi",
	}
	result, err := a.QueryExecute(req)
	if err != nil {
		t.Errorf("QueryExecute failed: %v", err)
	}
	if result.SessionID == "" {
		t.Error("Expected non-empty session ID")
	}
	if result.VisualizationType != "kpi" {
		t.Errorf("Expected visualization type 'kpi', got %q", result.VisualizationType)
	}

	// Test QueryReExecute
	reResult, err := a.QueryReExecute("test-session")
	if err != nil {
		t.Errorf("QueryReExecute failed: %v", err)
	}
	if reResult.SessionID == "" {
		t.Error("Expected non-empty session ID on re-execute")
	}

	// Test QueryHistoryList
	history, err := a.QueryHistoryList("test-conn", 10)
	if err != nil {
		t.Errorf("QueryHistoryList failed: %v", err)
	}
	if history == nil {
		t.Error("Expected non-nil history")
	}
}

func TestQueryBindings_EmptyRequest(t *testing.T) {
	a := app.NewApp()

	req := model.QueryRequestDTO{}
	result, err := a.QueryExecute(req)
	if err != nil {
		t.Errorf("QueryExecute with empty request failed: %v", err)
	}
	if result.SessionID == "" {
		t.Error("Expected non-empty result for empty request")
	}
}

func TestDashboardBindings(t *testing.T) {
	a := app.NewApp()

	// Test DashboardList
	list, err := a.DashboardList()
	if err != nil {
		t.Errorf("DashboardList failed: %v", err)
	}
	if list == nil {
		t.Error("Expected non-nil list")
	}

	// Test DashboardCreate
	created, err := a.DashboardCreate("Test Dashboard", "Test Description")
	if err != nil {
		t.Errorf("DashboardCreate failed: %v", err)
	}
	if created.Name != "Test Dashboard" {
		t.Errorf("Expected name 'Test Dashboard', got %q", created.Name)
	}
	if created.Description != "Test Description" {
		t.Errorf("Expected description 'Test Description', got %q", created.Description)
	}

	// Test DashboardGet
	got, err := a.DashboardGet("test-id")
	if err != nil {
		t.Errorf("DashboardGet failed: %v", err)
	}
	if got.Name != "" && got.Name != "Test Dashboard" {
		t.Errorf("Unexpected dashboard name: %q", got.Name)
	}

	// Test DashboardUpdate
	dashboard := model.DashboardDTO{
		ID:          "test-id",
		Name:        "Updated",
		Description: "Updated Desc",
	}
	updated, err := a.DashboardUpdate(dashboard)
	if err != nil {
		t.Errorf("DashboardUpdate failed: %v", err)
	}
	if updated.Name != "Updated" {
		t.Errorf("Expected updated name 'Updated', got %q", updated.Name)
	}

	// Test DashboardDelete
	if err := a.DashboardDelete("test-id"); err != nil {
		t.Errorf("DashboardDelete failed: %v", err)
	}

	// Test DashboardAddWidget
	widget := model.WidgetDTO{
		ID:             "widget-1",
		QuerySessionID: "query-1",
		WidgetType:     "kpi",
		Title:          "Total Sales",
	}
	_, err = a.DashboardAddWidget("dash-1", widget)
	if err != nil {
		t.Errorf("DashboardAddWidget failed: %v", err)
	}

	// Test DashboardRemoveWidget
	_, err = a.DashboardRemoveWidget("dash-1", "widget-1")
	if err != nil {
		t.Errorf("DashboardRemoveWidget failed: %v", err)
	}
}

func TestDashboardBindings_EmptyDashboard(t *testing.T) {
	a := app.NewApp()

	created, err := a.DashboardCreate("", "")
	if err != nil {
		t.Errorf("DashboardCreate with empty values failed: %v", err)
	}
	if created.Name != "" {
		t.Errorf("Expected empty name, got %q", created.Name)
	}
}

func TestKnowledgeBindings(t *testing.T) {
	a := app.NewApp()

	// Test MetricList
	metrics, err := a.MetricList("test-conn")
	if err != nil {
		t.Errorf("MetricList failed: %v", err)
	}
	if metrics == nil {
		t.Error("Expected non-nil metrics")
	}

	// Test MetricCreate
	metric := model.BusinessMetricDTO{Name: "Revenue", Formula: "price * quantity"}
	createdMetric, err := a.MetricCreate(metric)
	if err != nil {
		t.Errorf("MetricCreate failed: %v", err)
	}
	if createdMetric.Name != "Revenue" {
		t.Errorf("Expected metric name 'Revenue', got %q", createdMetric.Name)
	}

	// Test MetricDelete
	if err := a.MetricDelete("test-id"); err != nil {
		t.Errorf("MetricDelete failed: %v", err)
	}

	// Test AliasList
	aliases, err := a.AliasList("test-conn")
	if err != nil {
		t.Errorf("AliasList failed: %v", err)
	}
	if aliases == nil {
		t.Error("Expected non-nil aliases")
	}

	// Test AliasCreate
	alias := model.FieldAliasDTO{TableName: "users", ColumnName: "email", Alias: "Email"}
	createdAlias, err := a.AliasCreate(alias)
	if err != nil {
		t.Errorf("AliasCreate failed: %v", err)
	}
	if createdAlias.Alias != "Email" {
		t.Errorf("Expected alias 'Email', got %q", createdAlias.Alias)
	}

	// Test AliasDelete
	if err := a.AliasDelete("test-id"); err != nil {
		t.Errorf("AliasDelete failed: %v", err)
	}

	// Test KnowledgeDocumentUpload
	uploaded, err := a.KnowledgeDocumentUpload("test.pdf", "test content")
	if err != nil {
		t.Errorf("KnowledgeDocumentUpload failed: %v", err)
	}
	if uploaded.Filename != "test.pdf" {
		t.Errorf("Expected filename 'test.pdf', got %q", uploaded.Filename)
	}

	// Test KnowledgeDocumentList
	docs, err := a.KnowledgeDocumentList()
	if err != nil {
		t.Errorf("KnowledgeDocumentList failed: %v", err)
	}
	if docs == nil {
		t.Error("Expected non-nil docs")
	}

	// Test KnowledgeDocumentDelete
	if err := a.KnowledgeDocumentDelete("test-id"); err != nil {
		t.Errorf("KnowledgeDocumentDelete failed: %v", err)
	}
}

func TestKnowledgeBindings_EmptyContent(t *testing.T) {
	a := app.NewApp()

	uploaded, err := a.KnowledgeDocumentUpload("empty.pdf", "")
	if err != nil {
		t.Errorf("KnowledgeDocumentUpload with empty content failed: %v", err)
	}
	if uploaded.Filename != "empty.pdf" {
		t.Errorf("Expected filename 'empty.pdf', got %q", uploaded.Filename)
	}
}

func TestSystemBindings(t *testing.T) {
	a := app.NewApp()

	// Test SystemStatus
	status, err := a.SystemStatus()
	if err != nil {
		t.Errorf("SystemStatus failed: %v", err)
	}
	if status.Version == "" {
		t.Error("Expected version to be set")
	}
	if status.Platform == "" {
		t.Error("Expected platform to be set")
	}

	// Test SystemGetConfig
	val, err := a.SystemGetConfig("theme")
	if err != nil {
		t.Errorf("SystemGetConfig failed: %v", err)
	}
	if val != "" {
		t.Errorf("Expected empty value for unset config, got %q", val)
	}

	// Test SystemSetConfig
	if err := a.SystemSetConfig("theme", "dark"); err != nil {
		t.Errorf("SystemSetConfig failed: %v", err)
	}

	// Test SystemPurgeCache
	if err := a.SystemPurgeCache("test-conn"); err != nil {
		t.Errorf("SystemPurgeCache failed: %v", err)
	}
}

func TestExportBindings(t *testing.T) {
	a := app.NewApp()

	// Test ExportChartAsImage
	result, err := a.ExportChartAsImage("session-1", "png")
	if err != nil {
		t.Errorf("ExportChartAsImage failed: %v", err)
	}
	if result.FilePath == "" {
		t.Error("Expected non-empty file path")
	}

	// Test ExportDashboardAsPDF
	pdfResult, err := a.ExportDashboardAsPDF("dash-1")
	if err != nil {
		t.Errorf("ExportDashboardAsPDF failed: %v", err)
	}
	if pdfResult.FilePath == "" {
		t.Error("Expected non-empty PDF file path")
	}
}

func TestAppLifecycle(t *testing.T) {
	a := app.NewApp()

	// Test SetContext
	a.SetContext(nil)

	// Test EventPublisher methods don't panic
	a.PublishQueryProgress("session-1", "running")
	a.PublishDashboardAutoSaved("dash-1")
	a.PublishStorageQuotaWarning(75.5)
}
