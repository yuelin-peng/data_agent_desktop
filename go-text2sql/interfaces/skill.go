package interfaces

import (
	"context"
	"time"
)

// Skill is the Text2SQL skill interface
type Skill interface {
	CapabilityID() string
	Execute(ctx context.Context, sessionID string, connectionString string, dialect string, query string) error
	SafeShutdown() error
}

// SkillResult represents the outcome of a skill execution
type SkillResult struct {
	QueryID   string    `json:"query_id"`
	Result    []byte    `json:"result"`
	Meta      []byte    `json:"meta"`
	Timestamp time.Time `json:"timestamp"`
	Status    string    `json:"status"`
}
