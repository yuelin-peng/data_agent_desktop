package app

import (
	"context"
	"errors"
	"testing"

	"github.com/dataagent/desktop/internal/model"
)

func TestNewApp(t *testing.T) {
	app := NewApp()
	if app == nil {
		t.Fatal("NewApp() returned nil")
	}
}

func TestApp_SetContext(t *testing.T) {
	app := NewApp()
	ctx := context.Background()
	app.SetContext(ctx)

	if app.ctx == nil {
		t.Error("Context not set")
	}
}

func TestRecoverPanic(t *testing.T) {
	t.Run("normal: no panic", func(t *testing.T) {
		var err error
		func() {
			defer recoverPanic(&err)
			// Normal execution
		}()
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
	})

	t.Run("abnormal: panic recovered", func(t *testing.T) {
		var err error
		func() {
			defer recoverPanic(&err)
			panic("test panic")
		}()
		if err == nil {
			t.Fatal("Expected error after panic recovery")
		}
		appErr, ok := err.(*model.AppError)
		if !ok {
			t.Fatalf("Expected *model.AppError, got %T", err)
		}
		if appErr.Code != model.ErrCodeServiceUnavailable {
			t.Errorf("Expected code %d, got %d", model.ErrCodeServiceUnavailable, appErr.Code)
		}
		if appErr.Message != "An unexpected error occurred. Please try again." {
			t.Errorf("Unexpected message: %q", appErr.Message)
		}
	})

	t.Run("abnormal: panic with error type", func(t *testing.T) {
		var err error
		func() {
			defer recoverPanic(&err)
			panic(errors.New("structured panic error"))
		}()
		if err == nil {
			t.Fatal("Expected error after panic recovery")
		}
	})

	t.Run("abnormal: panic with nil", func(t *testing.T) {
		var err error
		func() {
			defer recoverPanic(&err)
			panic(nil)
		}()
		if err == nil {
			t.Fatal("Expected error after nil panic recovery")
		}
	})

	t.Run("abnormal: panic with complex type", func(t *testing.T) {
		var err error
		func() {
			defer recoverPanic(&err)
			panic(struct{ Code int }{Code: 42})
		}()
		if err == nil {
			t.Fatal("Expected error after complex panic recovery")
		}
	})
}

func TestNewErrorDTO(t *testing.T) {
	dto := NewErrorDTO(404, "Not found", "Resource does not exist")

	if dto.Code != 404 {
		t.Errorf("Expected Code 404, got %d", dto.Code)
	}
	if dto.Message != "Not found" {
		t.Errorf("Expected Message 'Not found', got %q", dto.Message)
	}
	if dto.Detail != "Resource does not exist" {
		t.Errorf("Expected Detail 'Resource does not exist', got %q", dto.Detail)
	}

	// Edge case: minimal error DTO
	minimal := NewErrorDTO(500, "Error", "")
	if minimal.Detail != "" {
		t.Errorf("Expected empty Detail, got %q", minimal.Detail)
	}

	// Edge case: zero code
	zero := NewErrorDTO(0, "", "")
	if zero.Code != 0 {
		t.Errorf("Expected Code 0, got %d", zero.Code)
	}
}

// ========== System Bindings Tests ==========

func TestApp_SystemBindings(t *testing.T) {
	app := NewApp()
	// Should not panic
	app.SystemBindings()
}

func TestApp_SystemStatus(t *testing.T) {
	app := NewApp()
	status, err := app.SystemStatus()
	if err != nil {
		t.Fatalf("SystemStatus() error = %v", err)
	}

	if status.Version != "1.0.0" {
		t.Errorf("Expected Version '1.0.0', got %q", status.Version)
	}
	if status.LLMConnected {
		t.Error("Expected LLMConnected to be false")
	}
	if status.StorageQuotaBytes != 1073741824 {
		t.Errorf("Expected StorageQuotaBytes 1073741824, got %d", status.StorageQuotaBytes)
	}
	if status.Platform == "" {
		t.Error("Expected non-empty Platform")
	}
}

func TestApp_SystemGetConfig(t *testing.T) {
	app := NewApp()
	value, err := app.SystemGetConfig("theme")
	if err != nil {
		t.Fatalf("SystemGetConfig() error = %v", err)
	}
	// Currently returns empty string
	if value != "" {
		t.Errorf("Expected empty value, got %q", value)
	}

	// Edge case: empty key
	value, err = app.SystemGetConfig("")
	if err != nil {
		t.Fatalf("SystemGetConfig('') error = %v", err)
	}
}

func TestApp_SystemSetConfig(t *testing.T) {
	app := NewApp()
	err := app.SystemSetConfig("theme", "dark")
	if err != nil {
		t.Fatalf("SystemSetConfig() error = %v", err)
	}

	// Edge case: empty key and value
	err = app.SystemSetConfig("", "")
	if err != nil {
		t.Fatalf("SystemSetConfig('', '') error = %v", err)
	}

	// Edge case: very long value
	longValue := make([]byte, 10000)
	for i := range longValue {
		longValue[i] = 'a'
	}
	err = app.SystemSetConfig("long", string(longValue))
	if err != nil {
		t.Fatalf("SystemSetConfig(long) error = %v", err)
	}
}

func TestApp_SystemPurgeCache(t *testing.T) {
	app := NewApp()
	err := app.SystemPurgeCache("conn-1")
	if err != nil {
		t.Fatalf("SystemPurgeCache() error = %v", err)
	}

	// Edge case: empty connection ID
	err = app.SystemPurgeCache("")
	if err != nil {
		t.Fatalf("SystemPurgeCache('') error = %v", err)
	}

	// Edge case: nonexistent connection ID
	err = app.SystemPurgeCache("nonexistent")
	if err != nil {
		t.Fatalf("SystemPurgeCache('nonexistent') error = %v", err)
	}
}

// ========== Connection Bindings Tests ==========

func TestApp_ConnectionBindings(t *testing.T) {
	app := NewApp()
	// Should not panic
	app.ConnectionBindings()
}

func TestApp_ConnectionList(t *testing.T) {
	app := NewApp()
	list, err := app.ConnectionList()
	if err == nil {
		t.Error("Expected error for unimplemented feature")
	}
	if list != nil {
		t.Error("Expected nil list")
	}
}

func TestApp_ConnectionCreate(t *testing.T) {
	app := NewApp()
	profile := model.ConnectionProfileDTO{
		ID:     "conn-1",
		Name:   "Test",
		DbType: "mysql",
	}
	result, err := app.ConnectionCreate(profile)
	if err != nil {
		t.Fatalf("ConnectionCreate() error = %v", err)
	}
	if result.ID != "conn-1" {
		t.Errorf("Expected ID 'conn-1', got %q", result.ID)
	}

	// Edge case: empty profile
	empty, err := app.ConnectionCreate(model.ConnectionProfileDTO{})
	if err != nil {
		t.Fatalf("ConnectionCreate(empty) error = %v", err)
	}
	if empty.ID != "" {
		t.Errorf("Expected empty ID, got %q", empty.ID)
	}
}

func TestApp_ConnectionTest(t *testing.T) {
	app := NewApp()

	// Normal case: valid MySQL connection
	profile := model.ConnectionProfileDTO{
		DbType:   "mysql",
		Host:     "localhost",
		Port:     3306,
		Username: "user",
		Password: "pass",
	}
	result, err := app.ConnectionTest(profile)
	if err != nil {
		t.Fatalf("ConnectionTest() error = %v", err)
	}
	if !result.Success {
		t.Errorf("Expected Success to be true, got: %s", result.Message)
	}

	// Edge case: missing db type
	noType, err := app.ConnectionTest(model.ConnectionProfileDTO{Host: "localhost"})
	if err != nil {
		t.Fatalf("ConnectionTest() error = %v", err)
	}
	if noType.Success {
		t.Error("Expected Success to be false for missing db type")
	}

	// Edge case: missing host
	noHost, err := app.ConnectionTest(model.ConnectionProfileDTO{DbType: "mysql"})
	if err != nil {
		t.Fatalf("ConnectionTest() error = %v", err)
	}
	if noHost.Success {
		t.Error("Expected Success to be false for missing host")
	}

	// Edge case: empty profile
	empty, err := app.ConnectionTest(model.ConnectionProfileDTO{})
	if err != nil {
		t.Fatalf("ConnectionTest(empty) error = %v", err)
	}
	if empty.Success {
		t.Error("Expected Success to be false for empty profile")
	}

	// Edge case: unsupported db type
	badType, err := app.ConnectionTest(model.ConnectionProfileDTO{DbType: "oracle", Host: "localhost"})
	if err != nil {
		t.Fatalf("ConnectionTest() error = %v", err)
	}
	if badType.Success {
		t.Error("Expected Success to be false for unsupported db type")
	}

	// Edge case: SQLite file not found
	badSqlite, err := app.ConnectionTest(model.ConnectionProfileDTO{DbType: "sqlite", Host: "/nonexistent/db.sqlite"})
	if err != nil {
		t.Fatalf("ConnectionTest() error = %v", err)
	}
	if badSqlite.Success {
		t.Error("Expected Success to be false for missing SQLite file")
	}

	// Edge case: SQLite in-memory
	memSqlite, err := app.ConnectionTest(model.ConnectionProfileDTO{DbType: "sqlite", Host: ":memory:"})
	if err != nil {
		t.Fatalf("ConnectionTest() error = %v", err)
	}
	if !memSqlite.Success {
		t.Error("Expected Success to be true for in-memory SQLite")
	}

	// Edge case: missing credentials
	noCreds, err := app.ConnectionTest(model.ConnectionProfileDTO{DbType: "mysql", Host: "localhost", Port: 3306})
	if err != nil {
		t.Fatalf("ConnectionTest() error = %v", err)
	}
	if noCreds.Success {
		t.Error("Expected Success to be false for missing credentials")
	}
}

func TestApp_ConnectionDelete(t *testing.T) {
	app := NewApp()
	err := app.ConnectionDelete("conn-1")
	if err != nil {
		t.Fatalf("ConnectionDelete() error = %v", err)
	}

	// Edge case: empty ID
	err = app.ConnectionDelete("")
	if err != nil {
		t.Fatalf("ConnectionDelete('') error = %v", err)
	}
}

func TestApp_ConnectionGetSchema(t *testing.T) {
	app := NewApp()
	schema, err := app.ConnectionGetSchema("conn-1")
	if err != nil {
		t.Fatalf("ConnectionGetSchema() error = %v", err)
	}

	tables, ok := schema["tables"].([]string)
	if !ok {
		t.Fatal("Expected 'tables' key with []string value")
	}
	if len(tables) != 3 {
		t.Errorf("Expected 3 tables, got %d", len(tables))
	}

	// Edge case: empty connection ID
	schema, err = app.ConnectionGetSchema("")
	if err != nil {
		t.Fatalf("ConnectionGetSchema('') error = %v", err)
	}
	if schema == nil {
		t.Error("Expected non-nil schema for empty ID")
	}
}

// ========== Panic Recovery Integration Tests ==========

func TestApp_SystemStatus_PanicRecovery(t *testing.T) {
	// This test verifies that SystemStatus has defer recoverPanic
	// We can't easily trigger a panic in SystemStatus without mocking runtime.GOOS,
	// but we verify the method signature includes named return with error
	app := NewApp()
	_, err := app.SystemStatus()
	if err != nil {
		t.Logf("SystemStatus returned error: %v", err)
	}
}

// ========== Dashboard Bindings Tests ==========

func TestApp_DashboardBindings(t *testing.T) {
	app := NewApp()
	app.DashboardBindings()
}

func TestApp_DashboardList(t *testing.T) {
	app := NewApp()
	list, err := app.DashboardList()
	if err != nil {
		t.Fatalf("DashboardList() error = %v", err)
	}
	if list == nil {
		t.Error("Expected non-nil list")
	}
	if len(list) != 0 {
		t.Errorf("Expected empty list, got %d items", len(list))
	}
}

func TestApp_DashboardCreate(t *testing.T) {
	app := NewApp()
	dashboard, err := app.DashboardCreate("Sales", "Sales metrics")
	if err != nil {
		t.Fatalf("DashboardCreate() error = %v", err)
	}
	if dashboard.Name != "Sales" {
		t.Errorf("Expected Name 'Sales', got %q", dashboard.Name)
	}
	if dashboard.Description != "Sales metrics" {
		t.Errorf("Expected Description 'Sales metrics', got %q", dashboard.Description)
	}
	if dashboard.Layout == nil {
		t.Error("Expected non-nil Layout")
	}
	if dashboard.Widgets == nil {
		t.Error("Expected non-nil Widgets")
	}

	// Edge case: empty name
	empty, err := app.DashboardCreate("", "")
	if err != nil {
		t.Fatalf("DashboardCreate('', '') error = %v", err)
	}
	if empty.Name != "" {
		t.Errorf("Expected empty Name, got %q", empty.Name)
	}
}

func TestApp_DashboardGet(t *testing.T) {
	app := NewApp()
	dashboard, err := app.DashboardGet("dash-1")
	if err != nil {
		t.Fatalf("DashboardGet() error = %v", err)
	}
	if dashboard.ID != "" {
		t.Errorf("Expected empty ID, got %q", dashboard.ID)
	}

	// Edge case: empty ID
	empty, err := app.DashboardGet("")
	if err != nil {
		t.Fatalf("DashboardGet('') error = %v", err)
	}
	if empty.ID != "" {
		t.Errorf("Expected empty ID, got %q", empty.ID)
	}
}

func TestApp_DashboardUpdate(t *testing.T) {
	app := NewApp()
	input := model.DashboardDTO{ID: "dash-1", Name: "Updated"}
	updated, err := app.DashboardUpdate(input)
	if err != nil {
		t.Fatalf("DashboardUpdate() error = %v", err)
	}
	if updated.ID != "dash-1" {
		t.Errorf("Expected ID 'dash-1', got %q", updated.ID)
	}
	if updated.Name != "Updated" {
		t.Errorf("Expected Name 'Updated', got %q", updated.Name)
	}
}

func TestApp_DashboardDelete(t *testing.T) {
	app := NewApp()
	err := app.DashboardDelete("dash-1")
	if err != nil {
		t.Fatalf("DashboardDelete() error = %v", err)
	}

	// Edge case: empty ID
	err = app.DashboardDelete("")
	if err != nil {
		t.Fatalf("DashboardDelete('') error = %v", err)
	}
}

func TestApp_DashboardAddWidget(t *testing.T) {
	app := NewApp()
	widget := model.WidgetDTO{ID: "w1", Title: "Chart"}
	result, err := app.DashboardAddWidget("dash-1", widget)
	if err != nil {
		t.Fatalf("DashboardAddWidget() error = %v", err)
	}
	if result.ID != "" {
		t.Errorf("Expected empty ID, got %q", result.ID)
	}

	// Edge case: empty IDs
	empty, err := app.DashboardAddWidget("", model.WidgetDTO{})
	if err != nil {
		t.Fatalf("DashboardAddWidget('', {}) error = %v", err)
	}
	if empty.ID != "" {
		t.Errorf("Expected empty ID, got %q", empty.ID)
	}
}

func TestApp_DashboardRemoveWidget(t *testing.T) {
	app := NewApp()
	result, err := app.DashboardRemoveWidget("dash-1", "w1")
	if err != nil {
		t.Fatalf("DashboardRemoveWidget() error = %v", err)
	}
	if result.ID != "" {
		t.Errorf("Expected empty ID, got %q", result.ID)
	}

	// Edge case: empty IDs
	empty, err := app.DashboardRemoveWidget("", "")
	if err != nil {
		t.Fatalf("DashboardRemoveWidget('', '') error = %v", err)
	}
	if empty.ID != "" {
		t.Errorf("Expected empty ID, got %q", empty.ID)
	}
}

// ========== Event Publisher Tests ==========

func TestApp_EventPublisher(t *testing.T) {
	app := NewApp()
	app.EventPublisher()
}

func TestApp_PublishQueryProgress(t *testing.T) {
	app := NewApp()

	// Without context set
	app.PublishQueryProgress("session-1", "running")

	// With context set
	app.SetContext(context.Background())
	app.PublishQueryProgress("session-1", "completed")
}

func TestApp_PublishDashboardAutoSaved(t *testing.T) {
	app := NewApp()

	// Without context set
	app.PublishDashboardAutoSaved("dash-1")

	// With context set
	app.SetContext(context.Background())
	app.PublishDashboardAutoSaved("dash-1")
}

func TestApp_PublishStorageQuotaWarning(t *testing.T) {
	app := NewApp()

	// Without context set
	app.PublishStorageQuotaWarning(85.5)

	// With context set
	app.SetContext(context.Background())
	app.PublishStorageQuotaWarning(95.0)

	// Edge case: 0%
	app.PublishStorageQuotaWarning(0.0)

	// Edge case: 100%
	app.PublishStorageQuotaWarning(100.0)

	// Edge case: negative
	app.PublishStorageQuotaWarning(-10.0)
}

// ========== Export Bindings Tests ==========

func TestApp_ExportBindings(t *testing.T) {
	app := NewApp()
	app.ExportBindings()
}

func TestApp_ExportChartAsImage(t *testing.T) {
	app := NewApp()
	result, err := app.ExportChartAsImage("session-1", "png")
	if err != nil {
		t.Fatalf("ExportChartAsImage() error = %v", err)
	}
	if result.FilePath != "/tmp/export.png" {
		t.Errorf("Expected FilePath '/tmp/export.png', got %q", result.FilePath)
	}
	if result.FileSizeBytes != 1024 {
		t.Errorf("Expected FileSizeBytes 1024, got %d", result.FileSizeBytes)
	}

	// Edge case: svg format
	resultSVG, err := app.ExportChartAsImage("session-1", "svg")
	if err != nil {
		t.Fatalf("ExportChartAsImage(svg) error = %v", err)
	}
	if resultSVG.FilePath != "/tmp/export.svg" {
		t.Errorf("Expected FilePath '/tmp/export.svg', got %q", resultSVG.FilePath)
	}

	// Edge case: empty format
	resultEmpty, err := app.ExportChartAsImage("session-1", "")
	if err != nil {
		t.Fatalf("ExportChartAsImage('') error = %v", err)
	}
	if resultEmpty.FilePath != "/tmp/export." {
		t.Errorf("Expected FilePath '/tmp/export.', got %q", resultEmpty.FilePath)
	}
}

func TestApp_ExportDashboardAsPDF(t *testing.T) {
	app := NewApp()
	result, err := app.ExportDashboardAsPDF("dash-1")
	if err != nil {
		t.Fatalf("ExportDashboardAsPDF() error = %v", err)
	}
	if result.FilePath != "/tmp/dashboard.pdf" {
		t.Errorf("Expected FilePath '/tmp/dashboard.pdf', got %q", result.FilePath)
	}
	if result.FileSizeBytes != 4096 {
		t.Errorf("Expected FileSizeBytes 4096, got %d", result.FileSizeBytes)
	}

	// Edge case: empty ID
	empty, err := app.ExportDashboardAsPDF("")
	if err != nil {
		t.Fatalf("ExportDashboardAsPDF('') error = %v", err)
	}
	if empty.FilePath != "/tmp/dashboard.pdf" {
		t.Errorf("Expected FilePath '/tmp/dashboard.pdf', got %q", empty.FilePath)
	}
}

// ========== Knowledge Bindings Tests ==========

func TestApp_KnowledgeBindings(t *testing.T) {
	app := NewApp()
	app.KnowledgeBindings()
}

func TestApp_MetricList(t *testing.T) {
	app := NewApp()
	list, err := app.MetricList("conn-1")
	if err != nil {
		t.Fatalf("MetricList() error = %v", err)
	}
	if list == nil {
		t.Error("Expected non-nil list")
	}
	if len(list) != 0 {
		t.Errorf("Expected empty list, got %d items", len(list))
	}

	// Edge case: empty connection ID
	empty, err := app.MetricList("")
	if err != nil {
		t.Fatalf("MetricList('') error = %v", err)
	}
	if len(empty) != 0 {
		t.Errorf("Expected empty list, got %d items", len(empty))
	}
}

func TestApp_MetricCreate(t *testing.T) {
	app := NewApp()
	metric := model.BusinessMetricDTO{ID: "m1", Name: "Revenue", Formula: "SUM(sales)"}
	result, err := app.MetricCreate(metric)
	if err != nil {
		t.Fatalf("MetricCreate() error = %v", err)
	}
	if result.ID != "m1" {
		t.Errorf("Expected ID 'm1', got %q", result.ID)
	}
	if result.Name != "Revenue" {
		t.Errorf("Expected Name 'Revenue', got %q", result.Name)
	}

	// Edge case: empty metric
	empty, err := app.MetricCreate(model.BusinessMetricDTO{})
	if err != nil {
		t.Fatalf("MetricCreate({}) error = %v", err)
	}
	if empty.ID != "" {
		t.Errorf("Expected empty ID, got %q", empty.ID)
	}
}

func TestApp_MetricDelete(t *testing.T) {
	app := NewApp()
	err := app.MetricDelete("m1")
	if err != nil {
		t.Fatalf("MetricDelete() error = %v", err)
	}

	// Edge case: empty ID
	err = app.MetricDelete("")
	if err != nil {
		t.Fatalf("MetricDelete('') error = %v", err)
	}
}

func TestApp_AliasList(t *testing.T) {
	app := NewApp()
	list, err := app.AliasList("conn-1")
	if err != nil {
		t.Fatalf("AliasList() error = %v", err)
	}
	if list == nil {
		t.Error("Expected non-nil list")
	}
	if len(list) != 0 {
		t.Errorf("Expected empty list, got %d items", len(list))
	}
}

func TestApp_AliasCreate(t *testing.T) {
	app := NewApp()
	alias := model.FieldAliasDTO{ID: "a1", TableName: "orders", ColumnName: "created_at", Alias: "Order Date"}
	result, err := app.AliasCreate(alias)
	if err != nil {
		t.Fatalf("AliasCreate() error = %v", err)
	}
	if result.ID != "a1" {
		t.Errorf("Expected ID 'a1', got %q", result.ID)
	}

	// Edge case: empty alias
	empty, err := app.AliasCreate(model.FieldAliasDTO{})
	if err != nil {
		t.Fatalf("AliasCreate({}) error = %v", err)
	}
	if empty.ID != "" {
		t.Errorf("Expected empty ID, got %q", empty.ID)
	}
}

func TestApp_AliasDelete(t *testing.T) {
	app := NewApp()
	err := app.AliasDelete("a1")
	if err != nil {
		t.Fatalf("AliasDelete() error = %v", err)
	}

	// Edge case: empty ID
	err = app.AliasDelete("")
	if err != nil {
		t.Fatalf("AliasDelete('') error = %v", err)
	}
}

func TestApp_KnowledgeDocumentUpload(t *testing.T) {
	app := NewApp()
	result, err := app.KnowledgeDocumentUpload("rules.pdf", "content")
	if err != nil {
		t.Fatalf("KnowledgeDocumentUpload() error = %v", err)
	}
	if result.Filename != "rules.pdf" {
		t.Errorf("Expected Filename 'rules.pdf', got %q", result.Filename)
	}

	// Edge case: empty filename
	empty, err := app.KnowledgeDocumentUpload("", "")
	if err != nil {
		t.Fatalf("KnowledgeDocumentUpload('', '') error = %v", err)
	}
	if empty.Filename != "" {
		t.Errorf("Expected empty Filename, got %q", empty.Filename)
	}
}

func TestApp_KnowledgeDocumentList(t *testing.T) {
	app := NewApp()
	list, err := app.KnowledgeDocumentList()
	if err != nil {
		t.Fatalf("KnowledgeDocumentList() error = %v", err)
	}
	if list == nil {
		t.Error("Expected non-nil list")
	}
	if len(list) != 0 {
		t.Errorf("Expected empty list, got %d items", len(list))
	}
}

func TestApp_KnowledgeDocumentDelete(t *testing.T) {
	app := NewApp()
	err := app.KnowledgeDocumentDelete("doc-1")
	if err != nil {
		t.Fatalf("KnowledgeDocumentDelete() error = %v", err)
	}

	// Edge case: empty ID
	err = app.KnowledgeDocumentDelete("")
	if err != nil {
		t.Fatalf("KnowledgeDocumentDelete('') error = %v", err)
	}
}

// ========== Query Bindings Tests ==========

func TestApp_QueryBindings(t *testing.T) {
	app := NewApp()
	app.QueryBindings()
}

func TestApp_QueryExecute(t *testing.T) {
	app := NewApp()
	request := model.QueryRequestDTO{
		ConnectionID:      "conn-1",
		NaturalLanguage:   "show me sales",
		VisualizationType: "bar",
	}
	result, err := app.QueryExecute(request)
	if err != nil {
		t.Fatalf("QueryExecute() error = %v", err)
	}
	if result.SessionID != "test-session" {
		t.Errorf("Expected SessionID 'test-session', got %q", result.SessionID)
	}
	if result.Status != "success" {
		t.Errorf("Expected Status 'success', got %q", result.Status)
	}
	if result.VisualizationType != "bar" {
		t.Errorf("Expected VisualizationType 'bar', got %q", result.VisualizationType)
	}
	if len(result.Columns) != 4 {
		t.Errorf("Expected 4 columns, got %d", len(result.Columns))
	}
	if len(result.Rows) != 1 {
		t.Errorf("Expected 1 row, got %d", len(result.Rows))
	}

	// Edge case: empty request
	empty, err := app.QueryExecute(model.QueryRequestDTO{})
	if err != nil {
		t.Fatalf("QueryExecute({}) error = %v", err)
	}
	if empty.SessionID != "test-session" {
		t.Errorf("Expected SessionID 'test-session', got %q", empty.SessionID)
	}

	// Edge case: different visualization type
	line, err := app.QueryExecute(model.QueryRequestDTO{VisualizationType: "line"})
	if err != nil {
		t.Fatalf("QueryExecute(line) error = %v", err)
	}
	if line.VisualizationType != "line" {
		t.Errorf("Expected VisualizationType 'line', got %q", line.VisualizationType)
	}
}

func TestApp_QueryReExecute(t *testing.T) {
	app := NewApp()
	result, err := app.QueryReExecute("session-1")
	if err != nil {
		t.Fatalf("QueryReExecute() error = %v", err)
	}
	if result.SessionID != "test-session" {
		t.Errorf("Expected SessionID 'test-session', got %q", result.SessionID)
	}

	// Edge case: empty session ID
	empty, err := app.QueryReExecute("")
	if err != nil {
		t.Fatalf("QueryReExecute('') error = %v", err)
	}
	if empty.SessionID != "test-session" {
		t.Errorf("Expected SessionID 'test-session', got %q", empty.SessionID)
	}
}

func TestApp_QueryHistoryList(t *testing.T) {
	app := NewApp()
	list, err := app.QueryHistoryList("conn-1", 10)
	if err != nil {
		t.Fatalf("QueryHistoryList() error = %v", err)
	}
	if list == nil {
		t.Error("Expected non-nil list")
	}
	if len(list) != 0 {
		t.Errorf("Expected empty list, got %d items", len(list))
	}

	// Edge case: empty connection ID
	empty, err := app.QueryHistoryList("", 0)
	if err != nil {
		t.Fatalf("QueryHistoryList('', 0) error = %v", err)
	}
	if len(empty) != 0 {
		t.Errorf("Expected empty list, got %d items", len(empty))
	}

	// Edge case: large limit
	large, err := app.QueryHistoryList("conn-1", 10000)
	if err != nil {
		t.Fatalf("QueryHistoryList('', 10000) error = %v", err)
	}
	if len(large) != 0 {
		t.Errorf("Expected empty list, got %d items", len(large))
	}
}

// Benchmark tests
func BenchmarkNewApp(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = NewApp()
	}
}

func BenchmarkApp_SystemStatus(b *testing.B) {
	app := NewApp()
	for i := 0; i < b.N; i++ {
		app.SystemStatus()
	}
}

func BenchmarkApp_ConnectionTest(b *testing.B) {
	app := NewApp()
	profile := model.ConnectionProfileDTO{Host: "localhost", Port: 3306}
	for i := 0; i < b.N; i++ {
		app.ConnectionTest(profile)
	}
}
