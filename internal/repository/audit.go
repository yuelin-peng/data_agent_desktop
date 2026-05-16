package repository

import (
	"time"

	"github.com/dataagent/desktop/internal/model"
)

// AuditRepository handles audit log persistence
type AuditRepository struct {
	db *FileDB
}

// NewAuditRepository creates a new AuditRepository
func NewAuditRepository(db *FileDB) *AuditRepository {
	return &AuditRepository{db: db}
}

// Create inserts a new audit log entry
func (r *AuditRepository) Create(log *model.AuditLog) error {
	if log.CreatedAt.IsZero() {
		log.CreatedAt = time.Now()
	}
	return r.db.Save("audit", log.ID, log)
}

// List returns audit logs
func (r *AuditRepository) List(limit int) ([]model.AuditLog, error) {
	ids, err := r.db.List("audit")
	if err != nil {
		return nil, err
	}

	var logs []model.AuditLog
	for _, id := range ids {
		var l model.AuditLog
		if err := r.db.Load("audit", id, &l); err == nil {
			logs = append(logs, l)
		}
	}

	return logs, nil
}
