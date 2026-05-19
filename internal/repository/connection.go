package repository

import (
	"fmt"
	"time"

	"github.com/dataagent/desktop/internal/model"
)

// ConnectionRepository handles connection profile persistence
type ConnectionRepository struct {
	db *FileDB
}

// NewConnectionRepository creates a new ConnectionRepository
func NewConnectionRepository(db *FileDB) *ConnectionRepository {
	return &ConnectionRepository{db: db}
}

// List returns all connection profiles
func (r *ConnectionRepository) List() ([]model.ConnectionProfile, error) {
	ids, err := r.db.List("connections")
	if err != nil {
		return nil, err
	}

	profiles := make([]model.ConnectionProfile, 0)
	for _, id := range ids {
		var p model.ConnectionProfile
		if err := r.db.Load("connections", id, &p); err == nil {
			profiles = append(profiles, p)
		}
	}

	return profiles, nil
}

// Get returns a connection profile by ID
func (r *ConnectionRepository) Get(id string) (*model.ConnectionProfile, error) {
	var p model.ConnectionProfile
	if err := r.db.Load("connections", id, &p); err != nil {
		return nil, fmt.Errorf("connection not found: %s", id)
	}
	return &p, nil
}

// Create inserts a new connection profile
func (r *ConnectionRepository) Create(profile *model.ConnectionProfile) error {
	if profile.CreatedAt.IsZero() {
		profile.CreatedAt = time.Now()
		profile.UpdatedAt = time.Now()
	}
	return r.db.Save("connections", profile.ID, profile)
}

// Delete removes a connection profile
func (r *ConnectionRepository) Delete(id string) error {
	return r.db.Delete("connections", id)
}
