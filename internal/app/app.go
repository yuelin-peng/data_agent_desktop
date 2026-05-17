package app

import (
	"context"
	"fmt"
	"runtime/debug"

	"github.com/dataagent/desktop/internal/model"
)

// ConnectionTester defines the interface for testing database connections
type ConnectionTester interface {
	TestConnection(profile model.ConnectionProfileDTO) (model.ConnectionTestResult, error)
}

// App represents the DataAgent Desktop application service.
// All exported methods on this struct are automatically bound to the frontend
// via Wails v3's service system.
type App struct {
	ctx            context.Context
	connectionTest ConnectionTester
}

// NewApp creates a new App instance
func NewApp() *App {
	return &App{}
}

// NewAppWithServices creates a new App with injected services
func NewAppWithServices(connectionTest ConnectionTester) *App {
	return &App{
		connectionTest: connectionTest,
	}
}

// SetContext sets the application context (called by Wails on startup)
func (a *App) SetContext(ctx context.Context) {
	a.ctx = ctx
}

// recoverPanic catches panics and converts them to structured JSON errors.
// Usage: defer recoverPanic(&err) at the start of any binding method.
func recoverPanic(err *error) {
	if r := recover(); r != nil {
		*err = model.NewError(
			model.ErrCodeServiceUnavailable,
			"An unexpected error occurred. Please try again.",
			fmt.Sprintf("panic: %v\n%s", r, string(debug.Stack())),
		)
	}
}

// NewErrorDTO creates a structured error DTO for frontend consumption
func NewErrorDTO(code int, message, detail string) model.ErrorDTO {
	return model.ErrorDTO{
		Code:    code,
		Message: message,
		Detail:  detail,
	}
}
