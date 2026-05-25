package model

import "time"

// ChatSession represents a conversation thread
type ChatSession struct {
	ID             string     `json:"id"`
	Name           string     `json:"name"`
	ConnectionID   string     `json:"connectionId"`
	ConnectionName string     `json:"connectionName"`
	CreatedAt      time.Time  `json:"createdAt"`
	DeletedAt      *time.Time `json:"deletedAt,omitempty"`
	MessageCount   int        `json:"messageCount"`
	DraftContent   string     `json:"draftContent,omitempty"`
}

// ChatMessage represents a single message within a session
type ChatMessage struct {
	ID        string    `json:"id"`
	SessionID string    `json:"sessionId"`
	Role      string    `json:"role"` // "user" | "assistant"
	Content   string    `json:"content"`
	ModelID   *string   `json:"modelId,omitempty"`
	Timestamp time.Time `json:"timestamp"`
	Sequence  int       `json:"sequence"`           // For ordering preservation during export/import
	Metadata  string    `json:"metadata,omitempty"` // JSON-encoded extra data (SQL, results, pipeline state)
}

// SessionGroup represents a Level 1 organizational unit
type SessionGroup struct {
	ConnectionID   string        `json:"connectionId"`
	ConnectionName string        `json:"connectionName"`
	Sessions       []ChatSession `json:"sessions"`
}

// IsDeleted returns true if the session has been soft-deleted
func (s *ChatSession) IsDeleted() bool {
	return s.DeletedAt != nil
}
