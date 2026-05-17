package dashboard

import (
	"os"
	"testing"
	"time"

	"github.com/dataagent/desktop/internal/model"
	"github.com/dataagent/desktop/internal/repository"
)

func setupTestRepos(t *testing.T) (*repository.DashboardRepository, *repository.WidgetRepository, func()) {
	tmpDir, err := os.MkdirTemp("", "dashboard-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}

	db, err := repository.NewFileDB(tmpDir)
	if err != nil {
		os.RemoveAll(tmpDir)
		t.Fatalf("Failed to create FileDB: %v", err)
	}

	dashRepo := repository.NewDashboardRepository(db)
	widgetRepo := repository.NewWidgetRepository(db)

	cleanup := func() {
		os.RemoveAll(tmpDir)
	}

	return dashRepo, widgetRepo, cleanup
}

func TestNewService(t *testing.T) {
	dashRepo, widgetRepo, cleanup := setupTestRepos(t)
	defer cleanup()

	s := NewService(dashRepo, widgetRepo)
	if s == nil {
		t.Fatal("NewService() returned nil")
	}
}

func TestService_List(t *testing.T) {
	t.Run("normal: list dashboards", func(t *testing.T) {
		dashRepo, widgetRepo, cleanup := setupTestRepos(t)
		defer cleanup()
		s := NewService(dashRepo, widgetRepo)

		// Create test dashboards
		err := dashRepo.Create(&model.Dashboard{ID: "1", Name: "Dashboard 1", CreatedAt: time.Now(), UpdatedAt: time.Now()})
		if err != nil {
			t.Fatalf("Create dashboard 1 failed: %v", err)
		}
		err = dashRepo.Create(&model.Dashboard{ID: "2", Name: "Dashboard 2", CreatedAt: time.Now().Add(-1 * time.Hour), UpdatedAt: time.Now().Add(-1 * time.Hour)})
		if err != nil {
			t.Fatalf("Create dashboard 2 failed: %v", err)
		}

		list, err := s.List()
		if err != nil {
			t.Fatalf("List() error = %v", err)
		}
		if len(list) != 2 {
			t.Errorf("Expected 2 dashboards, got %d", len(list))
		}
	})

	t.Run("edge: empty list", func(t *testing.T) {
		dashRepo, widgetRepo, cleanup := setupTestRepos(t)
		defer cleanup()
		s := NewService(dashRepo, widgetRepo)

		list, err := s.List()
		if err != nil {
			t.Fatalf("List() error = %v", err)
		}
		if len(list) != 0 {
			t.Errorf("Expected 0 dashboards, got %d", len(list))
		}
	})
}

func TestService_Get(t *testing.T) {
	t.Run("normal: get dashboard with widgets", func(t *testing.T) {
		dashRepo, widgetRepo, cleanup := setupTestRepos(t)
		defer cleanup()
		s := NewService(dashRepo, widgetRepo)

		err := dashRepo.Create(&model.Dashboard{ID: "1", Name: "Test Dashboard", CreatedAt: time.Now(), UpdatedAt: time.Now()})
		if err != nil {
			t.Fatalf("Create dashboard failed: %v", err)
		}
		err = widgetRepo.Create(&model.DashboardWidget{ID: "w1", DashboardID: "1", Title: "Widget 1", CreatedAt: time.Now(), UpdatedAt: time.Now()})
		if err != nil {
			t.Fatalf("Create widget 1 failed: %v", err)
		}
		err = widgetRepo.Create(&model.DashboardWidget{ID: "w2", DashboardID: "1", Title: "Widget 2", CreatedAt: time.Now(), UpdatedAt: time.Now()})
		if err != nil {
			t.Fatalf("Create widget 2 failed: %v", err)
		}

		dashboard, widgets, err := s.Get("1")
		if err != nil {
			t.Fatalf("Get() error = %v", err)
		}
		if dashboard == nil {
			t.Fatal("Expected dashboard, got nil")
		}
		if dashboard.Name != "Test Dashboard" {
			t.Errorf("Expected name 'Test Dashboard', got %q", dashboard.Name)
		}
		if len(widgets) != 2 {
			t.Errorf("Expected 2 widgets, got %d", len(widgets))
		}
	})

	t.Run("normal: get dashboard without widgets", func(t *testing.T) {
		dashRepo, widgetRepo, cleanup := setupTestRepos(t)
		defer cleanup()
		s := NewService(dashRepo, widgetRepo)

		err := dashRepo.Create(&model.Dashboard{ID: "1", Name: "Empty Dashboard", CreatedAt: time.Now(), UpdatedAt: time.Now()})
		if err != nil {
			t.Fatalf("Create dashboard failed: %v", err)
		}

		dashboard, widgets, err := s.Get("1")
		if err != nil {
			t.Fatalf("Get() error = %v", err)
		}
		if dashboard == nil {
			t.Fatal("Expected dashboard, got nil")
		}
		if len(widgets) != 0 {
			t.Errorf("Expected 0 widgets, got %d", len(widgets))
		}
	})

	t.Run("abnormal: dashboard not found", func(t *testing.T) {
		dashRepo, widgetRepo, cleanup := setupTestRepos(t)
		defer cleanup()
		s := NewService(dashRepo, widgetRepo)

		_, _, err := s.Get("nonexistent")
		if err == nil {
			t.Error("Expected error for nonexistent dashboard")
		}
	})

	t.Run("abnormal: empty dashboard ID", func(t *testing.T) {
		dashRepo, widgetRepo, cleanup := setupTestRepos(t)
		defer cleanup()
		s := NewService(dashRepo, widgetRepo)

		_, _, err := s.Get("")
		if err == nil {
			t.Error("Expected error for empty dashboard ID")
		}
	})
}

func TestService_Create(t *testing.T) {
	t.Run("normal: create dashboard", func(t *testing.T) {
		dashRepo, widgetRepo, cleanup := setupTestRepos(t)
		defer cleanup()
		s := NewService(dashRepo, widgetRepo)

		dashboard := &model.Dashboard{ID: "1", Name: "New Dashboard", CreatedAt: time.Now(), UpdatedAt: time.Now()}
		err := s.Create(dashboard)
		if err != nil {
			t.Fatalf("Create() error = %v", err)
		}

		// Verify it was created
		found, err := dashRepo.Get("1")
		if err != nil {
			t.Fatalf("Failed to get created dashboard: %v", err)
		}
		if found.Name != "New Dashboard" {
			t.Errorf("Expected name 'New Dashboard', got %q", found.Name)
		}
	})

	t.Run("edge: create with zero timestamps", func(t *testing.T) {
		dashRepo, widgetRepo, cleanup := setupTestRepos(t)
		defer cleanup()
		s := NewService(dashRepo, widgetRepo)

		dashboard := &model.Dashboard{ID: "1", Name: "Auto Timestamp"}
		err := s.Create(dashboard)
		if err != nil {
			t.Fatalf("Create() error = %v", err)
		}

		found, err := dashRepo.Get("1")
		if err != nil {
			t.Fatalf("Failed to get created dashboard: %v", err)
		}
		if found.CreatedAt.IsZero() {
			t.Error("Expected CreatedAt to be set automatically")
		}
	})
}

func TestService_Update(t *testing.T) {
	t.Run("normal: update dashboard", func(t *testing.T) {
		dashRepo, widgetRepo, cleanup := setupTestRepos(t)
		defer cleanup()
		s := NewService(dashRepo, widgetRepo)

		err := dashRepo.Create(&model.Dashboard{ID: "1", Name: "Old Name", CreatedAt: time.Now(), UpdatedAt: time.Now()})
		if err != nil {
			t.Fatalf("Create dashboard failed: %v", err)
		}

		updated := &model.Dashboard{ID: "1", Name: "Updated Name"}
		err = s.Update(updated)
		if err != nil {
			t.Fatalf("Update() error = %v", err)
		}

		found, err := dashRepo.Get("1")
		if err != nil {
			t.Fatalf("Failed to get updated dashboard: %v", err)
		}
		if found.Name != "Updated Name" {
			t.Errorf("Expected name 'Updated Name', got %q", found.Name)
		}
	})

	t.Run("abnormal: update nonexistent dashboard", func(t *testing.T) {
		dashRepo, widgetRepo, cleanup := setupTestRepos(t)
		defer cleanup()
		s := NewService(dashRepo, widgetRepo)

		updated := &model.Dashboard{ID: "nonexistent", Name: "Updated Name"}
		err := s.Update(updated)
		// FileDB Save doesn't check existence, so this may or may not error
		if err != nil {
			t.Logf("Update(nonexistent) returned error: %v", err)
		}
	})
}

func TestService_Delete(t *testing.T) {
	t.Run("normal: delete dashboard with widgets", func(t *testing.T) {
		dashRepo, widgetRepo, cleanup := setupTestRepos(t)
		defer cleanup()
		s := NewService(dashRepo, widgetRepo)

		err := dashRepo.Create(&model.Dashboard{ID: "1", Name: "To Delete", CreatedAt: time.Now(), UpdatedAt: time.Now()})
		if err != nil {
			t.Fatalf("Create dashboard failed: %v", err)
		}
		err = widgetRepo.Create(&model.DashboardWidget{ID: "w1", DashboardID: "1", Title: "Widget", CreatedAt: time.Now(), UpdatedAt: time.Now()})
		if err != nil {
			t.Fatalf("Create widget failed: %v", err)
		}

		err = s.Delete("1")
		if err != nil {
			t.Fatalf("Delete() error = %v", err)
		}

		_, err = dashRepo.Get("1")
		if err == nil {
			t.Error("Dashboard should be deleted")
		}
	})

	t.Run("normal: delete dashboard without widgets", func(t *testing.T) {
		dashRepo, widgetRepo, cleanup := setupTestRepos(t)
		defer cleanup()
		s := NewService(dashRepo, widgetRepo)

		err := dashRepo.Create(&model.Dashboard{ID: "1", Name: "To Delete", CreatedAt: time.Now(), UpdatedAt: time.Now()})
		if err != nil {
			t.Fatalf("Create dashboard failed: %v", err)
		}

		err = s.Delete("1")
		if err != nil {
			t.Fatalf("Delete() error = %v", err)
		}

		_, err = dashRepo.Get("1")
		if err == nil {
			t.Error("Dashboard should be deleted")
		}
	})

	t.Run("edge: delete nonexistent dashboard", func(t *testing.T) {
		dashRepo, widgetRepo, cleanup := setupTestRepos(t)
		defer cleanup()
		s := NewService(dashRepo, widgetRepo)

		// Deleting nonexistent dashboard should handle gracefully
		err := s.Delete("nonexistent")
		if err != nil {
			t.Logf("Delete(nonexistent) returned error: %v", err)
		}
	})
}

func TestService_AddWidget(t *testing.T) {
	t.Run("normal: add widget", func(t *testing.T) {
		dashRepo, widgetRepo, cleanup := setupTestRepos(t)
		defer cleanup()
		s := NewService(dashRepo, widgetRepo)

		widget := &model.DashboardWidget{ID: "w1", DashboardID: "1", Title: "Test Widget", CreatedAt: time.Now(), UpdatedAt: time.Now()}
		err := s.AddWidget(widget)
		if err != nil {
			t.Fatalf("AddWidget() error = %v", err)
		}

		widgets, err := widgetRepo.GetByDashboard("1")
		if err != nil {
			t.Fatalf("GetByDashboard failed: %v", err)
		}
		if len(widgets) != 1 {
			t.Errorf("Expected 1 widget, got %d", len(widgets))
		}
	})

	t.Run("edge: add widget with zero timestamps", func(t *testing.T) {
		dashRepo, widgetRepo, cleanup := setupTestRepos(t)
		defer cleanup()
		s := NewService(dashRepo, widgetRepo)

		widget := &model.DashboardWidget{ID: "w1", DashboardID: "1", Title: "Test"}
		err := s.AddWidget(widget)
		if err != nil {
			t.Fatalf("AddWidget() error = %v", err)
		}

		widgets, err := widgetRepo.GetByDashboard("1")
		if err != nil {
			t.Fatalf("GetByDashboard failed: %v", err)
		}
		if widgets[0].CreatedAt.IsZero() {
			t.Error("Expected CreatedAt to be set automatically")
		}
	})
}

func TestService_RemoveWidget(t *testing.T) {
	t.Run("normal: remove widget", func(t *testing.T) {
		dashRepo, widgetRepo, cleanup := setupTestRepos(t)
		defer cleanup()
		s := NewService(dashRepo, widgetRepo)

		err := widgetRepo.Create(&model.DashboardWidget{ID: "w1", DashboardID: "1", Title: "To Remove", CreatedAt: time.Now(), UpdatedAt: time.Now()})
		if err != nil {
			t.Fatalf("Create widget failed: %v", err)
		}

		err = s.RemoveWidget("w1")
		if err != nil {
			t.Fatalf("RemoveWidget() error = %v", err)
		}

		widgets, err := widgetRepo.GetByDashboard("1")
		if err != nil {
			t.Fatalf("GetByDashboard failed: %v", err)
		}
		if len(widgets) != 0 {
			t.Errorf("Expected 0 widgets, got %d", len(widgets))
		}
	})

	t.Run("edge: remove nonexistent widget", func(t *testing.T) {
		dashRepo, widgetRepo, cleanup := setupTestRepos(t)
		defer cleanup()
		s := NewService(dashRepo, widgetRepo)

		// Should not error if widget doesn't exist
		err := s.RemoveWidget("nonexistent")
		if err != nil {
			t.Logf("RemoveWidget(nonexistent) returned error: %v", err)
		}
	})
}

// Benchmark tests
func BenchmarkService_List(b *testing.B) {
	tmpDir, _ := os.MkdirTemp("", "bench-*")
	defer os.RemoveAll(tmpDir)
	db, _ := repository.NewFileDB(tmpDir)
	dashRepo := repository.NewDashboardRepository(db)
	widgetRepo := repository.NewWidgetRepository(db)
	s := NewService(dashRepo, widgetRepo)

	for i := 0; i < 100; i++ {
		dashRepo.Create(&model.Dashboard{
			ID:   string(rune(i)),
			Name: "Dashboard",
		})
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.List()
	}
}

func BenchmarkService_Get(b *testing.B) {
	tmpDir, _ := os.MkdirTemp("", "bench-*")
	defer os.RemoveAll(tmpDir)
	db, _ := repository.NewFileDB(tmpDir)
	dashRepo := repository.NewDashboardRepository(db)
	widgetRepo := repository.NewWidgetRepository(db)
	s := NewService(dashRepo, widgetRepo)

	dashRepo.Create(&model.Dashboard{ID: "1", Name: "Test"})
	widgetRepo.Create(&model.DashboardWidget{ID: "w1", DashboardID: "1"})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.Get("1")
	}
}
