package app

import (
	"time"

	"github.com/dataagent/desktop/internal/model"
	"github.com/dataagent/desktop/internal/repository"
	"github.com/dataagent/desktop/internal/service/chat"
	"github.com/google/uuid"
)

// ChatBindings provides Wails bindings for chat session management
type ChatBindings struct {
	sessionRepo        *repository.ChatSessionRepository
	messageRepo        *repository.ChatMessageRepository
	connectionRepo     *repository.ConnectionSQLiteRepository
	connectionFileRepo *repository.ConnectionRepository
	auditRepo          *repository.AuditLogRepository
}

// NewChatBindings creates a new chat bindings instance
func NewChatBindings(
	sessionRepo *repository.ChatSessionRepository,
	messageRepo *repository.ChatMessageRepository,
	connectionRepo *repository.ConnectionSQLiteRepository,
	connectionFileRepo *repository.ConnectionRepository,
	auditRepo *repository.AuditLogRepository,
) *ChatBindings {
	return &ChatBindings{
		sessionRepo:        sessionRepo,
		messageRepo:        messageRepo,
		connectionRepo:     connectionRepo,
		connectionFileRepo: connectionFileRepo,
		auditRepo:          auditRepo,
	}
}

// ListSessionGroups returns all sessions grouped by connection
func (c *ChatBindings) ListSessionGroups() ([]model.SessionGroup, error) {
	return c.sessionRepo.ListAllGroups()
}

// SearchSessions searches sessions by name
func (c *ChatBindings) SearchSessions(query string) ([]model.ChatSession, error) {
	return c.sessionRepo.Search(query)
}

// CreateSession creates a new chat session
func (c *ChatBindings) CreateSession(connectionID, firstMessage string) (*model.ChatSession, error) {
	// Validate connection exists (SQLite first, then FileDB fallback)
	if _, err := c.connectionRepo.Get(connectionID); err != nil {
		// Connection not in SQLite — try FileDB and sync if found
		if c.connectionFileRepo != nil {
			if fileConn, err := c.connectionFileRepo.Get(connectionID); err == nil {
				// Sync to SQLite for future use
				_ = c.connectionRepo.Create(fileConn)
			} else {
				return nil, model.NewError(model.ErrCodeInvalidConnection,
					"Cannot create session: the selected database connection is invalid or no longer exists.",
					"Connection ID: "+connectionID)
			}
		} else {
			return nil, model.NewError(model.ErrCodeInvalidConnection,
				"Cannot create session: the selected database connection is invalid or no longer exists.",
				"Connection ID: "+connectionID)
		}
	}

	name := chat.GenerateSessionName(firstMessage)

	// Check for duplicates and make unique
	existing, _ := c.sessionRepo.ListByConnection(connectionID)
	existingNames := make([]string, len(existing))
	for i, s := range existing {
		existingNames[i] = s.Name
	}
	name = chat.MakeUniqueName(name, existingNames)

	session := &model.ChatSession{
		ID:           uuid.New().String(),
		Name:         name,
		ConnectionID: connectionID,
		CreatedAt:    time.Now(),
	}

	if err := c.sessionRepo.Create(session); err != nil {
		return nil, model.NewError(model.ErrCodeSessionCreateFailed,
			"Failed to create chat session. Please try again.",
			err.Error())
	}

	return session, nil
}

// GetSession retrieves a session by ID
func (c *ChatBindings) GetSession(id string) (*model.ChatSession, error) {
	session, err := c.sessionRepo.Get(id)
	if err != nil {
		return nil, model.NewError(model.ErrCodeSessionNotFound,
			"Session not found. It may have been deleted or the ID is incorrect.",
			"Session ID: "+id)
	}
	return session, nil
}

// GetSessionMessages returns messages for a session with pagination
func (c *ChatBindings) GetSessionMessages(sessionID string, offset, limit int) ([]model.ChatMessage, error) {
	if limit <= 0 {
		limit = 50
	}
	return c.messageRepo.ListBySession(sessionID, offset, limit)
}

// SendMessage adds a message to a session
func (c *ChatBindings) SendMessage(sessionID, role, content, modelID, metadata string) (*model.ChatMessage, error) {
	seq, err := c.messageRepo.GetNextSequence(sessionID)
	if err != nil {
		return nil, model.NewError(model.ErrCodeMessageSaveFailed,
			"Failed to send message. Please try again.",
			"Could not determine message sequence: "+err.Error())
	}

	msg := &model.ChatMessage{
		ID:        uuid.New().String(),
		SessionID: sessionID,
		Role:      role,
		Content:   content,
		Timestamp: time.Now(),
		Sequence:  seq,
		Metadata:  metadata,
	}

	if modelID != "" {
		msg.ModelID = &modelID
	}

	if err := c.messageRepo.Create(msg); err != nil {
		return nil, model.NewError(model.ErrCodeMessageSaveFailed,
			"Failed to save message. The database may be unavailable or full.",
			err.Error())
	}

	return msg, nil
}

// DeleteSession soft-deletes a session
func (c *ChatBindings) DeleteSession(id string) error {
	if err := c.sessionRepo.SoftDelete(id); err != nil {
		return model.NewError(model.ErrCodeSessionNotFound,
			"Failed to delete session. The session may not exist.",
			err.Error())
	}

	// Audit log
	if c.auditRepo != nil {
		c.auditRepo.LogEvent("session_deleted", map[string]interface{}{
			"session_id": id,
		})
	}

	return nil
}

// RenameSession updates a session's name
func (c *ChatBindings) RenameSession(id, name string) error {
	return c.sessionRepo.UpdateName(id, name)
}

// GetSessionDraft retrieves the draft content for a session
func (c *ChatBindings) GetSessionDraft(sessionID string) (string, error) {
	return c.sessionRepo.GetDraft(sessionID)
}

// SaveSessionDraft persists draft content for a session
func (c *ChatBindings) SaveSessionDraft(sessionID, draft string) error {
	return c.sessionRepo.SaveDraft(sessionID, draft)
}

// HasConnections checks if any connections exist
func (c *ChatBindings) HasConnections() (bool, error) {
	connections, err := c.connectionRepo.List()
	if err != nil {
		return false, err
	}
	return len(connections) > 0, nil
}
