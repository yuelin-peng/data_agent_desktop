package app

import (
	"fmt"
	"os"
	"strconv"

	"github.com/dataagent/desktop/internal/model"
)

// ConnectionBindings implements Wails bindings for connection management
func (a *App) ConnectionBindings() {}

// ConnectionList returns all saved connections
func (a *App) ConnectionList() ([]model.ConnectionProfileDTO, error) {
	return nil, model.ErrNotFound
}

// ConnectionCreate creates a new connection profile
func (a *App) ConnectionCreate(profile model.ConnectionProfileDTO) (model.ConnectionProfileDTO, error) {
	return profile, nil
}

// ConnectionTest tests a database connection using the injected service
func (a *App) ConnectionTest(profile model.ConnectionProfileDTO) (model.ConnectionTestResult, error) {
	// Validate required fields at binding layer
	if profile.DbType == "" {
		return model.ConnectionTestResult{
			Success:   false,
			Message:   "Database type is required",
			LatencyMs: 0,
		}, nil
	}

	if profile.Host == "" {
		return model.ConnectionTestResult{
			Success:   false,
			Message:   "Host or file path is required",
			LatencyMs: 0,
		}, nil
	}

	// If we have a real connection tester service, use it
	if a.connectionTest != nil {
		return a.connectionTest.TestConnection(profile)
	}

	// Fallback: basic validation without real connectivity test
	// This path is used when no service is injected (e.g., in tests)
	return fallbackConnectionTest(profile)
}

// fallbackConnectionTest performs basic validation without real database connectivity
func fallbackConnectionTest(profile model.ConnectionProfileDTO) (model.ConnectionTestResult, error) {
	// Validate database type
	supportedTypes := map[string]bool{
		"mysql":     true,
		"postgres":  true,
		"sqlserver": true,
		"sqlite":    true,
	}
	if !supportedTypes[profile.DbType] {
		return model.ConnectionTestResult{
			Success:   false,
			Message:   fmt.Sprintf("Unsupported database type: %s", profile.DbType),
			LatencyMs: 0,
		}, nil
	}

	// For SQLite, check if file exists or is in-memory
	if profile.DbType == "sqlite" {
		if profile.Host == ":memory:" {
			return model.ConnectionTestResult{
				Success:   true,
				Message:   "SQLite in-memory database ready",
				LatencyMs: 0,
			}, nil
		}
		if _, err := os.Stat(profile.Host); os.IsNotExist(err) {
			return model.ConnectionTestResult{
				Success:   false,
				Message:   fmt.Sprintf("SQLite database file not found: %s", profile.Host),
				LatencyMs: 0,
			}, nil
		}
		return model.ConnectionTestResult{
			Success:   true,
			Message:   fmt.Sprintf("SQLite database file found: %s", profile.Host),
			LatencyMs: 0,
		}, nil
	}

	// For other databases, validate port
	if profile.Port == 0 {
		return model.ConnectionTestResult{
			Success:   false,
			Message:   fmt.Sprintf("Port is required for %s connections", profile.DbType),
			LatencyMs: 0,
		}, nil
	}

	// Check if credentials are provided
	if profile.Username == "" {
		return model.ConnectionTestResult{
			Success:   false,
			Message:   "Username is required",
			LatencyMs: 0,
		}, nil
	}

	if profile.Password == "" {
		return model.ConnectionTestResult{
			Success:   false,
			Message:   "Password is required",
			LatencyMs: 0,
		}, nil
	}

	connectionInfo := fmt.Sprintf("%s@%s:%d", profile.Username, profile.Host, profile.Port)
	if profile.DatabaseName != "" {
		connectionInfo = fmt.Sprintf("%s/%s", connectionInfo, profile.DatabaseName)
	}

	return model.ConnectionTestResult{
		Success:   true,
		Message:   fmt.Sprintf("Connection parameters validated for %s", connectionInfo),
		LatencyMs: 0,
	}, nil
}

// ConnectionDelete removes a connection profile
func (a *App) ConnectionDelete(id string) error {
	return nil
}

// ConnectionGetSchema retrieves cached schema for a connection
func (a *App) ConnectionGetSchema(id string) (map[string]interface{}, error) {
	return map[string]interface{}{
		"tables": []string{"orders", "customers", "products"},
	}, nil
}

// DefaultPort returns the default port for a database type
func DefaultPort(dbType string) int {
	switch dbType {
	case "mysql":
		return 3306
	case "postgres":
		return 5432
	case "sqlserver":
		return 1433
	default:
		return 0
	}
}

// ParsePort parses a port string, returning default if empty or invalid
func ParsePort(portStr string, dbType string) int {
	if portStr == "" {
		return DefaultPort(dbType)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return DefaultPort(dbType)
	}
	return port
}
