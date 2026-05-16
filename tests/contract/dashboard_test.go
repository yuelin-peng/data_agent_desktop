package contract

import (
	"testing"

	"github.com/dataagent/desktop/internal/app"
	"github.com/dataagent/desktop/internal/model"
)

func TestDashboardBindingsContract(t *testing.T) {
	a := app.NewApp()

	// Test DashboardCreate
	created, err := a.DashboardCreate("Sales Overview", "Monthly sales metrics")
	if err != nil {
		t.Fatalf("DashboardCreate failed: %v", err)
	}
	if created.Name != "Sales Overview" {
		t.Errorf("Expected name 'Sales Overview', got %q", created.Name)
	}
	if created.Layout == nil {
		t.Error("Layout should not be nil")
	}
	if created.Widgets == nil {
		t.Error("Widgets should not be nil")
	}

	// Test DashboardList
	list, err := a.DashboardList()
	if err != nil {
		t.Fatalf("DashboardList failed: %v", err)
	}
	if list == nil {
		t.Fatal("DashboardList should not return nil")
	}

	// Test DashboardGet
	got, err := a.DashboardGet("test-id")
	if err != nil {
		t.Fatalf("DashboardGet failed: %v", err)
	}
	if got.ID != "" && got.ID != "test-id" {
		t.Logf("DashboardGet returned unexpected ID: %q", got.ID)
	}

	// Test DashboardUpdate
	dashboard := model.DashboardDTO{
		ID:          "test-id",
		Name:        "Updated Name",
		Description: "Updated Description",
		Layout: []model.LayoutItem{
			{I: "widget-1", X: 0, Y: 0, W: 6, H: 4},
		},
		Widgets: []model.WidgetDTO{
			{
				ID:             "widget-1",
				QuerySessionID: "query-1",
				WidgetType:     "kpi",
				Title:          "Total Sales",
				Config:         map[string]interface{}{"color": "blue"},
				Position:       model.Position{X: 0, Y: 0, W: 6, H: 4},
			},
		},
	}
	updated, err := a.DashboardUpdate(dashboard)
	if err != nil {
		t.Fatalf("DashboardUpdate failed: %v", err)
	}
	if updated.Name != dashboard.Name {
		t.Errorf("Expected name %q, got %q", dashboard.Name, updated.Name)
	}

	// Test DashboardAddWidget
	widget := model.WidgetDTO{
		ID:             "widget-2",
		QuerySessionID: "query-2",
		WidgetType:     "line",
		Title:          "Sales Trend",
		Config:         map[string]interface{}{"xAxis": "month"},
		Position:       model.Position{X: 6, Y: 0, W: 6, H: 4},
	}
	_, err = a.DashboardAddWidget("test-id", widget)
	if err != nil {
		t.Fatalf("DashboardAddWidget failed: %v", err)
	}

	// Test DashboardRemoveWidget
	_, err = a.DashboardRemoveWidget("test-id", "widget-2")
	if err != nil {
		t.Fatalf("DashboardRemoveWidget failed: %v", err)
	}

	// Test DashboardDelete
	if err := a.DashboardDelete("test-id"); err != nil {
		t.Fatalf("DashboardDelete failed: %v", err)
	}
}

func TestDashboardBindings_EdgeCases(t *testing.T) {
	a := app.NewApp()

	// Test with empty name
	created, err := a.DashboardCreate("", "")
	if err != nil {
		t.Fatalf("DashboardCreate with empty name failed: %v", err)
	}
	if created.Name != "" {
		t.Errorf("Expected empty name, got %q", created.Name)
	}

	// Test with nil layout/widgets in update
	dashboard := model.DashboardDTO{
		ID:   "test-id",
		Name: "Test",
	}
	updated, err := a.DashboardUpdate(dashboard)
	if err != nil {
		t.Fatalf("DashboardUpdate failed: %v", err)
	}
	if updated.Name != "Test" {
		t.Errorf("Expected name 'Test', got %q", updated.Name)
	}
}
