package core

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/dataagent/desktop/go-text2sql/config"
)

// AuditEvent represents a single audit log entry
type AuditEvent struct {
	Timestamp time.Time              `json:"timestamp"`
	SessionID string                 `json:"session_id"`
	EventType string                 `json:"event_type"`
	Data      map[string]interface{} `json:"data"`
}

// AuditLogger handles structured audit logging to file
type AuditLogger struct {
	cfg      *config.Config
	mu       sync.Mutex
	file     *os.File
	encoder  *json.Encoder
	logPath  string
}

// NewAuditLogger creates a new audit logger
func NewAuditLogger(cfg *config.Config) *AuditLogger {
	logger := &AuditLogger{cfg: cfg}

	// Initialize log file
	logDir := filepath.Join(os.TempDir(), "dataagent", "audit")
	if err := os.MkdirAll(logDir, 0755); err == nil {
		logger.logPath = filepath.Join(logDir, fmt.Sprintf("text2sql-audit-%s.log", time.Now().Format("2006-01-02")))
		if file, err := os.OpenFile(logger.logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644); err == nil {
			logger.file = file
			logger.encoder = json.NewEncoder(file)
		}
	}

	return logger
}

// LogEvent logs an audit event
func (a *AuditLogger) LogEvent(sessionID string, eventType string, data map[string]interface{}) {
	a.mu.Lock()
	defer a.mu.Unlock()

	event := AuditEvent{
		Timestamp: time.Now(),
		SessionID: sessionID,
		EventType: eventType,
		Data:      data,
	}

	// Write to file if available
	if a.encoder != nil {
		a.encoder.Encode(event)
	}

	// Also log to stdout for debugging
	log.Printf("[AUDIT] session=%s event=%s data=%v", sessionID, eventType, data)
}

// LogPipelineStart logs the start of a pipeline
func (a *AuditLogger) LogPipelineStart(sessionID string, query string, dialect string) {
	a.LogEvent(sessionID, "pipeline_start", map[string]interface{}{
		"query":   query,
		"dialect": dialect,
	})
}

// LogPipelineComplete logs pipeline completion
func (a *AuditLogger) LogPipelineComplete(sessionID string, status string, durationMs int64, sql string) {
	a.LogEvent(sessionID, "pipeline_complete", map[string]interface{}{
		"status":      status,
		"duration_ms": durationMs,
		"sql":         sql,
	})
}

// LogSecurityEvent logs a security-related event
func (a *AuditLogger) LogSecurityEvent(sessionID string, eventType string, sql string, reason string) {
	a.LogEvent(sessionID, "security_"+eventType, map[string]interface{}{
		"sql":    sql,
		"reason": reason,
	})
}

// Close closes the audit logger
func (a *AuditLogger) Close() {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.file != nil {
		a.file.Close()
		a.file = nil
	}
}

// GetLogPath returns the current log file path
func (a *AuditLogger) GetLogPath() string {
	return a.logPath
}
