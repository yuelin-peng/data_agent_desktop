package app

import (
	"log"
)

// EventPublisher handles Wails event publishing
func (a *App) EventPublisher() {}

// PublishQueryProgress emits query progress events
func (a *App) PublishQueryProgress(sessionID, status string) {
	if a.ctx != nil {
		// Wails v3 event publishing would go here
		log.Printf("Event: query:progress - %s: %s\n", sessionID, status)
	}
}

// PublishDashboardAutoSaved emits dashboard auto-save events
func (a *App) PublishDashboardAutoSaved(dashboardID string) {
	if a.ctx != nil {
		log.Printf("Event: dashboard:auto-saved - %s\n", dashboardID)
	}
}

// PublishStorageQuotaWarning emits storage quota warning events
func (a *App) PublishStorageQuotaWarning(usedPercent float64) {
	if a.ctx != nil {
		log.Printf("Event: storage:quota-warning - %.1f%%\n", usedPercent)
	}
}
