package model

import "time"

// ChatSession represents a conversation thread
type ChatSession struct {
	ID           string
	Name         string
	ConnectionID string
	CreatedAt    time.Time
	DeletedAt    *time.Time
}

// ChatMessage represents a single message within a session
type ChatMessage struct {
	ID        string
	SessionID string
	Role      string // "user" | "assistant"
	Content   string
	ModelID   *string
	Timestamp time.Time
	Sequence  int // For ordering preservation during export/import
}

// SessionGroup represents a Level 1 organizational unit
type SessionGroup struct {
	ConnectionID   string
	ConnectionName string
	Sessions       []ChatSession
}

// IsDeleted returns true if the session has been soft-deleted
func (s *ChatSession) IsDeleted() bool {
	return s.DeletedAt != nil
}
