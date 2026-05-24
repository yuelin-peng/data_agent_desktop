package contract

import (
	"testing"

	"github.com/dataagent/desktop/internal/app"
	"github.com/dataagent/desktop/internal/model"
)

func TestConnectionBindings(t *testing.T) {
	a := app.NewApp()

	// Test ConnectionList returns empty slice when no connections
	connections, err := a.ConnectionList()
	if err != nil {
		t.Errorf("ConnectionList failed: %v", err)
	}
	if connections == nil {
		t.Error("Expected empty slice, got nil")
	}

	// Test ConnectionCreate with valid profile
	profile := model.ConnectionProfileDTO{Name: "Test", DbType: "sqlite", DatabaseName: ":memory:"}
	created, err := a.ConnectionCreate(profile)
	if err != nil {
		t.Fatalf("ConnectionCreate failed: %v", err)
	}
	if created.Name != profile.Name {
		t.Errorf("Expected name %s, got %s", profile.Name, created.Name)
	}

	// Test ConnectionTest with created profile
	result, err := a.ConnectionTest(created)
	if err != nil {
		t.Errorf("ConnectionTest failed: %v", err)
	}
	t.Logf("Connection test result: success=%v, message=%s", result.Success, result.Message)

	// Test ConnectionDelete with existing ID
	if err := a.ConnectionDelete(created.ID); err != nil {
		t.Errorf("ConnectionDelete failed: %v", err)
	}

	// Test ConnectionGetSchema with non-existent ID returns error
	schema, err := a.ConnectionGetSchema("test-id")
	if err == nil {
		t.Error("Expected error for non-existent connection")
	}
	if schema != nil {
		t.Error("Expected nil schema for non-existent connection")
	}
}

func TestConnectionBindings_EmptyProfile(t *testing.T) {
	a := app.NewApp()

	// Test with empty profile - should fail validation
	profile := model.ConnectionProfileDTO{}
	_, err := a.ConnectionCreate(profile)
	if err == nil {
		t.Error("ConnectionCreate with empty profile should return error")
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
		ID:         "widget-1",
		WidgetType: "kpi",
		Title:      "Total Sales",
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
	a.PublishDashboardAutoSaved("dash-1")
	a.PublishStorageQuotaWarning(75.5)
}
