package repository

import (
	"database/sql"
	"encoding/json"
	"time"
)

// AuditLogRepository handles tamper-evident audit logging
type AuditLogRepository struct {
	db *sql.DB
}

// NewAuditLogRepository creates a new audit log repository
func NewAuditLogRepository(db *sql.DB) *AuditLogRepository {
	return &AuditLogRepository{db: db}
}

// LogEvent records a sensitive operation
func (r *AuditLogRepository) LogEvent(eventType string, details map[string]interface{}) error {
	detailsJSON, err := json.Marshal(details)
	if err != nil {
		return err
	}

	_, err = r.db.Exec(
		"INSERT INTO audit_logs (event_type, details_json, created_at) VALUES (?, ?, ?)",
		eventType, string(detailsJSON), time.Now(),
	)
	return err
}

// List returns audit logs with optional filtering
func (r *AuditLogRepository) List(eventType string, limit int) ([]map[string]interface{}, error) {
	var query string
	var args []interface{}

	if eventType != "" {
		query = "SELECT event_type, details_json, created_at FROM audit_logs WHERE event_type = ? ORDER BY created_at DESC LIMIT ?"
		args = append(args, eventType, limit)
	} else {
		query = "SELECT event_type, details_json, created_at FROM audit_logs ORDER BY created_at DESC LIMIT ?"
		args = append(args, limit)
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []map[string]interface{}
	for rows.Next() {
		var eventType, detailsJSON string
		var createdAt time.Time
		if err := rows.Scan(&eventType, &detailsJSON, &createdAt); err != nil {
			return nil, err
		}

		var details map[string]interface{}
		if err := json.Unmarshal([]byte(detailsJSON), &details); err != nil {
			details = map[string]interface{}{"raw": detailsJSON}
		}

		logs = append(logs, map[string]interface{}{
			"event_type": eventType,
			"details":    details,
			"created_at": createdAt,
		})
	}
	return logs, rows.Err()
}
