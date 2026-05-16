package app

import (
	"context"
)

// App represents the DataAgent Desktop application service.
// All exported methods on this struct are automatically bound to the frontend
// via Wails v3's service system.
type App struct {
	ctx context.Context
}

// NewApp creates a new App instance
func NewApp() *App {
	return &App{}
}

// SetContext sets the application context (called by Wails on startup)
func (a *App) SetContext(ctx context.Context) {
	a.ctx = ctx
}
