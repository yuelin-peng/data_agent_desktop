package repository

import (
	"fmt"
	"sort"
	"time"

	"github.com/dataagent/desktop/internal/model"
)

// QueryRepository handles query session persistence
type QueryRepository struct {
	db *FileDB
}

// NewQueryRepository creates a new QueryRepository
func NewQueryRepository(db *FileDB) *QueryRepository {
	return &QueryRepository{db: db}
}

// List returns query sessions for a connection
func (r *QueryRepository) List(connectionID string, limit int) ([]model.QuerySession, error) {
	ids, err := r.db.List("queries")
	if err != nil {
		return nil, err
	}

	sessions := make([]model.QuerySession, 0)
	for _, id := range ids {
		var s model.QuerySession
		if err := r.db.Load("queries", id, &s); err == nil && s.ConnectionID == connectionID {
			sessions = append(sessions, s)
		}
	}

	// Sort by created_at descending
	sort.Slice(sessions, func(i, j int) bool {
		return sessions[i].CreatedAt.After(sessions[j].CreatedAt)
	})

	if limit > 0 && len(sessions) > limit {
		sessions = sessions[:limit]
	}

	return sessions, nil
}

// Get returns a query session by ID
func (r *QueryRepository) Get(id string) (*model.QuerySession, error) {
	var s model.QuerySession
	if err := r.db.Load("queries", id, &s); err != nil {
		return nil, fmt.Errorf("query session not found: %s", id)
	}
	return &s, nil
}

// Create inserts a new query session
func (r *QueryRepository) Create(session *model.QuerySession) error {
	if session.CreatedAt.IsZero() {
		session.CreatedAt = time.Now()
	}
	return r.db.Save("queries", session.ID, session)
}

// DeleteOldSessions removes oldest query sessions keeping only the specified count
func (r *QueryRepository) DeleteOldSessions(keepCount int) error {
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
