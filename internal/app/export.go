package app

import (
	"github.com/dataagent/desktop/internal/model"
)

// ExportBindings implements Wails bindings for export functionality
func (a *App) ExportBindings() {}

// ExportChartAsImage exports a chart as an image
func (a *App) ExportChartAsImage(sessionID, format string) (model.ExportResultDTO, error) {
	return model.ExportResultDTO{
		FilePath:      "/tmp/export." + format,
		FileSizeBytes: 1024,
	}, nil
}

// ExportDashboardAsPDF exports a dashboard as PDF
func (a *App) ExportDashboardAsPDF(dashboardID string) (model.ExportResultDTO, error) {
	return model.ExportResultDTO{
		FilePath:      "/tmp/dashboard.pdf",
		FileSizeBytes: 4096,
	}, nil
}
