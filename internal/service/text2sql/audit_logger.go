package text2sql

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"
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
	cfg     *Config
	mu      sync.Mutex
	file    *os.File
	encoder *json.Encoder
	logPath string
}

// NewAuditLogger creates a new audit logger
func NewAuditLogger(cfg *Config) *AuditLogger {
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

// LogSamplingEvent logs a sampling operation event (T026)
func (a *AuditLogger) LogSamplingEvent(sessionID string, metrics SamplingMetrics) {
	data := map[string]interface{}{
		"table_name":   metrics.TableName,
		"duration_ms":  metrics.DurationMs,
		"rows_sampled": metrics.RowsSampled,
		"enum_columns": metrics.EnumColumns,
		"timestamp":    metrics.Timestamp,
	}
	if metrics.Error != "" {
		data["error"] = metrics.Error
	}
	a.LogEvent(sessionID, "sampling", data)
}

// LogSamplingBatch logs aggregate sampling metrics for a topology build (T026)
func (a *AuditLogger) LogSamplingBatch(sessionID string, tableCount int, totalDurationMs int64, totalErrors int) {
	a.LogEvent(sessionID, "sampling_batch", map[string]interface{}{
		"tables_count":      tableCount,
		"total_duration_ms": totalDurationMs,
		"total_errors":      totalErrors,
	})
}

// LogRelevanceAssessment logs a relevance assessment event
func (a *AuditLogger) LogRelevanceAssessment(sessionID string, question string, selectedTables []string, filteredOut []string, durationMs int64, fromCache bool, err string) {
	data := map[string]interface{}{
		"question":     question,
		"selected":     selectedTables,
		"filtered_out": filteredOut,
		"duration_ms":  durationMs,
		"from_cache":   fromCache,
	}
	if err != "" {
		data["error"] = err
	}
	a.LogEvent(sessionID, "relevance_assessment", data)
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
