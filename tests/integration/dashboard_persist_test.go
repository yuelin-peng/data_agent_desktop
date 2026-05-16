package integration

import (
	"os"
	"testing"

	"github.com/dataagent/desktop/internal/model"
	"github.com/dataagent/desktop/internal/repository"
)

func TestDashboardPersist(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "dataagent-dashboard-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	db, err := repository.NewFileDB(tmpDir)
	if err != nil {
		t.Fatalf("failed to create FileDB: %v", err)
	}

	dashRepo := repository.NewDashboardRepository(db)
	widgetRepo := repository.NewWidgetRepository(db)

	// Create dashboard
	dashboard := &model.Dashboard{
		ID:          "dash-persist-1",
		Name:        "Sales Dashboard",
		Description: "Monthly sales metrics",
	}

	if err := dashRepo.Create(dashboard); err != nil {
		t.Fatalf("Create dashboard failed: %v", err)
	}

	// Add widgets
	widgets := []*model.DashboardWidget{
		{
			ID:             "widget-p-1",
			DashboardID:    "dash-persist-1",
			QuerySessionID: "query-1",
			WidgetType:     "kpi",
			Title:          "Total Sales",
		},
		{
			ID:             "widget-p-2",
			DashboardID:    "dash-persist-1",
			QuerySessionID: "query-2",
			WidgetType:     "line",
			Title:          "Sales Trend",
		},
	}

	for _, w := range widgets {
		if err := widgetRepo.Create(w); err != nil {
			t.Fatalf("Create widget failed: %v", err)
		}
	}

	// Verify persistence by reading back
	got, err := dashRepo.Get("dash-persist-1")
	if err != nil {
		t.Fatalf("Get dashboard failed: %v", err)
	}
	if got.Name != "Sales Dashboard" {
		t.Errorf("expected name 'Sales Dashboard', got %q", got.Name)
	}

	gotWidgets, err := widgetRepo.GetByDashboard("dash-persist-1")
	if err != nil {
		t.Fatalf("Get widgets failed: %v", err)
	}
	if len(gotWidgets) != 2 {
		t.Errorf("expected 2 widgets, got %d", len(gotWidgets))
	}

	// Update dashboard
	got.Name = "Updated Sales Dashboard"
	if err := dashRepo.Update(got); err != nil {
		t.Fatalf("Update dashboard failed: %v", err)
	}

	updated, err := dashRepo.Get("dash-persist-1")
	if err != nil {
		t.Fatalf("Get updated dashboard failed: %v", err)
	}
	if updated.Name != "Updated Sales Dashboard" {
		t.Errorf("expected updated name, got %q", updated.Name)
	}
	if updated.UpdatedAt.IsZero() {
		t.Error("UpdatedAt should be set")
	}

	// Delete and verify
	if err := widgetRepo.DeleteByDashboard("dash-persist-1"); err != nil {
		t.Fatalf("DeleteByDashboard failed: %v", err)
	}
	if err := dashRepo.Delete("dash-persist-1"); err != nil {
		t.Fatalf("Delete dashboard failed: %v", err)
	}

	_, err = dashRepo.Get("dash-persist-1")
	if err == nil {
		t.Error("expected error after deleting dashboard")
	}
}
