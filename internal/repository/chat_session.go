package repository

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/dataagent/desktop/internal/model"
)

// ChatSessionRepository handles chat session persistence
type ChatSessionRepository struct {
	db *sql.DB
}

// NewChatSessionRepository creates a new chat session repository
func NewChatSessionRepository(db *sql.DB) *ChatSessionRepository {
	return &ChatSessionRepository{db: db}
}

// Create inserts a new chat session
func (r *ChatSessionRepository) Create(session *model.ChatSession) error {
	_, err := r.db.Exec(
		"INSERT INTO chat_sessions (id, name, connection_id, created_at) VALUES (?, ?, ?, ?)",
		session.ID, session.Name, session.ConnectionID, session.CreatedAt,
	)
	return err
}

// Get retrieves a session by ID
func (r *ChatSessionRepository) Get(id string) (*model.ChatSession, error) {
	var session model.ChatSession
	var deletedAt sql.NullTime
	err := r.db.QueryRow(`
		SELECT s.id, s.name, s.connection_id, COALESCE(c.name, ''), s.created_at, s.deleted_at,
			(SELECT COUNT(*) FROM chat_messages m WHERE m.session_id = s.id)
		FROM chat_sessions s
		LEFT JOIN connection_profiles c ON s.connection_id = c.id
		WHERE s.id = ?`,
		id,
	).Scan(&session.ID, &session.Name, &session.ConnectionID, &session.ConnectionName, &session.CreatedAt, &deletedAt, &session.MessageCount)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("session not found")
		}
		return nil, err
	}
	if deletedAt.Valid {
		session.DeletedAt = &deletedAt.Time
	}
	return &session, nil
}

// ListByConnection returns all non-deleted sessions for a connection
func (r *ChatSessionRepository) ListByConnection(connectionID string) ([]model.ChatSession, error) {
	rows, err := r.db.Query(`
		SELECT s.id, s.name, s.connection_id, COALESCE(c.name, ''), s.created_at,
			(SELECT COUNT(*) FROM chat_messages m WHERE m.session_id = s.id)
		FROM chat_sessions s
		LEFT JOIN connection_profiles c ON s.connection_id = c.id
		WHERE s.connection_id = ? AND s.deleted_at IS NULL
		ORDER BY s.created_at DESC`,
		connectionID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []model.ChatSession
	for rows.Next() {
		var s model.ChatSession
		if err := rows.Scan(&s.ID, &s.Name, &s.ConnectionID, &s.ConnectionName, &s.CreatedAt, &s.MessageCount); err != nil {
			return nil, err
		}
		sessions = append(sessions, s)
	}
	return sessions, rows.Err()
}

// Search searches sessions by name across all connections
func (r *ChatSessionRepository) Search(query string) ([]model.ChatSession, error) {
	rows, err := r.db.Query(`
		SELECT s.id, s.name, s.connection_id, COALESCE(c.name, ''), s.created_at,
			(SELECT COUNT(*) FROM chat_messages m WHERE m.session_id = s.id)
		FROM chat_sessions s
		LEFT JOIN connection_profiles c ON s.connection_id = c.id
		WHERE s.name LIKE ? AND s.deleted_at IS NULL
		ORDER BY s.name ASC`,
		"%"+query+"%",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []model.ChatSession
	for rows.Next() {
		var s model.ChatSession
		if err := rows.Scan(&s.ID, &s.Name, &s.ConnectionID, &s.ConnectionName, &s.CreatedAt, &s.MessageCount); err != nil {
			return nil, err
		}
		sessions = append(sessions, s)
	}
	return sessions, rows.Err()
}

// SoftDelete marks a session as deleted
func (r *ChatSessionRepository) SoftDelete(id string) error {
	now := time.Now()
	_, err := r.db.Exec(
		"UPDATE chat_sessions SET deleted_at = ? WHERE id = ? AND deleted_at IS NULL",
		now, id,
	)
	return err
}

// UpdateName updates a session's display name
func (r *ChatSessionRepository) UpdateName(id, name string) error {
	_, err := r.db.Exec(
		"UPDATE chat_sessions SET name = ? WHERE id = ?",
		name, id,
	)
	return err
}

// GetDraft retrieves the draft content for a session
func (r *ChatSessionRepository) GetDraft(sessionID string) (string, error) {
	var draft sql.NullString
	err := r.db.QueryRow("SELECT draft_content FROM chat_sessions WHERE id = ?", sessionID).Scan(&draft)
	if err != nil {
		return "", err
	}
	if draft.Valid {
		return draft.String, nil
	}
	return "", nil
}

// SaveDraft persists draft content for a session
func (r *ChatSessionRepository) SaveDraft(sessionID, draft string) error {
	_, err := r.db.Exec(
		"UPDATE chat_sessions SET draft_content = ? WHERE id = ?",
		draft, sessionID,
	)
	return err
}

// ListAllGroups returns all non-deleted sessions grouped by connection
func (r *ChatSessionRepository) ListAllGroups() ([]model.SessionGroup, error) {
	rows, err := r.db.Query(`
		SELECT s.id, s.name, s.connection_id, COALESCE(c.name, 'Orphaned'), s.created_at,
			(SELECT COUNT(*) FROM chat_messages m WHERE m.session_id = s.id)
		FROM chat_sessions s
		LEFT JOIN connection_profiles c ON s.connection_id = c.id
		WHERE s.deleted_at IS NULL
		ORDER BY c.name, s.created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	groups := make(map[string]*model.SessionGroup)
	for rows.Next() {
		var s model.ChatSession
		var connName string
		if err := rows.Scan(&s.ID, &s.Name, &s.ConnectionID, &connName, &s.CreatedAt, &s.MessageCount); err != nil {
			return nil, err
		}
		s.ConnectionName = connName

		if _, ok := groups[s.ConnectionID]; !ok {
			groups[s.ConnectionID] = &model.SessionGroup{
				ConnectionID:   s.ConnectionID,
				ConnectionName: connName,
			}
		}
		groups[s.ConnectionID].Sessions = append(groups[s.ConnectionID].Sessions, s)
	}

	var result []model.SessionGroup
	for _, g := range groups {
		result = append(result, *g)
	}
	return result, rows.Err()
}
