package dashboard

import (
	"github.com/dataagent/desktop/internal/model"
	"github.com/dataagent/desktop/internal/repository"
)

// AuditLogger logs security-relevant events
type AuditLogger interface {
	LogEvent(eventType string, details map[string]interface{}) error
}

// Service handles dashboard business logic
type Service struct {
	dashboardRepo *repository.DashboardSQLiteRepository
	auditLogger   AuditLogger
}

// NewService creates a new dashboard service
func NewService(dashboardRepo *repository.DashboardSQLiteRepository, auditLogger AuditLogger) *Service {
	return &Service{
		dashboardRepo: dashboardRepo,
		auditLogger:   auditLogger,
	}
}

// List returns all dashboards for a connection
func (s *Service) List(connectionID string) ([]model.Dashboard, error) {
	return s.dashboardRepo.ListByConnection(connectionID)
}

// Get returns a dashboard with charts
func (s *Service) Get(id string) (*model.Dashboard, []model.PinnedChart, error) {
	dashboard, err := s.dashboardRepo.Get(id)
	if err != nil {
		return nil, nil, err
	}

	charts, err := s.dashboardRepo.GetCharts(id)
	if err != nil {
		return nil, nil, err
	}

	return dashboard, charts, nil
}

// Create creates a new dashboard and logs the action
func (s *Service) Create(dashboard *model.Dashboard) error {
	if err := s.dashboardRepo.Create(dashboard); err != nil {
		return err
	}
	if s.auditLogger != nil {
		s.auditLogger.LogEvent("dashboard_created", map[string]interface{}{
			"dashboard_id": dashboard.ID,
			"name":         dashboard.Name,
		})
	}
	return nil
}

// Update updates a dashboard
func (s *Service) Update(dashboard *model.Dashboard) error {
	return s.dashboardRepo.Update(dashboard)
}

// Delete soft-deletes a dashboard and logs the action
func (s *Service) Delete(id string) error {
	if err := s.dashboardRepo.SoftDelete(id); err != nil {
		return err
	}
	if s.auditLogger != nil {
		s.auditLogger.LogEvent("dashboard_deleted", map[string]interface{}{
			"dashboard_id": id,
		})
	}
	return nil
}

// AddChart adds a chart to a dashboard and logs the action
func (s *Service) AddChart(chart *model.PinnedChart) error {
	if err := s.dashboardRepo.PinChart(chart); err != nil {
		return err
	}
	if s.auditLogger != nil {
		s.auditLogger.LogEvent("chart_pinned", map[string]interface{}{
			"chart_id":     chart.ID,
			"dashboard_id": chart.DashboardID,
			"chart_type":   chart.ChartType,
		})
	}
	return nil
}

// RemoveChart removes a chart from a dashboard
func (s *Service) RemoveChart(chartID string) error {
	return s.dashboardRepo.UnpinChart(chartID)
}
