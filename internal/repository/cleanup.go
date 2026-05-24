package repository

import (
	"os"
	"path/filepath"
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
