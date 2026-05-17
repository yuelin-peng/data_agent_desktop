package connection

import (
	"fmt"

	"github.com/dataagent/desktop/internal/model"
	"github.com/dataagent/desktop/internal/service/db"
)

// Service handles database connection testing and management
type Service struct{}

// NewService creates a new connection service
func NewService() *Service {
	return &Service{}
}

// TestConnection attempts a real database connection with the provided credentials
func (s *Service) TestConnection(profile model.ConnectionProfileDTO) (model.ConnectionTestResult, error) {
	// Validate required fields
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

	// Validate database type
	switch profile.DbType {
	case "mysql", "postgres", "sqlserver", "sqlite":
		// supported
	default:
		return model.ConnectionTestResult{
			Success:   false,
			Message:   fmt.Sprintf("Unsupported database type: %s", profile.DbType),
			LatencyMs: 0,
		}, nil
	}

	// Get connector for the database type
	connector, err := db.ConnectorFactory(profile.DbType)
	if err != nil {
		return model.ConnectionTestResult{
			Success:   false,
			Message:   fmt.Sprintf("Failed to create connector: %v", err),
			LatencyMs: 0,
		}, nil
	}

	// Attempt actual connection with real credentials
	latency, err := db.TestConnection(
		connector,
		profile.Host,
		profile.Port,
		profile.DatabaseName,
		profile.Username,
		profile.Password,
	)

	if err != nil {
		return model.ConnectionTestResult{
			Success:   false,
			Message:   fmt.Sprintf("Connection failed: %v", err),
			LatencyMs: 0,
		}, nil
	}

	return model.ConnectionTestResult{
		Success:   true,
		Message:   fmt.Sprintf("Connected to %s at %s", profile.DbType, profile.Host),
		LatencyMs: int(latency.Milliseconds()),
	}, nil
}
