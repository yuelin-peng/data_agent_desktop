package repository

import (
	"fmt"
	"sort"
	"time"

	"github.com/dataagent/desktop/internal/model"
)

// DashboardRepository handles dashboard persistence
type DashboardRepository struct {
	db *FileDB
}

// NewDashboardRepository creates a new DashboardRepository
func NewDashboardRepository(db *FileDB) *DashboardRepository {
	return &DashboardRepository{db: db}
}

// List returns all dashboards
func (r *DashboardRepository) List() ([]model.Dashboard, error) {
	ids, err := r.db.List("dashboards")
	if err != nil {
		return nil, err
	}

	var dashboards []model.Dashboard
	for _, id := range ids {
		var d model.Dashboard
		if err := r.db.Load("dashboards", id, &d); err == nil {
			dashboards = append(dashboards, d)
		}
	}

	sort.Slice(dashboards, func(i, j int) bool {
		return dashboards[i].UpdatedAt.After(dashboards[j].UpdatedAt)
	})

	return dashboards, nil
}

// Get returns a dashboard by ID
func (r *DashboardRepository) Get(id string) (*model.Dashboard, error) {
	var d model.Dashboard
	if err := r.db.Load("dashboards", id, &d); err != nil {
		return nil, fmt.Errorf("dashboard not found: %s", id)
	}
	return &d, nil
}

// Create inserts a new dashboard
func (r *DashboardRepository) Create(dashboard *model.Dashboard) error {
	if dashboard.CreatedAt.IsZero() {
		dashboard.CreatedAt = time.Now()
		dashboard.UpdatedAt = time.Now()
	}
	return r.db.Save("dashboards", dashboard.ID, dashboard)
}

// Update updates a dashboard
func (r *DashboardRepository) Update(dashboard *model.Dashboard) error {
	dashboard.UpdatedAt = time.Now()
	return r.db.Save("dashboards", dashboard.ID, dashboard)
}

// Delete removes a dashboard
func (r *DashboardRepository) Delete(id string) error {
	return r.db.Delete("dashboards", id)
}
