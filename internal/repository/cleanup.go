package repository

import (
	"os"
	"path/filepath"
	"sort"

	"github.com/dataagent/desktop/internal/model"
)

// CleanupRepository handles data cleanup and quota management
type CleanupRepository struct {
	db *FileDB
}

// NewCleanupRepository creates a new CleanupRepository
func NewCleanupRepository(db *FileDB) *CleanupRepository {
	return &CleanupRepository{db: db}
}

// GetStorageUsage returns current storage usage in bytes
func (r *CleanupRepository) GetStorageUsage() (int64, error) {
	var total int64
	dataDir := r.db.GetDataDir()
	err := filepath.Walk(dataDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			total += info.Size()
		}
		return nil
	})
	return total, err
}

// CleanupOldSessions removes oldest query sessions keeping only the specified count
func (r *CleanupRepository) CleanupOldSessions(keepCount int) error {
	ids, err := r.db.List("queries")
	if err != nil {
		return err
	}

	if len(ids) <= keepCount {
		return nil
	}

	var sessions []model.QuerySession
	for _, id := range ids {
		var s model.QuerySession
		if err := r.db.Load("queries", id, &s); err == nil {
			sessions = append(sessions, s)
		}
	}

	sort.Slice(sessions, func(i, j int) bool {
		return sessions[i].CreatedAt.After(sessions[j].CreatedAt)
	})

	for i := keepCount; i < len(sessions); i++ {
		r.db.Delete("queries", sessions[i].ID)
	}

	return nil
}
