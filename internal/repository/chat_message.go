package repository

import (
	"database/sql"
	"fmt"

	"github.com/dataagent/desktop/internal/model"
)

// ChatMessageRepository handles chat message persistence
type ChatMessageRepository struct {
	db *sql.DB
}

// NewChatMessageRepository creates a new chat message repository
func NewChatMessageRepository(db *sql.DB) *ChatMessageRepository {
	return &ChatMessageRepository{db: db}
}

// Create inserts a new chat message
func (r *ChatMessageRepository) Create(msg *model.ChatMessage) error {
	_, err := r.db.Exec(
		"INSERT INTO chat_messages (id, session_id, role, content, model_id, timestamp, sequence, metadata) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		msg.ID, msg.SessionID, msg.Role, msg.Content, msg.ModelID, msg.Timestamp, msg.Sequence, msg.Metadata,
	)
	if err != nil && IsDiskFullError(err) {
		return fmt.Errorf("disk full: unable to save message. Please free up disk space and try again")
	}
	return err
}

// ListBySession returns messages for a session with pagination (lazy loading)
func (r *ChatMessageRepository) ListBySession(sessionID string, offset, limit int) ([]model.ChatMessage, error) {
	rows, err := r.db.Query(
		"SELECT id, session_id, role, content, model_id, timestamp, sequence, metadata FROM chat_messages WHERE session_id = ? ORDER BY sequence ASC LIMIT ? OFFSET ?",
		sessionID, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []model.ChatMessage
	for rows.Next() {
		var m model.ChatMessage
		var modelID sql.NullString
		var metadata sql.NullString
		if err := rows.Scan(&m.ID, &m.SessionID, &m.Role, &m.Content, &modelID, &m.Timestamp, &m.Sequence, &metadata); err != nil {
			return nil, err
		}
		if modelID.Valid {
			m.ModelID = &modelID.String
		}
		if metadata.Valid {
			m.Metadata = metadata.String
		}
		messages = append(messages, m)
	}
	return messages, rows.Err()
}

// CountBySession returns the total message count for a session
func (r *ChatMessageRepository) CountBySession(sessionID string) (int, error) {
	var count int
	err := r.db.QueryRow(
		"SELECT COUNT(*) FROM chat_messages WHERE session_id = ?",
		sessionID,
	).Scan(&count)
	return count, err
}

// GetNextSequence returns the next sequence number for a session
func (r *ChatMessageRepository) GetNextSequence(sessionID string) (int, error) {
	var seq sql.NullInt64
	err := r.db.QueryRow(
		"SELECT MAX(sequence) FROM chat_messages WHERE session_id = ?",
		sessionID,
	).Scan(&seq)
	if err != nil {
		return 0, err
	}
	if !seq.Valid {
		return 0, nil
	}
	return int(seq.Int64) + 1, nil
}

// SecurelyWipeMessages overwrites message content with zeros for soft-deleted sessions
func (r *ChatMessageRepository) SecurelyWipeMessages(sessionID string) error {
	_, err := r.db.Exec(
		"UPDATE chat_messages SET content = zeroblob(length(content)) WHERE session_id = ?",
		sessionID,
	)
	if err != nil {
		return fmt.Errorf("failed to wipe messages: %w", err)
	}
	return nil
}
