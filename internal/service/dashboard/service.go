package dashboard

import (
	"github.com/dataagent/desktop/internal/model"
	"github.com/dataagent/desktop/internal/repository"
)

// Service handles dashboard business logic
type Service struct {
	dashboardRepo *repository.DashboardRepository
	widgetRepo    *repository.WidgetRepository
}

// NewService creates a new dashboard service
func NewService(dashboardRepo *repository.DashboardRepository, widgetRepo *repository.WidgetRepository) *Service {
	return &Service{
		dashboardRepo: dashboardRepo,
		widgetRepo:    widgetRepo,
	}
}

// List returns all dashboards
func (s *Service) List() ([]model.Dashboard, error) {
	return s.dashboardRepo.List()
}

// Get returns a dashboard with widgets
func (s *Service) Get(id string) (*model.Dashboard, []model.DashboardWidget, error) {
	dashboard, err := s.dashboardRepo.Get(id)
	if err != nil {
		return nil, nil, err
	}
	
	widgets, err := s.widgetRepo.GetByDashboard(id)
	if err != nil {
		return nil, nil, err
	}
	
	return dashboard, widgets, nil
}

// Create creates a new dashboard
func (s *Service) Create(dashboard *model.Dashboard) error {
	return s.dashboardRepo.Create(dashboard)
}

// Update updates a dashboard
func (s *Service) Update(dashboard *model.Dashboard) error {
	return s.dashboardRepo.Update(dashboard)
}

// Delete deletes a dashboard and its widgets
func (s *Service) Delete(id string) error {
	if err := s.widgetRepo.DeleteByDashboard(id); err != nil {
		return err
	}
	return s.dashboardRepo.Delete(id)
}

// AddWidget adds a widget to a dashboard
func (s *Service) AddWidget(widget *model.DashboardWidget) error {
	return s.widgetRepo.Create(widget)
}

// RemoveWidget removes a widget from a dashboard
func (s *Service) RemoveWidget(widgetID string) error {
	return s.widgetRepo.Delete(widgetID)
}
