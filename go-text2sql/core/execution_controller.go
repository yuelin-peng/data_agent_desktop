package core

import (
	"context"
	"time"

	"github.com/dataagent/desktop/go-text2sql/config"
)

// ExecutionController handles execution control
type ExecutionController struct {
	cfg *config.Config
}

// NewExecutionController creates a new execution controller
func NewExecutionController(cfg *config.Config) *ExecutionController {
	return &ExecutionController{cfg: cfg}
}

// GetExecutionContext creates a timeout context
func (e *ExecutionController) GetExecutionContext(parent context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(parent, time.Duration(e.cfg.Execution.TimeoutSeconds)*time.Second)
}

// CheckResourceLimits checks if resource limits are exceeded
func (e *ExecutionController) CheckResourceLimits(inputSize int, estimatedRows int, estimatedMemoryMB float64) bool {
	return inputSize <= 10240 && // 10KB
		estimatedRows <= e.cfg.Security.MaxRows &&
		estimatedMemoryMB <= 50
}

// GetIsolationLevel returns the isolation level
func (e *ExecutionController) GetIsolationLevel() string {
	return "full"
}
