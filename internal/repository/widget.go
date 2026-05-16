package repository

import (
	"time"

	"github.com/dataagent/desktop/internal/model"
)

// WidgetRepository handles dashboard widget persistence
type WidgetRepository struct {
	db *FileDB
}

// NewWidgetRepository creates a new WidgetRepository
func NewWidgetRepository(db *FileDB) *WidgetRepository {
	return &WidgetRepository{db: db}
}

// GetByDashboard returns widgets for a dashboard
func (r *WidgetRepository) GetByDashboard(dashboardID string) ([]model.DashboardWidget, error) {
	ids, err := r.db.List("widgets")
	if err != nil {
		return nil, err
	}

	var widgets []model.DashboardWidget
	for _, id := range ids {
		var w model.DashboardWidget
		if err := r.db.Load("widgets", id, &w); err == nil && w.DashboardID == dashboardID {
			widgets = append(widgets, w)
		}
	}

	return widgets, nil
}

// Create inserts a new widget
func (r *WidgetRepository) Create(widget *model.DashboardWidget) error {
	if widget.CreatedAt.IsZero() {
		widget.CreatedAt = time.Now()
		widget.UpdatedAt = time.Now()
	}
	return r.db.Save("widgets", widget.ID, widget)
}

// Delete removes a widget
func (r *WidgetRepository) Delete(id string) error {
	return r.db.Delete("widgets", id)
}

// DeleteByDashboard removes all widgets for a dashboard
func (r *WidgetRepository) DeleteByDashboard(dashboardID string) error {
	widgets, err := r.GetByDashboard(dashboardID)
	if err != nil {
		return err
	}

	for _, w := range widgets {
		r.db.Delete("widgets", w.ID)
	}
	return nil
}
